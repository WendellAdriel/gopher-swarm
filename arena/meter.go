package arena

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"
)

const leaderboardSize = 10

// Stats is the arena's live meter: who is playing and what the process costs.
type Stats struct {
	Players         int      `json:"players"`
	Bots            int      `json:"bots"`
	Goroutines      int      `json:"goroutines"`
	HeapBytes       uint64   `json:"heapBytes"`
	RSSBytes        uint64   `json:"rssBytes"`
	CPUPercent      float64  `json:"cpuPercent"`
	CPUs            int      `json:"cpus"`
	StepMicros      float64  `json:"stepMicros"`
	TickRate        float64  `json:"tickRate"`
	BytesPerSecond  uint64   `json:"bytesPerSecond"`
	FramesPerSecond uint64   `json:"framesPerSecond"`
	UptimeSeconds   int64    `json:"uptimeSeconds"`
	GoVersion       string   `json:"goVersion"`
	Leaderboard     []Leader `json:"leaderboard"`
}

// Leader is one row of the leaderboard.
type Leader struct {
	Name string `json:"name"`
	Mass int    `json:"mass"`
	Bot  bool   `json:"bot"`
}

// minCPUWindow is the shortest window a CPU reading covers. Over a few
// milliseconds, such as from boot to the first measurement, a burst of work
// elsewhere in the process reads as several CPUs' worth.
const minCPUWindow = 100 * time.Millisecond

// meter counts the arena's work between measurements.
type meter struct {
	steps     atomic.Uint64
	stepNanos atomic.Int64
	bytes     atomic.Int64
	frames    atomic.Uint64

	measuredAt time.Time
	cpuTime    time.Duration

	stats   atomic.Pointer[Stats]
	message atomic.Pointer[[]byte]
}

func (m *meter) step(took time.Duration) {
	m.steps.Add(1)
	m.stepNanos.Add(took.Nanoseconds())
}

// Measure refreshes the stats. A tick runs it once a second, so reading the
// runtime's memory stats costs the same however many players are connected.
func (a *Arena) Measure(context.Context) error {
	now := time.Now()
	elapsed := max(now.Sub(a.meter.measuredAt).Seconds(), time.Millisecond.Seconds())

	var memory runtime.MemStats
	runtime.ReadMemStats(&memory)

	cpuTime := processCPUTime()
	steps, stepNanos := a.meter.steps.Swap(0), a.meter.stepNanos.Swap(0)

	var cpuPercent float64
	if window := now.Sub(a.meter.measuredAt); window >= minCPUWindow {
		cpuPercent = 100 * (cpuTime - a.meter.cpuTime).Seconds() / window.Seconds()
	}

	stats := Stats{
		Goroutines:      runtime.NumGoroutine(),
		HeapBytes:       memory.HeapAlloc,
		RSSBytes:        residentBytes(memory.Sys),
		CPUPercent:      cpuPercent,
		CPUs:            runtime.GOMAXPROCS(0),
		TickRate:        float64(steps) / elapsed,
		BytesPerSecond:  uint64(float64(a.meter.bytes.Swap(0)) / elapsed),
		FramesPerSecond: uint64(float64(a.meter.frames.Swap(0)) / elapsed),
		UptimeSeconds:   int64(now.Sub(a.started).Seconds()),
		GoVersion:       runtime.Version(),
	}
	if steps > 0 {
		stats.StepMicros = float64(stepNanos) / float64(steps) / 1000
	}
	a.census(&stats)

	message, err := json.Marshal(struct {
		Type string `json:"type"`
		Stats
	}{"stats", stats})
	if err != nil {
		return fmt.Errorf("arena: encode stats: %w", err)
	}

	a.meter.measuredAt, a.meter.cpuTime = now, cpuTime
	a.meter.stats.Store(&stats)
	a.meter.message.Store(&message)

	return nil
}

// Stats returns the latest measurement.
func (a *Arena) Stats() Stats {
	if stats := a.meter.stats.Load(); stats != nil {
		return *stats
	}

	return Stats{Leaderboard: []Leader{}}
}

func (a *Arena) statsMessage() []byte {
	if message := a.meter.message.Load(); message != nil {
		return *message
	}

	return nil
}

func (a *Arena) census(stats *Stats) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	alive := make([]*Player, 0, len(a.players))
	for _, p := range a.players {
		if p.Bot {
			stats.Bots++
		} else {
			stats.Players++
		}
		if p.alive {
			alive = append(alive, p)
		}
	}

	slices.SortFunc(alive, func(x, y *Player) int { return cmp.Compare(y.mass, x.mass) })

	stats.Leaderboard = make([]Leader, 0, leaderboardSize)
	for _, p := range alive[:min(len(alive), leaderboardSize)] {
		stats.Leaderboard = append(stats.Leaderboard, Leader{Name: p.displayName(), Mass: int(p.mass), Bot: p.Bot})
	}
}

func processCPUTime() time.Duration {
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		return 0
	}

	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

// residentBytes reads the process's resident memory from Linux's statm,
// falling back to what the Go runtime has mapped elsewhere.
func residentBytes(fallback uint64) uint64 {
	statm, err := os.ReadFile("/proc/self/statm")
	if err != nil {
		return fallback
	}

	fields := bytes.Fields(statm)
	if len(fields) < 2 {
		return fallback
	}

	pages, err := strconv.ParseUint(string(fields[1]), 10, 64)
	if err != nil {
		return fallback
	}

	return pages * uint64(max(os.Getpagesize(), 0))
}

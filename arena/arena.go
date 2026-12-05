// Package arena runs the Gopher Swarm world: one shared map where every
// gopher, human or bot, is driven by a goroutine of its own and a server tick
// moves them all.
package arena

import (
	"context"
	"errors"
	"math"
	"math/rand/v2"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// WorldSize is the width and height of the square world.
	WorldSize = 4000.0
	// TickRate is how many times per second the world steps.
	TickRate = 20

	pellets          = 1500
	spawnMass        = 10.0
	botRespawnTicks  = 2 * TickRate
	botsAddedPerTick = 25
	swarmSize        = 50
	swarmLifetime    = time.Minute
	swarmCooldown    = 5 * time.Second
	spawnProtection  = 5 * time.Second

	// botMaxMass keeps bots beatable: past it they stop growing, so humans can always outgrow them...
	botMaxMass        = 150.0
	safeSpawnDistance = 600.0
	// newcomerMass gives new players a moment to grow before bots start chasing them...
	newcomerMass    = 30.0
	spawnCandidates = 12
)

// ErrFull is returned by Join when the arena already holds its maximum number
// of human players.
var ErrFull = errors.New("arena: full")

// Config sizes the arena.
type Config struct {
	// Bots is how many bots roam the arena at all times.
	Bots int
	// MaxSwarm caps the extra bots visitors may release at once.
	MaxSwarm int
	// MaxPlayers caps the human players connected at once.
	MaxPlayers int
	// MaxPerAddress caps the sockets one IP address may hold at once.
	MaxPerAddress int
	// Finished, when set, receives each human life's best mass when the
	// player is eaten or leaves. The arena holds its lock while calling it.
	Finished func(Score)
}

// Score is one human life's best moment.
type Score struct {
	Name string
	Mass int
}

// Arena is the shared world. A tick calls Step to move it forward, and
// player and bot goroutines read it between steps.
type Arena struct {
	config  Config
	started time.Time

	mu         sync.RWMutex
	players    map[uint32]*Player
	pellets    []pellet
	grid       grid[*Player]
	pelletGrid grid[int]
	tick       uint32
	steppedAt  time.Time
	bots       int
	swarm      int

	nextID  atomic.Uint32
	humans  atomic.Int32
	meter   meter
	sockets sockets
}

// sockets counts the open sockets of each IP address.
type sockets struct {
	mu        sync.Mutex
	byAddress map[string]int
}

type pellet struct {
	x, y float64
	hue  uint8
}

// New creates an arena scattered with pellets. Bots arrive on the first steps.
func New(config Config) *Arena {
	a := &Arena{
		config:  config,
		started: time.Now(),
		players: make(map[uint32]*Player),
		pellets: make([]pellet, pellets),
		sockets: sockets{byAddress: make(map[string]int)},
	}
	a.meter.measuredAt, a.meter.cpuTime = a.started, processCPUTime()

	for i := range a.pellets {
		a.pellets[i] = randomPellet()
	}

	return a
}

// Join adds a human player to the arena.
func (a *Arena) Join(name string) (*Player, error) {
	if int(a.humans.Add(1)) > a.config.MaxPlayers {
		a.humans.Add(-1)

		return nil, ErrFull
	}

	p := newPlayer(a.nextID.Add(1), name, false)

	a.mu.Lock()
	defer a.mu.Unlock()

	p.x, p.y = a.safeSpot()
	a.players[p.ID] = p

	return p, nil
}

// Leave removes a human player from the arena.
func (a *Arena) Leave(p *Player) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if _, ok := a.players[p.ID]; !ok {
		return
	}

	if p.alive {
		a.finish(p)
	}
	a.remove(p)
	a.humans.Add(-1)
}

// finish reports a human life that just ended. The caller holds the lock.
func (a *Arena) finish(p *Player) {
	if a.config.Finished != nil {
		a.config.Finished(Score{Name: p.Name, Mass: int(math.Round(p.peakMass))})
	}
}

// Respawn brings a player that was eaten back to life.
func (a *Arena) Respawn(p *Player) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !p.alive {
		p.spawn()
		p.x, p.y = a.safeSpot()
	}
}

// safeSpot picks a spawn point with no bigger gopher nearby, or the most
// distant candidate when the world is too crowded for one. The caller holds the
// lock.
func (a *Arena) safeSpot() (float64, float64) {
	bestX, bestY, bestGap := 0.0, 0.0, -1.0

	for range spawnCandidates {
		x := 100 + rand.Float64()*(WorldSize-200)
		y := 100 + rand.Float64()*(WorldSize-200)

		gap := safeSpawnDistance
		a.grid.near(x, y, safeSpawnDistance, func(other *Player) {
			if other.alive && other.mass > spawnMass {
				gap = min(gap, distance(x, y, other.x, other.y))
			}
		})

		if gap >= safeSpawnDistance {
			return x, y
		}
		if gap > bestGap {
			bestX, bestY, bestGap = x, y, gap
		}
	}

	return bestX, bestY
}

// Close stops every bot goroutine and every player's stream.
func (a *Arena) Close() {
	a.mu.Lock()
	defer a.mu.Unlock()

	for _, p := range a.players {
		a.remove(p)
	}
}

// Swarm releases a wave of short-lived bots and returns how many arrived.
func (a *Arena) Swarm() int {
	a.mu.Lock()
	defer a.mu.Unlock()

	released := min(swarmSize, a.config.MaxSwarm-a.swarm)
	for range released {
		bot := a.addBot()
		bot.expiresAt = time.Now().Add(swarmLifetime)
		a.swarm++
	}

	return released
}

// Step moves the world forward by the time since the previous step, then
// wakes every human player's goroutine to send its view.
func (a *Arena) Step(context.Context) error {
	now := time.Now()

	a.mu.Lock()
	dt := 1.0 / TickRate
	if !a.steppedAt.IsZero() {
		dt = min(now.Sub(a.steppedAt).Seconds(), 0.25)
	}
	a.steppedAt = now
	a.advance(dt)
	a.mu.Unlock()

	a.meter.step(time.Since(now))
	a.wakePlayers()

	return nil
}

// advance runs one step of the simulation. The caller holds the write lock.
func (a *Arena) advance(dt float64) {
	a.tick++
	a.populate()

	for _, p := range a.players {
		if p.alive {
			p.move(dt)
		}
	}

	a.index()
	a.feed()
}

// populate keeps the bot count on target, brings eaten bots back, and sends
// expired swarm bots home.
func (a *Arena) populate() {
	now := time.Now()

	for _, p := range a.players {
		switch {
		case !p.Bot:
		case !p.expiresAt.IsZero() && now.After(p.expiresAt):
			a.remove(p)
			a.swarm--
		case !p.alive && a.tick-p.diedAt >= botRespawnTicks:
			p.spawn()
		}
	}

	for range min(botsAddedPerTick, a.config.Bots-a.bots) {
		a.addBot()
		a.bots++
	}
}

func (a *Arena) addBot() *Player {
	bot := newPlayer(a.nextID.Add(1), "", true)
	a.players[bot.ID] = bot

	go a.runBot(bot)

	return bot
}

func (a *Arena) remove(p *Player) {
	p.alive = false
	delete(a.players, p.ID)
	close(p.done)
}

// index rebuilds the spatial grids that collisions, views, and bots search.
// Gophers eaten or removed later in the step stay in the grid until the next
// one, so searches skip players that are no longer alive.
func (a *Arena) index() {
	a.grid.reset()
	for _, p := range a.players {
		if p.alive {
			a.grid.insert(p.x, p.y, p)
		}
	}

	a.pelletGrid.reset()
	for i, pel := range a.pellets {
		a.pelletGrid.insert(pel.x, pel.y, i)
	}
}

// feed lets every gopher eat the pellets and smaller gophers it covers.
func (a *Arena) feed() {
	for _, p := range a.players {
		if !p.alive {
			continue
		}

		r := p.radius()

		a.pelletGrid.near(p.x, p.y, r, func(i int) {
			pel := &a.pellets[i]
			if distance(p.x, p.y, pel.x, pel.y) < r {
				p.mass++
				*pel = randomPellet()
			}
		})

		a.grid.near(p.x, p.y, r, func(prey *Player) {
			if prey != p && prey.alive && p.canEat(prey) {
				p.mass += prey.mass * 0.8
				prey.die(a.tick, p.displayName())
				if !prey.Bot {
					a.finish(prey)
				}
			}
		})

		if p.Bot {
			p.mass = min(p.mass, botMaxMass)
		} else {
			p.peakMass = max(p.peakMass, p.mass)
		}
	}
}

func (a *Arena) wakePlayers() {
	a.mu.RLock()
	defer a.mu.RUnlock()

	for _, p := range a.players {
		if !p.Bot {
			p.wakeUp()
		}
	}
}

func randomPellet() pellet {
	return pellet{
		x:   rand.Float64() * WorldSize,
		y:   rand.Float64() * WorldSize,
		hue: uint8(rand.Uint32() >> 24),
	}
}

func distance(x1, y1, x2, y2 float64) float64 {
	return math.Hypot(x1-x2, y1-y2)
}

package arena

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"sync/atomic"
	"time"
	"unicode"
)

const maxNameLength = 16

// AnonymousName is shown for players who pick no name or an offensive one.
const AnonymousName = "Anonymous gopher"

// Player is one gopher in the arena. Its goroutine steers it and the arena's
// step moves it, so position and mass are guarded by the arena's lock while
// steering is a lock-free atomic.
type Player struct {
	ID   uint32
	Name string
	Hue  uint8
	Bot  bool

	x, y, mass float64
	peakMass   float64
	alive      bool
	// protectedUntil keeps a fresh spawn from being eaten before its player can react...
	protectedUntil time.Time
	diedAt         uint32
	eatenBy        string
	expiresAt      time.Time

	steering atomic.Uint64
	wake     chan struct{}
	done     chan struct{}
}

func newPlayer(id uint32, name string, bot bool) *Player {
	p := &Player{
		ID:   id,
		Name: cleanName(name),
		Hue:  uint8(rand.Uint32() >> 24),
		Bot:  bot,
		wake: make(chan struct{}, 1),
		done: make(chan struct{}),
	}
	p.spawn()
	p.Steer(rand.Float64()*2*math.Pi, 1)

	return p
}

// Steer points the player at angle (radians) at a throttle from 0 to 1.
func (p *Player) Steer(angle, throttle float64) {
	if math.IsNaN(angle) || math.IsInf(angle, 0) || math.IsNaN(throttle) {
		return
	}

	throttle = min(max(throttle, 0), 1)
	p.steering.Store(uint64(math.Float32bits(float32(angle)))<<32 | uint64(math.Float32bits(float32(throttle))))
}

func (p *Player) heading() (angle, throttle float64) {
	bits := p.steering.Load()

	return float64(math.Float32frombits(uint32(bits >> 32))), float64(math.Float32frombits(uint32(bits & math.MaxUint32)))
}

func (p *Player) spawn() {
	p.x = 100 + rand.Float64()*(WorldSize-200)
	p.y = 100 + rand.Float64()*(WorldSize-200)
	p.mass = spawnMass
	p.peakMass = spawnMass
	p.alive = true
	p.eatenBy = ""
	p.protectedUntil = time.Now().Add(spawnProtection)
}

func (p *Player) die(tick uint32, eatenBy string) {
	p.alive = false
	p.diedAt = tick
	p.eatenBy = eatenBy
}

func (p *Player) move(dt float64) {
	angle, throttle := p.heading()
	step := p.speed() * throttle * dt
	r := p.radius()

	p.x = min(max(p.x+math.Cos(angle)*step, r), WorldSize-r)
	p.y = min(max(p.y+math.Sin(angle)*step, r), WorldSize-r)

	if p.mass > 50 {
		p.mass -= p.mass * 0.005 * dt
	}
}

func (p *Player) radius() float64 {
	return radius(p.mass)
}

// speed slows gophers down as they grow, so small ones can always escape...
func (p *Player) speed() float64 {
	return max(260*math.Pow(p.mass/spawnMass, -0.3), 40)
}

func (p *Player) canEat(prey *Player) bool {
	return !prey.isProtected() && p.mass >= prey.mass*1.2 && distance(p.x, p.y, prey.x, prey.y) < p.radius()-prey.radius()*0.3
}

func (p *Player) isProtected() bool {
	return time.Now().Before(p.protectedUntil)
}

func (p *Player) displayName() string {
	if p.Bot {
		return fmt.Sprintf("Gopher #%d", p.ID)
	}

	return p.Name
}

func (p *Player) wakeUp() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

func radius(mass float64) float64 {
	return 4 + math.Sqrt(mass)*4
}

func cleanName(name string) string {
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}

		return r
	}, name))

	if runes := []rune(name); len(runes) > maxNameLength {
		name = string(runes[:maxNameLength])
	}

	if name == "" || isOffensive(name) {
		return AnonymousName
	}

	return name
}

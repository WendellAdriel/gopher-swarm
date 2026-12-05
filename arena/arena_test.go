package arena

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"
)

const dt = 1.0 / TickRate

func TestAGopherEatsThePelletsItCovers(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	p := join(t, a)
	place(p, 500, 500, spawnMass)
	a.pellets = []pellet{{x: 505, y: 500}, {x: 900, y: 900}}

	step(a)

	if p.mass != spawnMass+1 {
		t.Fatalf("mass = %v, want %v", p.mass, spawnMass+1)
	}
	if a.pellets[0].x == 505 && a.pellets[0].y == 500 {
		t.Fatal("the eaten pellet stayed where it was")
	}
	if a.pellets[1] != (pellet{x: 900, y: 900}) {
		t.Fatal("a pellet out of reach was eaten")
	}
}

func TestAGopherNeedsTwentyPercentMoreMassToEatAnother(t *testing.T) {
	tests := []struct {
		name      string
		predator  float64
		wantEaten bool
	}{
		{"just under 1.2x", 11.9, false},
		{"at 1.2x", 12, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := New(Config{MaxPlayers: 2})
			a.pellets = nil
			predator, prey := join(t, a), join(t, a)
			place(predator, 1000, 1000, tt.predator)
			place(prey, 1000, 1000, 10)

			step(a)

			if eaten := !prey.alive; eaten != tt.wantEaten {
				t.Fatalf("prey eaten = %v, want %v", eaten, tt.wantEaten)
			}
			if tt.wantEaten && predator.mass != tt.predator+8 {
				t.Fatalf("predator mass = %v, want %v", predator.mass, tt.predator+8)
			}
			if tt.wantEaten && prey.eatenBy != predator.Name {
				t.Fatalf("eaten by %q, want %q", prey.eatenBy, predator.Name)
			}
		})
	}
}

func TestGophersEatAcrossGridCells(t *testing.T) {
	tests := []struct {
		name      string
		preyX     float64
		wantEaten bool
	}{
		{"covered across the cell edge", 1205, true},
		{"too little overlap", 1210, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := New(Config{MaxPlayers: 2})
			a.pellets = nil
			predator, prey := join(t, a), join(t, a)
			place(predator, 1195, 1000, 12)
			place(prey, tt.preyX, 1000, 10)

			step(a)

			if eaten := !prey.alive; eaten != tt.wantEaten {
				t.Fatalf("prey eaten = %v, want %v", eaten, tt.wantEaten)
			}
		})
	}
}

func TestAGopherEatsAPelletAcrossAGridCell(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	p := join(t, a)
	place(p, 1195, 1000, spawnMass)
	a.pellets = []pellet{{x: 1205, y: 1000}}

	step(a)

	if p.mass != spawnMass+1 {
		t.Fatalf("mass = %v, want %v", p.mass, spawnMass+1)
	}
}

func TestStepMovesByTheTimeSinceTheLastStepUpToAQuarterSecond(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	a.pellets = nil
	p := join(t, a)
	place(p, 1000, 1000, spawnMass)
	p.Steer(0, 1)
	a.steppedAt = time.Now().Add(-time.Second)

	if err := a.Step(t.Context()); err != nil {
		t.Fatal(err)
	}

	if want := 1000 + p.speed()*0.25; math.Abs(p.x-want) > 1e-9 {
		t.Fatalf("x = %v, want %v after a step capped at 0.25s", p.x, want)
	}
}

func TestGophersStayInsideTheWorld(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	a.pellets = nil
	p := join(t, a)
	place(p, WorldSize-20, 1000, spawnMass)
	p.Steer(0, 1)

	stepBy(a, 1)

	if want := WorldSize - radius(spawnMass); p.x != want {
		t.Fatalf("x = %v, want clamped to %v", p.x, want)
	}
}

func TestBiggerGophersMoveSlower(t *testing.T) {
	a := New(Config{MaxPlayers: 2})
	a.pellets = nil
	small, big := join(t, a), join(t, a)
	place(small, 1000, 1000, spawnMass)
	place(big, 1000, 3000, 100)
	small.Steer(0, 1)
	big.Steer(0, 1)

	step(a)

	if moved, bigMoved := small.x-1000, big.x-1000; bigMoved <= 0 || bigMoved >= moved {
		t.Fatalf("small moved %v, big moved %v; want the big one slower but moving", moved, bigMoved)
	}
}

func TestStepsKeepTheBotsOnTarget(t *testing.T) {
	a := New(Config{Bots: 30})
	t.Cleanup(a.Close)
	a.pellets = nil

	step(a)
	if got := countBots(a); got != botsAddedPerTick {
		t.Fatalf("bots after one step = %d, want %d", got, botsAddedPerTick)
	}

	step(a)
	if got := countBots(a); got != 30 {
		t.Fatalf("bots after two steps = %d, want 30", got)
	}

	bot := anyBot(a)
	a.mu.Lock()
	bot.die(a.tick, "test")
	a.mu.Unlock()
	for range botRespawnTicks - 1 {
		step(a)
	}
	if bot.alive {
		t.Fatal("bot respawned too early")
	}
	step(a)
	if !bot.alive {
		t.Fatal("bot did not respawn after two seconds")
	}
}

func TestSwarmBotsLeaveWhenTheyExpire(t *testing.T) {
	a := New(Config{MaxSwarm: 60})
	t.Cleanup(a.Close)
	a.pellets = nil

	if got := a.Swarm(); got != swarmSize {
		t.Fatalf("first swarm released %d, want %d", got, swarmSize)
	}
	if got := a.Swarm(); got != 10 {
		t.Fatalf("second swarm released %d, want the 10 left under the cap", got)
	}

	bot := anyBot(a)
	a.mu.Lock()
	bot.expiresAt = time.Now().Add(-time.Second)
	a.mu.Unlock()
	step(a)

	if _, ok := a.players[bot.ID]; ok {
		t.Fatal("expired swarm bot is still in the arena")
	}
	select {
	case <-bot.done:
	default:
		t.Fatal("expired swarm bot's goroutine was not told to stop")
	}
	if got := a.Swarm(); got != 1 {
		t.Fatalf("swarm after one expired released %d, want 1", got)
	}
}

func TestBotsIgnoreGophersEatenThisStep(t *testing.T) {
	a := New(Config{MaxPlayers: 2})
	a.pellets = nil
	bot := newPlayer(a.nextID.Add(1), "", true)
	a.players[bot.ID] = bot
	ghost := join(t, a)
	place(bot, 1000, 1000, 20)
	place(ghost, 1100, 1000, spawnMass)
	a.index()
	ghost.die(a.tick, "someone")

	if _, ok := a.hunt(bot); ok {
		t.Fatal("bot hunts a gopher that was already eaten")
	}
}

func TestNewlySpawnedGophersCannotBeEaten(t *testing.T) {
	a := New(Config{MaxPlayers: 2})
	a.pellets = nil
	predator, prey := join(t, a), join(t, a)
	place(predator, 1000, 1000, 50)
	prey.x, prey.y = 1000, 1000

	step(a)

	if !prey.alive {
		t.Fatal("a gopher was eaten during its spawn protection")
	}

	prey.protectedUntil = time.Now().Add(-time.Millisecond)
	step(a)

	if prey.alive {
		t.Fatal("a gopher stayed uneatable after its spawn protection")
	}
}

func TestBotsStopGrowingAtTheirCap(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	bot := newPlayer(a.nextID.Add(1), "", true)
	a.players[bot.ID] = bot
	prey := join(t, a)
	place(bot, 1000, 1000, botMaxMass)
	place(prey, 1000, 1000, spawnMass)
	a.pellets = []pellet{{x: 1001, y: 1000}}

	step(a)

	if prey.alive {
		t.Fatal("a capped bot can no longer eat")
	}
	if bot.mass > botMaxMass {
		t.Fatalf("bot mass = %v, want at most %v", bot.mass, botMaxMass)
	}
}

func TestBotsLeaveSmallHumansAlone(t *testing.T) {
	tests := []struct {
		name      string
		bot       bool
		mass      float64
		wantHunts bool
	}{
		{"a newcomer", false, newcomerMass - 1, false},
		{"a grown player", false, newcomerMass, true},
		{"a small bot", true, newcomerMass - 1, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := New(Config{MaxPlayers: 1})
			a.pellets = nil
			bot := newPlayer(a.nextID.Add(1), "", true)
			a.players[bot.ID] = bot
			prey := join(t, a)
			prey.Bot = tt.bot
			place(bot, 1000, 1000, botMaxMass)
			place(prey, 1100, 1000, tt.mass)
			a.index()

			if _, hunts := a.hunt(bot); hunts != tt.wantHunts {
				t.Fatalf("bot hunts = %v, want %v", hunts, tt.wantHunts)
			}
		})
	}
}

func TestPlayersSpawnAwayFromBiggerGophers(t *testing.T) {
	harmless := []struct {
		name  string
		alive bool
		mass  float64
	}{
		{"eaten gophers", false, botMaxMass},
		{"spawn-sized gophers", true, spawnMass},
	}
	entries := []struct {
		name  string
		spawn func(t *testing.T, a *Arena) *Player
	}{
		{"joining", join},
		{"respawning", func(t *testing.T, a *Arena) *Player {
			t.Helper()

			p := join(t, a)
			p.alive = false
			a.Respawn(p)

			return p
		}},
	}

	for _, h := range harmless {
		for _, e := range entries {
			t.Run(h.name+" while "+e.name, func(t *testing.T) {
				// The harmless gophers cover the whole world, so counting them as
				// threats would leave no safe spot and spawn players next to the threat.
				a := New(Config{MaxPlayers: 100})
				a.pellets = nil
				for x := 125.0; x < WorldSize; x += 250 {
					for y := 125.0; y < WorldSize; y += 250 {
						g := newPlayer(a.nextID.Add(1), "", true)
						place(g, x, y, h.mass)
						a.players[g.ID] = g
					}
				}
				threat := newPlayer(a.nextID.Add(1), "", true)
				place(threat, WorldSize/2, WorldSize/2, botMaxMass)
				a.players[threat.ID] = threat
				a.index()
				// Gophers eaten during a step stay in the grid until the next one.
				for _, g := range a.players {
					g.alive = g == threat || h.alive
				}

				for range 100 {
					p := e.spawn(t, a)
					if d := distance(p.x, p.y, threat.x, threat.y); d < safeSpawnDistance {
						t.Fatalf("spawned %v from a bigger gopher, want at least %v", d, safeSpawnDistance)
					}
					a.Leave(p)
				}
			})
		}
	}
}

func TestFinishedLivesReportTheirBestMass(t *testing.T) {
	var scores []Score
	a := New(Config{MaxPlayers: 1, Finished: func(s Score) { scores = append(scores, s) }})
	a.pellets = []pellet{{x: 1000, y: 1000}}
	human := join(t, a)
	place(human, 1000, 1000, 60)
	step(a)

	human.mass = 40
	bot := newPlayer(a.nextID.Add(1), "", true)
	a.players[bot.ID] = bot
	place(bot, 1000, 1000, botMaxMass)
	step(a)
	a.Leave(human)

	if want := []Score{{Name: "gopher", Mass: 61}}; !slices.Equal(scores, want) {
		t.Fatalf("scores = %v, want %v once, from the player's best moment", scores, want)
	}
}

func TestLeavingReportsTheLifeInProgress(t *testing.T) {
	var scores []Score
	a := New(Config{MaxPlayers: 1, Finished: func(s Score) { scores = append(scores, s) }})
	a.pellets = nil
	human := join(t, a)
	place(human, 1000, 1000, 25)
	step(a)

	a.Leave(human)

	if want := []Score{{Name: "gopher", Mass: 25}}; !slices.Equal(scores, want) {
		t.Fatalf("scores = %v, want %v", scores, want)
	}
}

func TestJoinRejectsPlayersOverTheLimit(t *testing.T) {
	a := New(Config{MaxPlayers: 1})

	first := join(t, a)
	if _, err := a.Join("second"); !errors.Is(err, ErrFull) {
		t.Fatalf("second join err = %v, want ErrFull", err)
	}

	a.Leave(first)
	if _, err := a.Join("third"); err != nil {
		t.Fatalf("join after leave: %v", err)
	}
}

func TestOffensiveNamesBecomeAnonymous(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"Wendell", "Wendell"},
		{"  Ada\x00 ", "Ada"},
		{"", "Anonymous gopher"},
		{"FUCK", "Anonymous gopher"},
		{"sh1t lord", "Anonymous gopher"},
		{"n.a.z.i", "Anonymous gopher"},
		{"big ass", "Anonymous gopher"},
		{"Cass", "Cass"},
		{"Peacock", "Peacock"},
		{"Scunthorpe", "Scunthorpe"},
		{"Glass Assassin", "Glass Assassin"},
		{"Push It", "Push It"},
		{"Open Island", "Open Island"},
		{"f u c k", "Anonymous gopher"},
		{"sh!t", "Anonymous gopher"},
		{"dicks", "Anonymous gopher"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newPlayer(1, tt.name, false).Name; got != tt.want {
				t.Fatalf("name %q became %q, want %q", tt.name, got, tt.want)
			}
		})
	}
}

func TestSteeringIgnoresInvalidInput(t *testing.T) {
	p := newPlayer(1, "steady", false)
	p.Steer(1.5, 0.5)

	p.Steer(math.NaN(), 1)
	p.Steer(2, 3)

	if angle, throttle := p.heading(); float32(angle) != 2 || throttle != 1 {
		t.Fatalf("heading = (%v, %v), want (2, 1) with the throttle capped", angle, throttle)
	}
}

// step advances the world under its lock, as Step does, since bot
// goroutines may be reading it.
func step(a *Arena) {
	stepBy(a, dt)
}

func stepBy(a *Arena, seconds float64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	a.advance(seconds)
}

func join(t *testing.T, a *Arena) *Player {
	t.Helper()

	p, err := a.Join("gopher")
	if err != nil {
		t.Fatal(err)
	}
	p.Steer(0, 0)

	return p
}

func place(p *Player, x, y, mass float64) {
	p.x, p.y, p.mass = x, y, mass
	p.protectedUntil = time.Time{}
}

func countBots(a *Arena) int {
	count := 0
	for _, p := range a.players {
		if p.Bot {
			count++
		}
	}

	return count
}

func anyBot(a *Arena) *Player {
	for _, p := range a.players {
		if p.Bot {
			return p
		}
	}

	return nil
}

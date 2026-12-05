package arena

import (
	"bytes"
	"encoding/binary"
	"testing"
)

type decodedFrame struct {
	tick           uint32
	self           uint32
	camX, camY     float64
	selfRadius     float64
	gophers        []decodedGopher
	pelletPosition [][2]float64
	pelletHues     []uint8
}

type decodedGopher struct {
	id      uint32
	x, y, r float64
	hue     uint8
	human   bool
	self    bool
	name    string
}

func TestAFrameShowsWhatIsInThePlayersView(t *testing.T) {
	a := New(Config{MaxPlayers: 3})
	me, pal, stranger := join(t, a), join(t, a), join(t, a)
	me.Name, pal.Name = "me", "pal"
	place(me, 1000.5, 1000.25, spawnMass)
	place(pal, 1100, 1000, 20)
	place(stranger, 3500, 3500, spawnMass)
	a.pellets = []pellet{{x: 1050, y: 990, hue: 7}, {x: 3000, y: 3000, hue: 9}}
	a.tick = 41
	a.index()

	got := decode(t, a.frame(me, nil))

	if got.tick != 41 || got.self != me.ID {
		t.Fatalf("header tick %d self %d, want 41 and %d", got.tick, got.self, me.ID)
	}
	if got.camX != 1000.5 || got.camY != 1000.25 || got.selfRadius != fixed(radius(spawnMass)) {
		t.Fatalf("camera (%v, %v) radius %v, want (1000.5, 1000.25) and %v", got.camX, got.camY, got.selfRadius, fixed(radius(spawnMass)))
	}
	if len(got.gophers) != 2 {
		t.Fatalf("gophers in view = %d, want me and pal only", len(got.gophers))
	}
	for _, g := range got.gophers {
		switch g.id {
		case me.ID:
			if !g.self || !g.human || g.name != "me" {
				t.Fatalf("me decoded as %+v", g)
			}
		case pal.ID:
			if g.self || !g.human || g.name != "pal" || g.x != 1100 || g.r != fixed(radius(20)) || g.hue != pal.Hue {
				t.Fatalf("pal decoded as %+v", g)
			}
		default:
			t.Fatalf("unexpected gopher %d in view", g.id)
		}
	}
	if len(got.pelletHues) != 1 || got.pelletHues[0] != 7 || got.pelletPosition[0] != [2]float64{1050, 990} {
		t.Fatalf("pellets = %v at %v, want only hue 7 at (1050, 990)", got.pelletHues, got.pelletPosition)
	}
}

func TestAnEatenPlayersFrameHasNoRadius(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	me := join(t, a)
	place(me, 2000, 2000, spawnMass)
	me.die(3, "Gopher #9")
	a.index()

	got := decode(t, a.frame(me, nil))

	if got.selfRadius != 0 || got.camX != 2000 {
		t.Fatalf("eaten frame radius %v camera x %v, want 0 and 2000", got.selfRadius, got.camX)
	}
	for _, g := range got.gophers {
		if g.id == me.ID {
			t.Fatal("an eaten player is still drawn")
		}
	}
}

func TestAFullViewStillShowsThePlayer(t *testing.T) {
	a := New(Config{MaxPlayers: 1})
	a.pellets = nil
	me := join(t, a)
	place(me, 2000, 2000, spawnMass)
	for range maxFrameGophers + 100 {
		bot := newPlayer(a.nextID.Add(1), "", true)
		place(bot, 1300+float64(bot.ID%100), 1300, spawnMass)
		a.players[bot.ID] = bot
	}
	a.index()

	got := decode(t, a.frame(me, nil))

	if len(got.gophers) != maxFrameGophers {
		t.Fatalf("gophers = %d, want the cap of %d", len(got.gophers), maxFrameGophers)
	}
	if !got.gophers[0].self {
		t.Fatal("the player's own gopher was dropped from a full view")
	}
}

func decode(t *testing.T, frame []byte) decodedFrame {
	t.Helper()

	r := bytes.NewReader(frame)
	read := func(v any) {
		if err := binary.Read(r, binary.LittleEndian, v); err != nil {
			t.Fatalf("frame ended early: %v", err)
		}
	}
	position := func() float64 {
		var v uint16
		read(&v)

		return float64(v) / 16
	}

	var kind uint8
	read(&kind)
	if kind != frameState {
		t.Fatalf("frame kind = %d, want %d", kind, frameState)
	}

	var f decodedFrame
	read(&f.tick)
	read(&f.self)
	f.camX, f.camY, f.selfRadius = position(), position(), position()

	var gophers, pellets uint16
	read(&gophers)
	read(&pellets)

	for range gophers {
		var g decodedGopher
		var flags uint8
		read(&g.id)
		g.x, g.y, g.r = position(), position(), position()
		read(&g.hue)
		read(&flags)
		g.human, g.self = flags&1 != 0, flags&2 != 0
		if g.human {
			var length uint8
			read(&length)
			name := make([]byte, length)
			read(name)
			g.name = string(name)
		}
		f.gophers = append(f.gophers, g)
	}

	for range pellets {
		x, y := position(), position()
		var hue uint8
		read(&hue)
		f.pelletPosition = append(f.pelletPosition, [2]float64{x, y})
		f.pelletHues = append(f.pelletHues, hue)
	}

	if r.Len() != 0 {
		t.Fatalf("%d bytes left after the frame", r.Len())
	}

	return f
}

func fixed(v float64) float64 {
	return float64(uint16(v*16)) / 16
}

package arena

import (
	"encoding/binary"
	"math"
)

const (
	frameState = 1

	flagHuman = 1 << 0
	flagSelf  = 1 << 1

	// ViewBase and ViewPerRadius size a player's view: bigger gophers see further.
	ViewBase      = 800.0
	ViewPerRadius = 3.0

	maxFrameGophers  = 500
	maxFramePellets  = 800
	fixedPointScale  = 16
	maxFixedPosition = math.MaxUint16 / fixedPointScale
)

// frame appends the binary state of everything in p's view to buf. Positions
// and radii are fixed-point uint16s in sixteenths, so a frame stays small. The
// caller holds the read lock.
//
// Layout, little-endian:
//
//	u8 kind, u32 tick, u32 self id, u16 camera x, u16 camera y, u16 self radius (0 when eaten),
//	u16 gopher count, u16 pellet count,
//	gophers: u32 id, u16 x, u16 y, u16 radius, u8 hue, u8 flags, then for humans u8 name length and the name,
//	pellets: u16 x, u16 y, u8 hue.
func (a *Arena) frame(p *Player, buf []byte) []byte {
	selfRadius := 0.0
	if p.alive {
		selfRadius = p.radius()
	}
	view := ViewBase + selfRadius*ViewPerRadius

	buf = append(buf, frameState)
	buf = binary.LittleEndian.AppendUint32(buf, a.tick)
	buf = binary.LittleEndian.AppendUint32(buf, p.ID)
	buf = appendFixed(buf, p.x, p.y, selfRadius)

	counts := len(buf)
	buf = append(buf, 0, 0, 0, 0)

	var gophers uint16
	if p.alive {
		buf = appendGopher(buf, p, true)
		gophers++
	}
	a.grid.within(p.x-view, p.y-view, p.x+view, p.y+view, func(e entry[*Player]) {
		if e.value != p && e.value.alive && gophers < maxFrameGophers {
			buf = appendGopher(buf, e.value, false)
			gophers++
		}
	})

	var pellets uint16
	a.pelletGrid.within(p.x-view, p.y-view, p.x+view, p.y+view, func(e entry[int]) {
		if pellets < maxFramePellets {
			pel := a.pellets[e.value]
			buf = append(appendFixed(buf, pel.x, pel.y), pel.hue)
			pellets++
		}
	})

	binary.LittleEndian.PutUint16(buf[counts:], gophers)
	binary.LittleEndian.PutUint16(buf[counts+2:], pellets)

	return buf
}

func appendGopher(buf []byte, g *Player, self bool) []byte {
	var flags uint8
	if !g.Bot {
		flags |= flagHuman
	}
	if self {
		flags |= flagSelf
	}

	buf = binary.LittleEndian.AppendUint32(buf, g.ID)
	buf = appendFixed(buf, g.x, g.y, g.radius())
	buf = append(buf, g.Hue, flags)

	if g.Bot {
		return buf
	}

	length := min(len(g.Name), math.MaxUint8)

	return append(append(buf, uint8(length)), g.Name[:length]...)
}

func appendFixed(buf []byte, values ...float64) []byte {
	for _, v := range values {
		buf = binary.LittleEndian.AppendUint16(buf, uint16(min(max(v, 0), maxFixedPosition)*fixedPointScale))
	}

	return buf
}

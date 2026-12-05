package arena

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/coder/websocket"
)

const (
	maxMessageBytes = 512
	joinTimeout     = 15 * time.Second
	writeTimeout    = 5 * time.Second
)

// message is what a browser sends: a join with the player's name first, then
// steering, respawns, and swarm releases.
type message struct {
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Angle    float64 `json:"angle"`
	Throttle float64 `json:"throttle"`
}

// Serve plays one browser's game over conn until it disconnects. The calling
// goroutine reads the player's input while a second goroutine, the player's
// own, sends a frame of its view after every step.
func (a *Arena) Serve(ctx context.Context, conn *websocket.Conn) error {
	conn.SetReadLimit(maxMessageBytes)

	join, err := readJoin(ctx, conn)
	if err != nil {
		return err
	}

	p, err := a.Join(join.Name)
	if errors.Is(err, ErrFull) {
		return conn.Close(websocket.StatusTryAgainLater, "the arena is full, try again soon")
	}
	if err != nil {
		return err
	}
	defer a.Leave(p)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go a.stream(ctx, conn, p)

	return a.listen(ctx, conn, p)
}

func readJoin(ctx context.Context, conn *websocket.Conn) (message, error) {
	ctx, cancel := context.WithTimeout(ctx, joinTimeout)
	defer cancel()

	var join message
	if err := readMessage(ctx, conn, &join); err != nil {
		return join, err
	}
	if join.Type != "join" {
		return join, conn.Close(websocket.StatusPolicyViolation, "join first")
	}

	return join, nil
}

// listen applies the player's input until the socket closes.
func (a *Arena) listen(ctx context.Context, conn *websocket.Conn, p *Player) error {
	var swarmedAt time.Time

	for {
		var input message
		if err := readMessage(ctx, conn, &input); err != nil {
			return err
		}

		switch input.Type {
		case "steer":
			p.Steer(input.Angle, input.Throttle)
		case "respawn":
			a.Respawn(p)
		case "swarm":
			if time.Since(swarmedAt) < swarmCooldown {
				continue
			}
			swarmedAt = time.Now()

			if err := writeJSON(ctx, conn, map[string]any{"type": "swarm", "released": a.Swarm()}); err != nil {
				return err
			}
		}
	}
}

// stream is the player's goroutine: on every step it renders the player's
// view and sends it, and once a second it sends the meter. A slow browser
// misses frames instead of holding up the tick.
func (a *Arena) stream(ctx context.Context, conn *websocket.Conn, p *Player) {
	defer func() { _ = conn.CloseNow() }()

	welcome := map[string]any{"type": "welcome", "id": p.ID, "world": WorldSize, "tickRate": TickRate}
	if err := writeJSON(ctx, conn, welcome); err != nil {
		return
	}

	meter := time.NewTicker(time.Second)
	defer meter.Stop()

	var frame []byte
	wasAlive := true

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.done:
			return
		case <-meter.C:
			if stats := a.statsMessage(); stats != nil && write(ctx, conn, websocket.MessageText, stats) != nil {
				return
			}
		case <-p.wake:
			a.mu.RLock()
			frame = a.frame(p, frame[:0])
			alive, eatenBy := p.alive, p.eatenBy
			a.mu.RUnlock()

			if write(ctx, conn, websocket.MessageBinary, frame) != nil {
				return
			}
			a.meter.sent(len(frame))

			if wasAlive && !alive && writeJSON(ctx, conn, map[string]any{"type": "eaten", "by": eatenBy}) != nil {
				return
			}
			wasAlive = alive
		}
	}
}

func readMessage(ctx context.Context, conn *websocket.Conn, into *message) error {
	kind, data, err := conn.Read(ctx)
	if err != nil {
		return err
	}
	if kind != websocket.MessageText {
		return conn.Close(websocket.StatusUnsupportedData, "send JSON text messages")
	}
	if err := json.Unmarshal(data, into); err != nil {
		return conn.Close(websocket.StatusInvalidFramePayloadData, "send JSON text messages")
	}

	return nil
}

func writeJSON(ctx context.Context, conn *websocket.Conn, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return write(ctx, conn, websocket.MessageText, data)
}

func write(ctx context.Context, conn *websocket.Conn, kind websocket.MessageType, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()

	return conn.Write(ctx, kind, data)
}

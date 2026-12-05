package arena

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	maxMessageBytes = 512
	joinTimeout     = 5 * time.Second
	writeTimeout    = 5 * time.Second
)

// errBadMessage ends a connection that sent something other than a JSON text message.
var errBadMessage = errors.New("arena: the client sent a malformed message")

// message is what a browser sends: a join with the player's name first, then
// steering, respawns, and swarm releases.
type message struct {
	Type     string  `json:"type"`
	Name     string  `json:"name"`
	Angle    float64 `json:"angle"`
	Throttle float64 `json:"throttle"`
}

// Admit reserves one of address's sockets, so one visitor can't fill the
// arena alone. It reports false when the address already holds its share;
// otherwise call release once the socket closes.
func (a *Arena) Admit(address string) (release func(), ok bool) {
	a.sockets.mu.Lock()
	defer a.sockets.mu.Unlock()

	if a.sockets.byAddress[address] >= a.config.MaxPerAddress {
		return nil, false
	}
	a.sockets.byAddress[address]++

	return sync.OnceFunc(func() {
		a.sockets.mu.Lock()
		defer a.sockets.mu.Unlock()

		if a.sockets.byAddress[address]--; a.sockets.byAddress[address] == 0 {
			delete(a.sockets.byAddress, address)
		}
	}), true
}

// Serve plays one browser's game over conn until it disconnects. The calling
// goroutine reads the player's input while a second goroutine, the player's
// own, sends a frame of its view after every step and is the socket's only
// writer.
func (a *Arena) Serve(ctx context.Context, conn *websocket.Conn) error {
	conn.SetReadLimit(maxMessageBytes)

	var input bytes.Buffer
	join, err := readJoin(ctx, conn, &input)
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

	notices := make(chan any, 1)
	go a.stream(ctx, conn, p, notices)

	return a.listen(conn, p, &input, notices)
}

func readJoin(ctx context.Context, conn *websocket.Conn, buffer *bytes.Buffer) (message, error) {
	ctx, cancel := context.WithTimeout(ctx, joinTimeout)
	defer cancel()

	var join message
	if err := readMessage(ctx, conn, buffer, &join); err != nil {
		return join, err
	}
	if join.Type != "join" {
		return join, errors.Join(errBadMessage, conn.Close(websocket.StatusPolicyViolation, "join first"))
	}

	return join, nil
}

// listen applies the player's input until the socket closes. Its reads
// carry no context, because the stream closes the socket when the player
// leaves, and a cancellable context costs a timer callback on every read.
func (a *Arena) listen(conn *websocket.Conn, p *Player, buffer *bytes.Buffer, notices chan<- any) error {
	var swarmedAt time.Time

	for {
		var input message
		if err := readMessage(context.Background(), conn, buffer, &input); err != nil {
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

			select {
			case notices <- map[string]any{"type": "swarm", "released": a.Swarm()}:
			default:
			}
		}
	}
}

// stream is the player's goroutine: on every step it renders the player's
// view and sends it, and once a second it sends the meter. A slow browser
// misses frames instead of holding up the tick, and one that stops reading
// for writeTimeout loses its socket.
func (a *Arena) stream(ctx context.Context, conn *websocket.Conn, p *Player, notices <-chan any) {
	defer func() { _ = conn.CloseNow() }()

	s := socket{conn: conn, deadline: time.AfterFunc(writeTimeout, func() { _ = conn.CloseNow() })}
	s.deadline.Stop()
	defer s.deadline.Stop()

	welcome := map[string]any{"type": "welcome", "id": p.ID, "name": p.Name, "world": WorldSize, "tickRate": TickRate}
	if err := a.writeJSON(s, welcome); err != nil {
		return
	}

	statsTicker := time.NewTicker(time.Second)
	defer statsTicker.Stop()

	var frame []byte
	wasAlive := true

	for {
		select {
		case <-ctx.Done():
			return
		case <-p.done:
			return
		case notice := <-notices:
			if a.writeJSON(s, notice) != nil {
				return
			}
		case <-statsTicker.C:
			if stats := a.statsMessage(); stats != nil && a.write(s, websocket.MessageText, stats) != nil {
				return
			}
		case <-p.wake:
			a.mu.RLock()
			frame = a.frame(p, frame[:0])
			alive, eatenBy := p.alive, p.eatenBy
			a.mu.RUnlock()

			if a.write(s, websocket.MessageBinary, frame) != nil {
				return
			}
			a.meter.frames.Add(1)

			if wasAlive && !alive && a.writeJSON(s, map[string]any{"type": "eaten", "by": eatenBy}) != nil {
				return
			}
			wasAlive = alive
		}
	}
}

// socket is the stream's side of a connection: a write that stalls past
// writeTimeout trips deadline, which closes the connection.
type socket struct {
	conn     *websocket.Conn
	deadline *time.Timer
}

// readMessage decodes one JSON text message, reading it into buffer so a
// player's input reuses the same memory.
func readMessage(ctx context.Context, conn *websocket.Conn, buffer *bytes.Buffer, into *message) error {
	kind, reader, err := conn.Reader(ctx)
	if err != nil {
		return err
	}
	if kind != websocket.MessageText {
		return errors.Join(errBadMessage, conn.Close(websocket.StatusUnsupportedData, "send JSON text messages"))
	}

	buffer.Reset()
	if _, err := buffer.ReadFrom(reader); err != nil {
		return err
	}
	if err := json.Unmarshal(buffer.Bytes(), into); err != nil {
		return errors.Join(errBadMessage, conn.Close(websocket.StatusInvalidFramePayloadData, "send JSON text messages"))
	}

	return nil
}

func (a *Arena) writeJSON(s socket, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("arena: encode message: %w", err)
	}

	return a.write(s, websocket.MessageText, data)
}

// write sends one message and counts its bytes for the meter.
func (a *Arena) write(s socket, kind websocket.MessageType, data []byte) error {
	s.deadline.Reset(writeTimeout)
	defer s.deadline.Stop()

	if err := s.conn.Write(context.Background(), kind, data); err != nil {
		return err
	}
	a.meter.bytes.Add(int64(len(data)))

	return nil
}

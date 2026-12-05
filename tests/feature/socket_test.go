package feature_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"app/services"
	"app/tests"
)

func TestAPlayerJoinsSteersAndLeavesOverTheSocket(t *testing.T) {
	server, app := tests.Server(t, nil)
	arena := services.From(app.Context(t.Context())).Arena

	conn, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()

	send(t, conn, map[string]any{"type": "join", "name": "Wendell"})
	welcome := readText(t, conn)
	if welcome["type"] != "welcome" || welcome["id"] == nil || welcome["name"] != "Wendell" {
		t.Fatalf("first message = %v, want a welcome with the player's id and name", welcome)
	}

	send(t, conn, map[string]any{"type": "steer", "angle": 0, "throttle": 1})
	if err := arena.Step(t.Context()); err != nil {
		t.Fatal(err)
	}

	kind, frame, err := conn.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.MessageBinary || len(frame) == 0 || frame[0] != 1 {
		t.Fatalf("after a step got %v message starting %v, want a binary state frame", kind, frame[:min(len(frame), 1)])
	}

	if err := arena.Measure(t.Context()); err != nil {
		t.Fatal(err)
	}
	if stats := readUntil(t, conn, "stats"); stats["players"] != 1.0 {
		t.Fatalf("stats players = %v, want 1", stats["players"])
	}

	send(t, conn, map[string]any{"type": "swarm"})
	send(t, conn, map[string]any{"type": "swarm"})
	send(t, conn, map[string]any{"type": "steer", "angle": 1, "throttle": 1})
	if swarm := readUntil(t, conn, "swarm"); swarm["released"] != 0.0 {
		t.Fatalf("swarm released %v, want 0 with no swarm allowed in tests", swarm["released"])
	}

	if err := conn.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		if err := arena.Measure(t.Context()); err != nil {
			t.Fatal(err)
		}
		if arena.Stats().Players == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the player is still in the arena after the socket closed")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestTheSocketTurnsPlayersAwayWhenTheArenaIsFull(t *testing.T) {
	server, _ := tests.Server(t, map[string]string{"SWARM_MAX_PLAYERS": "0"})

	conn, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()

	send(t, conn, map[string]any{"type": "join", "name": "late"})
	_, _, err = conn.Read(t.Context())

	if status := websocket.CloseStatus(err); status != websocket.StatusTryAgainLater {
		t.Fatalf("close status = %v (%v), want StatusTryAgainLater", status, err)
	}
}

func TestOneAddressCannotHoldMoreSocketsThanItsShare(t *testing.T) {
	server, _ := tests.Server(t, map[string]string{"SWARM_MAX_PER_IP": "1"})
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	first, _, err := websocket.Dial(t.Context(), url, nil)
	if err != nil {
		t.Fatal(err)
	}

	second, _, err := websocket.Dial(t.Context(), url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = second.CloseNow() }()
	_, _, err = second.Read(t.Context())
	if status := websocket.CloseStatus(err); status != websocket.StatusTryAgainLater {
		t.Fatalf("second socket from one address closed with %v (%v), want StatusTryAgainLater", status, err)
	}

	if err := first.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for {
		again, _, err := websocket.Dial(t.Context(), url, nil)
		if err == nil {
			_ = again.CloseNow()
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("the address never got its socket back after closing it: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestAMalformedJoinNeverEntersTheArena(t *testing.T) {
	server, app := tests.Server(t, nil)
	arena := services.From(app.Context(t.Context())).Arena

	conn, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()

	if err := conn.Write(t.Context(), websocket.MessageText, []byte(`{"type":"join","name":"x","angle":"oops"}`)); err != nil {
		t.Fatal(err)
	}
	_, _, err = conn.Read(t.Context())

	if status := websocket.CloseStatus(err); status != websocket.StatusInvalidFramePayloadData {
		t.Fatalf("close status = %v (%v), want StatusInvalidFramePayloadData", status, err)
	}
	if err := arena.Measure(t.Context()); err != nil {
		t.Fatal(err)
	}
	if players := arena.Stats().Players; players != 0 {
		t.Fatalf("players = %d after a malformed join, want 0", players)
	}
}

// readUntil skips frames and other messages until one of the given type
// arrives, so a single swarm reply proves the cooldown dropped the second.
func readUntil(t *testing.T, conn *websocket.Conn, kind string) map[string]any {
	t.Helper()

	for {
		messageKind, data, err := conn.Read(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if messageKind != websocket.MessageText {
			continue
		}

		var message map[string]any
		if err := json.Unmarshal(data, &message); err != nil {
			t.Fatal(err)
		}
		if message["type"] == kind {
			return message
		}
		if message["type"] == "swarm" {
			t.Fatalf("got an unexpected second swarm reply while waiting for %q", kind)
		}
	}
}

func send(t *testing.T, conn *websocket.Conn, message map[string]any) {
	t.Helper()

	data, err := json.Marshal(message)
	if err != nil {
		t.Fatal(err)
	}
	if err := conn.Write(t.Context(), websocket.MessageText, data); err != nil {
		t.Fatal(err)
	}
}

func readText(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()

	kind, data, err := conn.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if kind != websocket.MessageText {
		t.Fatalf("got a %v message, want text", kind)
	}

	var message map[string]any
	if err := json.Unmarshal(data, &message); err != nil {
		t.Fatal(err)
	}

	return message
}

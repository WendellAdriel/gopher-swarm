package feature_test

import (
	"strings"
	"testing"

	"github.com/coder/websocket"

	"app/tests"
)

func TestTheSocketEchoesThroughTheFramework(t *testing.T) {
	server, _ := tests.Server(t)

	conn, _, err := websocket.Dial(t.Context(), "ws"+strings.TrimPrefix(server.URL, "http")+"/ws", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.CloseNow() }()

	if err := conn.Write(t.Context(), websocket.MessageText, []byte("hello gopher")); err != nil {
		t.Fatal(err)
	}

	_, message, err := conn.Read(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if string(message) != "hello gopher" {
		t.Fatalf("echo = %q, want %q", message, "hello gopher")
	}
}

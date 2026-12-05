package gamesocket

import (
	"net/http"

	"github.com/coder/websocket"
)

// Show upgrades the request to a WebSocket and echoes every message back.
func Show(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()

	ctx := r.Context()
	for {
		kind, message, err := conn.Read(ctx)
		if err != nil {
			return
		}

		if err := conn.Write(ctx, kind, message); err != nil {
			return
		}
	}
}

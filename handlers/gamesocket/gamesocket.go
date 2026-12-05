package gamesocket

import (
	"net/http"

	"github.com/coder/websocket"

	"app/services"
)

// Show upgrades the request to a WebSocket and plays the visitor's game on it.
func Show(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer func() { _ = conn.CloseNow() }()

	_ = services.From(r.Context()).Arena.Serve(r.Context(), conn)
}

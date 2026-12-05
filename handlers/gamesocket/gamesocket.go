package gamesocket

import (
	"net/http"

	"github.com/coder/websocket"
	"go.laravel.com/web"

	"app/services"
)

// Show upgrades the request to a WebSocket and plays the visitor's game on it.
// Each IP address may hold only a few sockets at once.
func Show(r *web.Request) *web.Response {
	arena := services.From(r.Context()).Arena

	return web.WrapHandler(http.HandlerFunc(func(w http.ResponseWriter, hr *http.Request) {
		release, ok := arena.Admit(r.IP())
		if !ok {
			http.Error(w, "Too many games from your address", http.StatusTooManyRequests)

			return
		}
		defer release()

		conn, err := websocket.Accept(w, hr, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()

		_ = arena.Serve(hr.Context(), conn)
	}))(r)
}

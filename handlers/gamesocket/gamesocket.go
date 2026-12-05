package gamesocket

import (
	"log/slog"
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
		conn, err := websocket.Accept(w, hr, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.CloseNow() }()

		// Browsers hide a refused handshake's reason, so a refused visitor
		// is accepted and then told why on close.
		release, ok := arena.Admit(r.IP())
		if !ok {
			slog.WarnContext(r, "Socket refused: the address holds too many games.", "ip", r.IP())
			_ = conn.Close(websocket.StatusTryAgainLater, "Too many games are open from your network. Close one and try again.")

			return
		}
		defer release()

		_ = arena.Serve(hr.Context(), conn)
	}))(r)
}

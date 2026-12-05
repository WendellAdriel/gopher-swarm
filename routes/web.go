package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/game"
	"app/handlers/gamesocket"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", game.Show)
	route.Handle("GET /ws", http.HandlerFunc(gamesocket.Show))

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

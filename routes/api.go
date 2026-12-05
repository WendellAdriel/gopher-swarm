package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/gamestats"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/stats", gamestats.Show)
}

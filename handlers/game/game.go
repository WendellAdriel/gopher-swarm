package game

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/arena"
	"app/services"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Game", inertia.Props{
		"socketPath": "/ws",
		"hallOfFame": services.From(r).Leaderboard.Top(r),
		"world": map[string]float64{
			"size":          arena.WorldSize,
			"tickRate":      arena.TickRate,
			"viewBase":      arena.ViewBase,
			"viewPerRadius": arena.ViewPerRadius,
		},
	})
}

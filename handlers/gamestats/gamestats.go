package gamestats

import (
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	return web.JSON(services.From(r).Arena.Stats())
}

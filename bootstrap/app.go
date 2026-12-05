package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Configure: configure,
		Services:  laravel.BuildServices(services.New),
	}
}

func configure(cfg *config.Config, env *config.Env) {
	// The arena keeps nothing in cookies across restarts, so a per-boot key is enough when none is set...
	if cfg.App.Key == "" {
		cfg.App.Key = crypt.GenerateKey(cfg.App.Cipher)
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name": config.From(r).App.Name,
	}, nil
}

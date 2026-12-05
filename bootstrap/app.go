package bootstrap

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/arena"
	"app/database/migrations"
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
		Views:      resources.Views,
		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Head: head.Config{
			Defaults: head.Head{
				Description: "An MMO browser arena where every gopher is a goroutine, running in one small Laravel for Go binary.",
				Canonical:   head.CurrentURL(),
				Type:        "website",
				SiteName:    "Gopher Swarm",
				Images:      []head.Image{{URL: "/og.jpg", Alt: "Gopher Swarm: a dark arena full of colorful gophers", Width: 1200, Height: 630}},
				TwitterCard: "summary_large_image",
				ThemeColors: []head.ThemeColor{{Color: "#0b1020"}},
				Icons: []head.Icon{
					{Href: "/favicon.ico", Sizes: "48x48 32x32 16x16"},
					head.AppleTouchIcon("/apple-touch-icon.png", "180x180"),
				},
			},
		},

		Ticks: []laravel.Tick{
			{
				Name:  "arena-step",
				Every: time.Second / arena.TickRate,
				When:  onServer,
				Run: func(ctx context.Context) error {
					return services.From(ctx).Arena.Step(ctx)
				},
			},
			{
				Name:        "arena-meter",
				Every:       time.Second,
				Immediately: true,
				When:        onServer,
				Run: func(ctx context.Context) error {
					return services.From(ctx).Arena.Measure(ctx)
				},
			},
		},

		Configure: configure,
		Services:  laravel.BuildServices(services.New),
	}
}

func onServer(host laravel.Host) bool {
	return host.IsServer()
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

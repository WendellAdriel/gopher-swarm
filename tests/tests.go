package tests

import (
	"log/slog"
	"maps"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"app/bootstrap"
)

var env = map[string]string{
	"APP_NAME":          "Gopher Swarm",
	"APP_ENV":           "testing",
	"APP_DEBUG":         "true",
	"CACHE_STORE":       "memory",
	"INERTIA_SSR":       "false",
	"OTEL_SDK_DISABLED": "true",
	"QUEUE_CONNECTION":  "sync",
	"SESSION_DRIVER":    "memory",
	"SWARM_BOTS":        "0",
	"SWARM_MAX_SWARM":   "0",
}

// New builds a test client whose database is a fresh SQLite database in
// memory, built by the application's migrations.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	vars := maps.Clone(env)
	vars["DATABASE_URL"] = "sqlite:storage/testing.sqlite"
	with = append([]laraveltest.Option{laraveltest.Env(vars), laraveltest.RefreshDatabase}, with...)

	options := bootstrap.Options()
	options.Drivers = append(options.Drivers, sqlite.Driver)

	return laraveltest.New(t, options, with...)
}

// Server runs the application on a real listener, for clients such as
// WebSockets that need a connection the test client can't provide.
func Server(t testing.TB, overrides map[string]string) (*httptest.Server, *laravel.App) {
	t.Helper()

	vars := maps.Clone(env)
	maps.Copy(vars, overrides)
	vars["APP_KEY"] = crypt.GenerateKey(crypt.AES256CBC)

	options := bootstrap.Options()
	options.Logger = slog.New(web.LogHandler(slog.NewTextHandler(t.Output(), nil)))
	options.Env = config.NewEnv(vars)
	options.Config = config.FromEnv(options.Env)

	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}

	server := httptest.NewServer(app)
	t.Cleanup(func() {
		server.Close()
		_ = app.Close()
	})

	return server, app
}

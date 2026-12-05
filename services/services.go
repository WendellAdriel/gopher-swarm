package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/arena"
)

type Services struct {
	Arena *arena.Arena
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Arena: arena.New(arena.Config{
			Bots:          env.Int("SWARM_BOTS", 300),
			MaxSwarm:      env.Int("SWARM_MAX_SWARM", 1000),
			MaxPlayers:    env.Int("SWARM_MAX_PLAYERS", 300),
			MaxPerAddress: env.Int("SWARM_MAX_PER_IP", 20),
		}),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

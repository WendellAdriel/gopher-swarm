package services

import (
	"context"
	"log/slog"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/arena"
	"app/leaderboard"
)

// saveTimeout leaves room for a sleeping database to wake up.
const saveTimeout = 10 * time.Second

type Services struct {
	Arena       *arena.Arena
	Leaderboard *leaderboard.Board
}

func New(env *config.Env, app *laravel.App) Services {
	board := leaderboard.New()
	persist := env.String("DATABASE_URL", "") != ""

	return Services{
		Arena: arena.New(arena.Config{
			Bots:          env.Int("SWARM_BOTS", 300),
			MaxSwarm:      env.Int("SWARM_MAX_SWARM", 1000),
			MaxPlayers:    env.Int("SWARM_MAX_PLAYERS", 300),
			MaxPerAddress: env.Int("SWARM_MAX_PER_IP", 20),
			Finished: func(score arena.Score) {
				entry := leaderboard.Entry{Name: score.Name, Mass: score.Mass}
				if board.Record(entry) && persist {
					go save(app, entry)
				}
			},
		}),
		Leaderboard: board,
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

// save stores a score that made the board, off the arena's lock.
func save(app *laravel.App, entry leaderboard.Entry) {
	ctx, cancel := context.WithTimeout(app.Context(context.Background()), saveTimeout)
	defer cancel()

	if err := leaderboard.Save(ctx, entry); err != nil {
		slog.WarnContext(ctx, "A leaderboard score couldn't be saved.", "name", entry.Name, "mass", entry.Mass, "error", err)
	}
}

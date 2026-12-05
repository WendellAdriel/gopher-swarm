// Package leaderboard keeps the all-time best scores, shown in the lobby.
package leaderboard

import (
	"cmp"
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"

	"app/arena"
)

const (
	// Size is how many scores the board shows.
	Size = 10
	// loadWait is how long the lobby waits for the saved scores before
	// showing what this process has, so a sleeping or stuck database never
	// holds up the page.
	loadWait = 2 * time.Second
	// loadTimeout leaves room for a sleeping database to wake up.
	loadTimeout = 10 * time.Second
)

// Entry is one player's best score.
type Entry struct {
	Name string `json:"name"`
	Mass int    `json:"mass"`
}

// Board holds the best scores in memory, so showing it never waits on the
// database and only a score that makes the board needs a write.
type Board struct {
	mu      sync.Mutex
	entries []Entry
	loaded  bool
	// loading is closed when the load in progress finishes, and nil when
	// none is running.
	loading chan struct{}
}

// New returns an empty board.
func New() *Board {
	return &Board{}
}

// Record puts a finished life's score on the board when it beats the last
// place, and reports whether it did, so the caller knows to save it.
func (b *Board) Record(e Entry) bool {
	if e.Name == arena.AnonymousName || e.Mass <= 0 {
		return false
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	return b.add(e)
}

// Top returns the board, best first. Until the saved scores have loaded, it
// starts one load and waits up to loadWait for it, so the board survives
// deploys without letting the database slow the lobby down.
func (b *Board) Top(ctx context.Context) []Entry {
	if done := b.load(ctx); done != nil {
		select {
		case <-done:
		case <-time.After(loadWait):
		case <-ctx.Done():
		}
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.entries)
}

// load reads the saved scores in the background the first time, merging
// them with the scores this process has seen. It returns a channel that
// closes when the load finishes, or nil when there is nothing to wait for.
// A failed load is logged and tried again on the next call.
func (b *Board) load(ctx context.Context) <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.loaded || config.From(ctx).Database.URL == "" {
		return nil
	}
	if b.loading != nil {
		return b.loading
	}

	done := make(chan struct{})
	b.loading = done
	go func() {
		defer close(done)

		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loadTimeout)
		defer cancel()
		saved, err := db.Table("scores").Select("name", "mass").OrderByDesc("mass").Limit(Size).Get[Entry](ctx)

		b.mu.Lock()
		defer b.mu.Unlock()

		b.loading = nil
		if err != nil {
			slog.WarnContext(ctx, "The leaderboard couldn't be loaded.", "error", err)

			return
		}
		for _, e := range saved {
			b.add(e)
		}
		b.loaded = true
	}()

	return done
}

// Save stores e, keeping each name's best score when the name is already saved.
func Save(ctx context.Context, e Entry) error {
	_, err := db.Table("scores").UpsertSet(ctx,
		[]db.Values{{"name": e.Name, "mass": e.Mass}},
		[]string{"name"},
		db.Values{"mass": db.Raw("case when ? > scores.mass then ? else scores.mass end", db.Excluded("mass"), db.Excluded("mass"))},
	)

	if err != nil {
		return fmt.Errorf("leaderboard: save score: %w", err)
	}

	return nil
}

// add merges e into the board. The caller holds the lock.
func (b *Board) add(e Entry) bool {
	if i := slices.IndexFunc(b.entries, func(other Entry) bool { return other.Name == e.Name }); i >= 0 {
		if b.entries[i].Mass >= e.Mass {
			return false
		}
		b.entries[i].Mass = e.Mass
	} else if len(b.entries) < Size {
		b.entries = append(b.entries, e)
	} else if e.Mass > b.entries[len(b.entries)-1].Mass {
		b.entries[len(b.entries)-1] = e
	} else {
		return false
	}

	slices.SortStableFunc(b.entries, func(x, y Entry) int { return cmp.Compare(y.Mass, x.Mass) })

	return true
}

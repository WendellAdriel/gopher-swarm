// Package leaderboard keeps the all-time best scores, shown in the lobby.
package leaderboard

import (
	"cmp"
	"context"
	"log/slog"
	"slices"
	"sync"

	"go.laravel.com/config"
	"go.laravel.com/db"
)

// Size is how many scores the board shows.
const Size = 10

// anonymous is the name players get when they pick none or an offensive one.
const anonymous = "Anonymous gopher"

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
}

// New returns an empty board.
func New() *Board {
	return &Board{}
}

// Record puts a finished life's score on the board when it beats the last
// place, and reports whether it did, so the caller knows to save it.
func (b *Board) Record(e Entry) bool {
	if e.Name == anonymous || e.Mass <= 0 {
		return false
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	return b.add(e)
}

// Top returns the board, best first. The first call reads the saved scores,
// so the board survives deploys; when the database can't be reached, the
// board shows what this process has seen and tries again next time.
func (b *Board) Top(ctx context.Context) []Entry {
	b.mu.Lock()
	loaded := b.loaded
	b.mu.Unlock()

	if !loaded && config.From(ctx).Database.URL != "" {
		saved, err := db.Table("scores").Select("name", "mass").OrderByDesc("mass").Limit(Size).Get[Entry](ctx)
		if err != nil {
			slog.WarnContext(ctx, "The leaderboard couldn't be loaded.", "error", err)
		}

		b.mu.Lock()
		if err == nil {
			for _, e := range saved {
				b.add(e)
			}
			b.loaded = true
		}
		b.mu.Unlock()
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	return slices.Clone(b.entries)
}

// Save stores e, keeping each name's best score when the name is already saved.
func Save(ctx context.Context, e Entry) error {
	_, err := db.Table("scores").UpsertSet(ctx,
		[]db.Values{{"name": e.Name, "mass": e.Mass}},
		[]string{"name"},
		db.Values{"mass": db.Raw("case when ? > scores.mass then ? else scores.mass end", db.Excluded("mass"), db.Excluded("mass"))},
	)

	return err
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

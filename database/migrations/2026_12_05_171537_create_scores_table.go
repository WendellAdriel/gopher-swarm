package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScoresTable(ctx context.Context) error {
	return schema.Create(ctx, "scores", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Length(16).Unique()
		table.Integer("mass")
	})
}

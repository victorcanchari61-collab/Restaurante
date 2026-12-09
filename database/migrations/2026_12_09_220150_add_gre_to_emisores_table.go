package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGreToEmisoresTable(ctx context.Context) error {
	return schema.Alter(ctx, "emisores", func(table *schema.Blueprint) {
	})
}

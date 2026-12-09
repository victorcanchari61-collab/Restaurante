package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPersonalTables(ctx context.Context) error {
	return schema.Create(ctx, "personal_tables", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamps()
	})
}

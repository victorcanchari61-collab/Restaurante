package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGuiasTable(ctx context.Context) error {
	return schema.Create(ctx, "guias", func(table *schema.Blueprint) {
		table.ID()
		table.Timestamps()
	})
}

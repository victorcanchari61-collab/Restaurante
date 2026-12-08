package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDescripcionToRolesTable(ctx context.Context) error {
	return schema.Alter(ctx, "roles", func(table *schema.Blueprint) {
		table.String("descripcion").Nullable()
	})
}

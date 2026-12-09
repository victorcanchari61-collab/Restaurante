package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addGreToSucursalesTable(ctx context.Context) error {
	return schema.Alter(ctx, "sucursales", func(table *schema.Blueprint) {
	})
}

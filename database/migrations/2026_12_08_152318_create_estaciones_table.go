package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEstacionesTable(ctx context.Context) error {
	return schema.Create(ctx, "estaciones", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(100).Unique()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
}

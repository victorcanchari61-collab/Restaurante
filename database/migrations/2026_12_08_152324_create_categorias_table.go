package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCategoriasTable(ctx context.Context) error {
	return schema.Create(ctx, "categorias", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(100).Unique()
		table.Integer("orden").Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
}

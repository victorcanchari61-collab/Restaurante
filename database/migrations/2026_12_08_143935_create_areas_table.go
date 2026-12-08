package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAreasTable(ctx context.Context) error {
	return schema.Create(ctx, "areas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("nombre")
		table.Integer("orden").Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()

		table.Unique("sucursal_id", "nombre")
	})
}

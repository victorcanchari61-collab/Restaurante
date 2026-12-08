package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Cada sucursal numera sus comprobantes con series propias: F001, B001, NV01…
func createSeriesTable(ctx context.Context) error {
	return schema.Create(ctx, "series", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("tipo").Length(2)
		table.String("serie").Length(4)
		table.Integer("ultimo").Default(0)
		table.Timestamps()

		table.Unique("tipo", "serie")
		table.Index("sucursal_id", "tipo")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMesasTable(ctx context.Context) error {
	return schema.Create(ctx, "mesas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("area_id").Constrained().CascadeOnDelete()
		table.String("numero").Length(20)
		table.Integer("capacidad").Default(4)
		table.String("forma").Length(20).Default("cuadrada")
		table.Integer("posicion_x").Default(0)
		table.Integer("posicion_y").Default(0)
		table.String("estado").Length(20).Default("libre")
		table.Timestamps()

		table.Unique("area_id", "numero")
	})
}

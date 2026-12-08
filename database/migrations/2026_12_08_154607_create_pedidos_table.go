package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPedidosTable(ctx context.Context) error {
	return schema.Create(ctx, "pedidos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("mesa_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("tipo").Length(20).Default("mesa")
		table.String("estado").Length(20).Default("abierto")
		table.Integer("personas").Default(1)
		table.Decimal("total", 10, 2).Default(0)
		table.Integer("rondas").Default(0)
		table.Timestamps()

		table.Index("sucursal_id", "estado")
		table.Index("mesa_id", "estado")
	})
}

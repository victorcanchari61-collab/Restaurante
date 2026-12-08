package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPedidoItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "pedido_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pedido_id").Constrained().CascadeOnDelete()
		table.ForeignID("producto_id").Constrained().RestrictOnDelete()
		// Nombre, precio y estación se copian al enviar: si luego cambia la carta, el pedido no cambia.
		table.ForeignID("estacion_id").Nullable().References("estaciones").NullOnDelete()
		table.String("nombre").Length(150)
		table.Decimal("precio", 10, 2)
		table.Integer("cantidad")
		table.String("nota").Nullable()
		table.Integer("ronda")
		table.String("estado").Length(20).Default("enviado")
		table.Timestamps()

		table.Index("estacion_id", "estado")
	})
}

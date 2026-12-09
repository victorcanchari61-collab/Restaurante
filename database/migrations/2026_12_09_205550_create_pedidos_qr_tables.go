package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los pedidos que el cliente manda desde la carta QR de su mesa: esperan a que el personal los
// confirme (y pasen al pedido de la mesa, rumbo a cocina) o los rechace.
func createPedidosQrTables(ctx context.Context) error {
	if err := schema.Create(ctx, "pedidos_qr", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("mesa_id").References("mesas").CascadeOnDelete()
		table.String("codigo").Length(40).Unique()
		table.String("cliente_nombre").Length(60).Nullable()
		table.Decimal("total", 12, 2)
		table.String("estado").Length(12)
		table.ForeignID("pedido_id").Nullable().References("pedidos").NullOnDelete()
		table.Integer("ronda").Nullable()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("motivo").Length(150).Nullable()
		table.Timestamp("resuelto_en").Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "estado")
		table.Index("mesa_id", "estado")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "pedido_qr_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pedido_qr_id").References("pedidos_qr").CascadeOnDelete()
		table.ForeignID("producto_id").References("productos").CascadeOnDelete()
		table.String("nombre").Length(150)
		table.Decimal("precio", 12, 2)
		table.Integer("cantidad")
		table.String("nota").Length(120).Nullable()
		table.Timestamps()
	})
}

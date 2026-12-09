package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que la sucursal paga y no es mercadería: luz, agua, alquiler, sueldos, mantenimiento.
// Junto con las compras, dice cuánto queda de lo vendido.
func createGastosTable(ctx context.Context) error {
	return schema.Create(ctx, "gastos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("proveedor_id").Nullable().References("proveedores").NullOnDelete()
		table.String("categoria").Length(20)
		table.String("concepto").Length(150)
		table.Decimal("monto", 12, 2)
		table.Date("fecha")
		table.String("metodo").Length(15)
		table.String("tipo_doc").Length(12)
		table.String("numero").Length(30).Nullable()
		table.ForeignID("caja_movimiento_id").Nullable().References("caja_movimientos").NullOnDelete()
		table.String("estado").Length(10)
		table.Timestamp("anulado_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que un cliente quedó debiendo de una venta al crédito y cada abono con que la va pagando,
// con la caja o la cuenta adonde entró la plata.
func createCuentasPorCobrarTables(ctx context.Context) error {
	if err := schema.Create(ctx, "cuentas_por_cobrar", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("cliente_id").References("clientes").RestrictOnDelete()
		table.ForeignID("pedido_id").Nullable().References("pedidos").NullOnDelete()
		table.ForeignID("comprobante_id").Nullable().References("comprobantes").NullOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Date("fecha")
		table.Date("vence_en")
		table.Decimal("monto", 12, 2)
		table.Decimal("abonado", 12, 2).Default(0)
		table.String("estado").Length(10)
		table.Timestamp("anulada_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("cliente_id", "estado")
		table.Index("sucursal_id", "estado")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "abonos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cuenta_por_cobrar_id").References("cuentas_por_cobrar").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("metodo").Length(15)
		table.Decimal("monto", 12, 2)
		table.ForeignID("caja_movimiento_id").Nullable().References("caja_movimientos").NullOnDelete()
		table.ForeignID("cuenta_movimiento_id").Nullable().References("cuenta_movimientos").NullOnDelete()
		table.String("nota").Length(150).Nullable()
		table.String("estado").Length(10)
		table.Timestamp("anulado_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
	})
}

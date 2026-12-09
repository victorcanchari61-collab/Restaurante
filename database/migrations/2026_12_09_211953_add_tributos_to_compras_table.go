package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El IGV de la compra (para el Registro de Compras), la detracción con la constancia de su depósito
// en el Banco de la Nación y la retención con su comprobante. Al proveedor se le paga el total menos
// ambas.
func addTributosToComprasTable(ctx context.Context) error {
	return schema.Alter(ctx, "compras", func(table *schema.Blueprint) {
		table.Decimal("igv", 12, 2).Nullable().After("total")
		table.String("detraccion_codigo").Length(3).Nullable().After("pagado")
		table.Decimal("detraccion_porcentaje", 5, 2).Nullable().After("detraccion_codigo")
		table.Decimal("detraccion_monto", 12, 2).Default(0).After("detraccion_porcentaje")
		table.String("detraccion_constancia").Length(20).Nullable().After("detraccion_monto")
		table.Date("detraccion_fecha").Nullable().After("detraccion_constancia")
		table.ForeignID("detraccion_movimiento_id").Nullable().After("detraccion_fecha").References("cuenta_movimientos").NullOnDelete()
		table.Decimal("retencion_porcentaje", 5, 2).Nullable().After("detraccion_movimiento_id")
		table.Decimal("retencion_monto", 12, 2).Default(0).After("retencion_porcentaje")
		table.String("retencion_comprobante").Length(20).Nullable().After("retencion_monto")
		table.Date("retencion_fecha").Nullable().After("retencion_comprobante")
	})
}

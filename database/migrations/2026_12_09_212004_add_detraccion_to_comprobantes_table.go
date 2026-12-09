package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una factura sujeta a detracción (catering, eventos): el código del bien o servicio, su porcentaje y
// el monto que el cliente deposita en nuestra cuenta del Banco de la Nación.
func addDetraccionToComprobantesTable(ctx context.Context) error {
	return schema.Alter(ctx, "comprobantes", func(table *schema.Blueprint) {
		table.String("detraccion_codigo").Length(3).Nullable().After("total")
		table.Decimal("detraccion_porcentaje", 5, 2).Nullable().After("detraccion_codigo")
		table.Decimal("detraccion_monto", 12, 2).Default(0).After("detraccion_porcentaje")
		table.String("detraccion_cuenta").Length(20).Nullable().After("detraccion_monto")
	})
}

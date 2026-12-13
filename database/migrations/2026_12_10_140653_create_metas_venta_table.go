package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La venta que una sucursal se propone en un mes, con su ticket promedio objetivo y, si no vende
// parejo toda la semana, cuánto pesa cada día de la semana al repartirla por día.
func createMetasVentaTable(ctx context.Context) error {
	return schema.Create(ctx, "metas_venta", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("mes").Length(7)
		table.Decimal("monto", 12, 2)
		table.Decimal("ticket_objetivo", 10, 2).Nullable()
		table.JSON("pesos").Nullable()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()

		table.Unique("sucursal_id", "mes")
	})
}

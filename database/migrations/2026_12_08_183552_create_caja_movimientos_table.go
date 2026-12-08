package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Entradas y salidas de efectivo que no son ventas: sencillo que se trae, un pago a un proveedor…
func createCajaMovimientosTable(ctx context.Context) error {
	return schema.Create(ctx, "caja_movimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("caja_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("tipo").Length(10)
		table.Decimal("monto", 10, 2)
		table.String("concepto").Length(120)
		table.Timestamps()
	})
}

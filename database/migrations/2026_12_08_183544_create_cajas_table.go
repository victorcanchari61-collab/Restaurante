package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una caja es el turno de cobro de una sucursal: se abre con un fondo y se cierra contando el efectivo.
func createCajasTable(ctx context.Context) error {
	return schema.Create(ctx, "cajas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.ForeignID("cerrada_por").Nullable().References("users").NullOnDelete()
		table.String("estado").Length(20).Default("abierta")
		table.Decimal("monto_inicial", 10, 2).Default(0)
		table.Decimal("monto_esperado", 10, 2).Nullable()
		table.Decimal("monto_contado", 10, 2).Nullable()
		table.String("nota").Nullable()
		table.Timestamp("cerrada_en").Nullable()
		table.Timestamps()

		table.Index("sucursal_id", "estado")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Cada pago de una cuenta: una cuenta puede pagarse con varios métodos (mixto o dividida).
func createPagosTable(ctx context.Context) error {
	return schema.Create(ctx, "pagos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pedido_id").Constrained().RestrictOnDelete()
		table.ForeignID("caja_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("metodo").Length(20)
		table.Decimal("monto", 10, 2)
		table.Decimal("recibido", 10, 2).Nullable()
		table.Decimal("vuelto", 10, 2).Default(0)
		table.Timestamps()

		table.Index("caja_id", "metodo")
	})
}

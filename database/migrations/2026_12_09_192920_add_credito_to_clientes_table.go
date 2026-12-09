package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A un cliente se le vende al crédito solo si tiene límite: lo que puede deber a la vez, y en
// cuántos días debe pagar cada venta.
func addCreditoToClientesTable(ctx context.Context) error {
	return schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Decimal("limite_credito", 12, 2).Nullable().After("puntos")
		table.Integer("dias_credito").Default(0).After("limite_credito")
	})
}

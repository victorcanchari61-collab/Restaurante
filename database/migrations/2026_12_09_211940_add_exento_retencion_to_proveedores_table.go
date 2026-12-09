package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// A los buenos contribuyentes y a los agentes de retención o percepción no se les retiene.
func addExentoRetencionToProveedoresTable(ctx context.Context) error {
	return schema.Alter(ctx, "proveedores", func(table *schema.Blueprint) {
		table.Boolean("exento_retencion").Default(false).After("dias_credito")
	})
}

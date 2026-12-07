package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSucursalesTable(ctx context.Context) error {
	return schema.Create(ctx, "sucursales", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre")
		table.String("direccion")
		table.String("telefono").Nullable()
		table.String("horarios").Nullable()
		table.Decimal("impuesto", 5, 2).Default(18)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
}

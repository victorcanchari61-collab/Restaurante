package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSucursalToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.String("username").Nullable().Unique()
		table.ForeignID("sucursal_id").Nullable().References("sucursales").NullOnDelete()
		table.Boolean("activo").Default(true)
	})
}

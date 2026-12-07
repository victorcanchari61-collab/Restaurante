package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPermissionRoleTable(ctx context.Context) error {
	return schema.Create(ctx, "permission_role", func(table *schema.Blueprint) {
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.Primary("permission_id", "role_id")
	})
}

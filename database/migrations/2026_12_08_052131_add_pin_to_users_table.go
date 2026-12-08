package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPinToUsersTable(ctx context.Context) error {
	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Char("pin_hash").Length(64).Nullable().Unique()
	})
}

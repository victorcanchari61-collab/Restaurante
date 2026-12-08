package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addUnidaAToMesasTable(ctx context.Context) error {
	return schema.Alter(ctx, "mesas", func(table *schema.Blueprint) {
		// La mesa principal de un grupo de mesas juntas; NULL si la mesa está sola.
		table.ForeignID("unida_a").Nullable().References("mesas").NullOnDelete()
	})
}

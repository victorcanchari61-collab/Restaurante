package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addPreparacionToPedidoItemsTable(ctx context.Context) error {
	return schema.Alter(ctx, "pedido_items", func(table *schema.Blueprint) {
		// Cuándo la cocina lo empezó, cuándo lo tuvo listo y cuándo el mozo lo llevó a la mesa.
		table.Timestamp("preparando_en").Nullable()
		table.Timestamp("listo_en").Nullable()
		table.Timestamp("entregado_en").Nullable()
	})
}

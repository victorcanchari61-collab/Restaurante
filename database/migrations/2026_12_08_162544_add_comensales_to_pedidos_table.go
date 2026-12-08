package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addComensalesToPedidosTable(ctx context.Context) error {
	err := schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		// Cuántas de las personas de la mesa son niños (van en sillas extra si hace falta).
		table.Integer("ninos").Default(0)
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "pedido_items", func(table *schema.Blueprint) {
		// Para quién es el plato: 1..personas; NULL es para la mesa o para compartir.
		table.Integer("comensal").Nullable()
	})
}

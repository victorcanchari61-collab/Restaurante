package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que se eligió de cada plato (modificadores y, en un combo, sus platos), copiado con nombre y
// precio: si la carta cambia, el pedido no.
func addOpcionesToPedidoItemsTables(ctx context.Context) error {
	for _, tabla := range []string{"pedido_items", "pedido_qr_items"} {
		if err := schema.Alter(ctx, tabla, func(table *schema.Blueprint) {
			table.JSON("opciones").Nullable().After("precio")
		}); err != nil {
			return err
		}
	}

	return nil
}

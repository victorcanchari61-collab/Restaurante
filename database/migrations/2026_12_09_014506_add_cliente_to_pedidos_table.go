package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addClienteToPedidosTable(ctx context.Context) error {
	return schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		// Para llevar y delivery no tienen mesa: se reconocen por el cliente; el delivery, además, por su dirección.
		table.String("cliente_nombre").Length(150).Nullable()
		table.String("telefono").Length(30).Nullable()
		table.String("direccion").Length(255).Nullable()
		table.Index("sucursal_id", "estado", "created_at")
	})
}

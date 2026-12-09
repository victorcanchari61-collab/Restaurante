package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los clientes que vuelven: con su documento para facturarles y su teléfono y dirección para el
// delivery. Se registran solos al emitirles un comprobante o al pedir delivery.
func createClientesTable(ctx context.Context) error {
	err := schema.Create(ctx, "clientes", func(table *schema.Blueprint) {
		table.ID()
		table.String("tipo_doc").Length(5)
		table.String("num_doc").Length(15).Nullable().Unique()
		table.String("nombre").Length(150)
		table.String("telefono").Length(30).Nullable().Index()
		table.String("email").Length(120).Nullable()
		table.String("direccion").Length(255).Nullable()
		table.String("referencia").Length(255).Nullable()
		table.String("nota").Length(255).Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		table.ForeignID("cliente_id").Nullable().After("user_id").References("clientes").NullOnDelete()
	})
}

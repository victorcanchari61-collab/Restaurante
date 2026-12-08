package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProductosTable(ctx context.Context) error {
	return schema.Create(ctx, "productos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("categoria_id").References("categorias").RestrictOnDelete()
		// Sin estación: el producto no se prepara (por ejemplo, una gaseosa) y no va a cocina.
		table.ForeignID("estacion_id").Nullable().References("estaciones").NullOnDelete()
		table.String("nombre").Length(150).Unique()
		table.Text("descripcion").Nullable()
		table.Decimal("precio", 10, 2)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
}

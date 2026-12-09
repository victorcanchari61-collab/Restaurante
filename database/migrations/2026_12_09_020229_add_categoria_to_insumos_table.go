package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// No todo lo que se compra se cocina: también hay bebidas, licores, artículos de limpieza y descartables.
func addCategoriaToInsumosTable(ctx context.Context) error {
	return schema.Alter(ctx, "insumos", func(table *schema.Blueprint) {
		table.String("categoria").Length(15).Default("cocina").After("nombre")
	})
}

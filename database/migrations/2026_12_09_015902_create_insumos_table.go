package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que se compra y se gasta al cocinar: arroz, lomo, aceite, gaseosas…
func createInsumosTable(ctx context.Context) error {
	return schema.Create(ctx, "insumos", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(150).Unique()
		table.String("unidad").Length(10)
		// Costo de una unidad; con 4 decimales porque un gramo cuesta céntimos.
		table.Decimal("costo", 12, 4).Default(0)
		// Por debajo de esto, el insumo sale como bajo en todas las sucursales.
		table.Decimal("stock_minimo", 12, 3).Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
}

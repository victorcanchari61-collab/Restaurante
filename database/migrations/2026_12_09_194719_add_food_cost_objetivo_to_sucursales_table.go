package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El food cost que la sucursal se pone como meta: qué porcentaje del precio sin IGV puede costar
// la receta de un plato.
func addFoodCostObjetivoToSucursalesTable(ctx context.Context) error {
	return schema.Alter(ctx, "sucursales", func(table *schema.Blueprint) {
		table.Decimal("food_cost_objetivo", 5, 2).Default(35).After("impuesto")
	})
}

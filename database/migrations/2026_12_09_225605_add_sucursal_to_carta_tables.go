package migrations

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Cada sucursal tiene su propia carta (una puede ser marisquería y otra pollería): las categorías,
// las estaciones y los productos pasan a ser de una sucursal, y su nombre solo se repite entre
// sucursales. Lo que ya existía queda en la primera sucursal. Una sucursal con carta no se borra
// por accidente: primero se vacía su carta.
func addSucursalToCartaTables(ctx context.Context) error {
	primera, err := db.Table("sucursales").OrderBy("id").Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}

	for _, tabla := range []string{"estaciones", "categorias", "productos"} {
		if err := schema.Alter(ctx, tabla, func(table *schema.Blueprint) {
			table.ForeignID("sucursal_id").Nullable().After("id")
		}); err != nil {
			return err
		}

		hay, err := db.Table(tabla).Exists(ctx)
		if err != nil {
			return err
		}
		if hay {
			if len(primera) == 0 {
				return errors.New("hay carta sin ninguna sucursal: crea una sucursal antes de migrar")
			}
			if _, err := db.Table(tabla).Update(ctx, db.Values{"sucursal_id": primera[0]}); err != nil {
				return err
			}
		}

		if err := schema.Alter(ctx, tabla, func(table *schema.Blueprint) {
			table.ForeignID("sucursal_id").Change()
			table.Foreign("sucursal_id").References("sucursales").RestrictOnDelete()
			table.Unique("sucursal_id", "nombre")
			table.DropUnique(tabla + "_nombre_unique")
		}); err != nil {
			return err
		}
	}

	return nil
}

package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Insumos, proveedores y cupones siguen siendo un solo catálogo de la empresa (un registro por insumo,
// por RUC, por código), pero cada sucursal usa solo lo que tiene asignado. Para que nada desaparezca,
// lo que ya existía queda asignado a todas las sucursales.
func createCatalogoSucursalTables(ctx context.Context) error {
	catalogos := []struct{ tabla, pivote, columna string }{
		{"insumos", "insumo_sucursal", "insumo_id"},
		{"proveedores", "proveedor_sucursal", "proveedor_id"},
		{"cupones", "cupon_sucursal", "cupon_id"},
	}

	for _, c := range catalogos {
		if err := schema.Create(ctx, c.pivote, func(table *schema.Blueprint) {
			table.ForeignID(c.columna).References(c.tabla).CascadeOnDelete()
			table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
			table.Unique(c.columna, "sucursal_id")
		}); err != nil {
			return err
		}

		todas := db.Table(c.tabla).CrossJoin("sucursales").Select(c.tabla+".id", "sucursales.id")
		if _, err := db.Table(c.pivote).InsertUsing(ctx, []string{c.columna, "sucursal_id"}, todas); err != nil {
			return err
		}
	}

	return nil
}

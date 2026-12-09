package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventarioTables(ctx context.Context) error {
	// Cuánto hay de cada insumo en cada sucursal.
	err := schema.Create(ctx, "insumo_stocks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.Decimal("cantidad", 12, 3).Default(0)
		table.Timestamps()
		table.Unique("insumo_id", "sucursal_id")
	})
	if err != nil {
		return err
	}

	// Cuánto de cada insumo lleva una porción de un producto.
	err = schema.Create(ctx, "recetas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("producto_id").Constrained().CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().RestrictOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Timestamps()
		table.Unique("producto_id", "insumo_id")
	})
	if err != nil {
		return err
	}

	// El kardex: cada entrada, salida, ajuste o venta, con el saldo que dejó.
	return schema.Create(ctx, "inventario_movimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("pedido_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo").Length(12)
		// Con signo: positivo entra, negativo sale.
		table.Decimal("cantidad", 12, 3)
		table.Decimal("saldo", 12, 3)
		table.String("motivo").Length(150).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "insumo_id", "created_at")
	})
}

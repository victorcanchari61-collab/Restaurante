package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La toma de inventario física de una sucursal: una línea por insumo con lo que decía el sistema al
// empezar, lo que se contó y, al cerrar, el ajuste que se aplicó.
func createTomasInventarioTables(ctx context.Context) error {
	if err := schema.Create(ctx, "tomas_inventario", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		// Null es todas las categorías de insumo.
		table.String("categoria").Length(20).Nullable()
		table.Date("fecha")
		table.String("responsable").Length(100)
		table.String("nota").Length(255).Nullable()
		table.String("estado").Length(10)
		table.Integer("total_lineas").Default(0)
		table.Integer("contadas").Default(0)
		table.Decimal("faltante", 12, 2).Default(0)
		table.Decimal("sobrante", 12, 2).Default(0)
		table.Timestamp("cerrada_en").Nullable()
		table.Timestamp("anulada_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "estado")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "toma_inventario_lineas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("toma_inventario_id").References("tomas_inventario").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.Decimal("stock_sistema", 12, 3)
		table.Decimal("costo", 12, 4)
		table.Decimal("cantidad_contada", 12, 3).Nullable()
		table.Decimal("stock_cierre", 12, 3).Nullable()
		table.Decimal("ajuste", 12, 3).Nullable()
		table.ForeignID("inventario_movimiento_id").Nullable().References("inventario_movimientos").NullOnDelete()
		table.Timestamps()
		table.Unique("toma_inventario_id", "insumo_id")
	})
}

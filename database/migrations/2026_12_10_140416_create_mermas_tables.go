package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La merma de una sucursal con su motivo: un insumo o un plato de la carta (que pierde su receta).
// Cada insumo que sale queda como un ítem con su costo, al costo de los lotes de donde salió.
func createMermasTables(ctx context.Context) error {
	if err := schema.Create(ctx, "mermas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("insumo_id").Nullable().References("insumos").NullOnDelete()
		table.ForeignID("producto_id").Nullable().References("productos").NullOnDelete()
		table.ForeignID("lote_id").Nullable().References("insumo_lotes").NullOnDelete()
		table.String("descripcion").Length(150)
		table.String("unidad").Length(10)
		table.Decimal("cantidad", 12, 3)
		table.String("motivo").Length(25)
		table.String("nota").Length(255).Nullable()
		table.Decimal("costo", 12, 2).Default(0)
		table.Timestamps()
		table.Index("sucursal_id", "created_at")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "merma_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("merma_id").References("mermas").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.ForeignID("movimiento_id").Nullable().References("inventario_movimientos").NullOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Decimal("costo", 12, 2).Default(0)
		table.Timestamps()
	})
}

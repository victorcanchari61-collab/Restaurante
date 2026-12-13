package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los preparados (salsas, masas, porciones) son insumos que se producen con otros según una receta
// que rinde cierta cantidad; cada producción gasta los ingredientes del stock de una sucursal y suma
// el preparado al costo de lo gastado.
func createProduccionTables(ctx context.Context) error {
	if err := schema.Create(ctx, "preparados", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.Decimal("rendimiento", 12, 3)
		table.String("nota").Length(255).Nullable()
		table.Timestamps()
		table.Unique("insumo_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "preparado_ingredientes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("preparado_id").Constrained().CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Timestamps()
		table.Unique("preparado_id", "insumo_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "producciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Decimal("rendimiento", 12, 3)
		table.Decimal("cantidad", 12, 3)
		table.Decimal("merma", 12, 3).Default(0)
		table.Decimal("producido", 12, 3)
		table.Decimal("costo_total", 14, 4).Default(0)
		table.Decimal("costo_unitario", 12, 4).Default(0)
		table.Date("vence_en").Nullable()
		table.String("codigo").Length(40).Nullable()
		table.String("nota").Length(255).Nullable()
		table.ForeignID("lote_id").Nullable().References("insumo_lotes").NullOnDelete()
		table.Timestamps()
		table.Index("sucursal_id", "id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "produccion_insumos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("produccion_id").References("producciones").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Decimal("costo", 12, 4).Default(0)
		table.Decimal("subtotal", 14, 4).Default(0)
		table.Timestamps()
	})
}

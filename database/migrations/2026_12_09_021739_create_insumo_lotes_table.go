package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Cada entrada de mercadería es un lote con su fecha de vencimiento; al gastar se saca
// primero del que vence antes.
func createInsumoLotesTable(ctx context.Context) error {
	err := schema.Alter(ctx, "insumos", func(table *schema.Blueprint) {
		// Perecible: su entrada exige fecha de vencimiento.
		table.Boolean("perecible").Default(false).After("unidad")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "insumo_lotes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("codigo").Length(40).Nullable()
		table.Date("vence_en").Nullable()
		table.Decimal("cantidad_inicial", 12, 3)
		// Lo que queda del lote.
		table.Decimal("cantidad", 12, 3)
		table.Decimal("costo", 12, 4).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "insumo_id", "vence_en")
	})
	if err != nil {
		return err
	}

	return schema.Alter(ctx, "inventario_movimientos", func(table *schema.Blueprint) {
		table.ForeignID("lote_id").Nullable().After("pedido_id").References("insumo_lotes").NullOnDelete()
	})
}

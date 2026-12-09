package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que se traslada: un insumo del catálogo o una descripción libre, con su unidad de SUNAT (catálogo 03).
func createGuiaItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "guia_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("guia_id").Constrained().CascadeOnDelete()
		table.ForeignID("insumo_id").Nullable().Constrained().NullOnDelete()
		table.String("codigo").Length(30).Nullable()
		table.String("descripcion").Length(250)
		table.Decimal("cantidad", 12, 3)
		table.String("unidad").Length(3)
		table.Timestamps()
	})
}

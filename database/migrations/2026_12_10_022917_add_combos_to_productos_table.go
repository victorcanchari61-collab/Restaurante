package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Un producto puede ser un combo (o menú del día): se vende a su precio y lleva otros productos
// de la carta, fijos o a elegir uno de un grupo (Entrada: A o B). Puede venderse solo ciertos
// días y horas.
func addCombosToProductosTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "productos", func(table *schema.Blueprint) {
		table.String("tipo").Length(10).Default("simple").After("estacion_id")
		table.String("dias").Length(20).Nullable()
		table.String("hora_desde").Length(5).Nullable()
		table.String("hora_hasta").Length(5).Nullable()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "combo_componentes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("combo_id").References("productos").CascadeOnDelete()
		table.String("grupo").Length(60)
		table.Integer("orden").Default(0)
		table.ForeignID("producto_id").References("productos").RestrictOnDelete()
		table.Decimal("extra", 12, 2).Default(0)
		table.Timestamps()
		table.Unique("combo_id", "grupo", "producto_id")
	})
}

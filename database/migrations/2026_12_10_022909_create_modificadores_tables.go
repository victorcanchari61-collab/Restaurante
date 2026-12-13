package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los modificadores de la carta de una sucursal: grupos de opciones (término de la carne,
// adicionales, sin cebolla…) que se eligen al pedir un plato. Un grupo se usa en muchos productos.
func createModificadoresTables(ctx context.Context) error {
	if err := schema.Create(ctx, "modificador_grupos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("nombre").Length(100)
		table.Integer("minimo").Default(0)
		table.Integer("maximo").Default(1)
		table.Boolean("obligatorio").Default(false)
		table.Timestamps()
		table.Unique("sucursal_id", "nombre")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "modificador_opciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("modificador_grupo_id").References("modificador_grupos").CascadeOnDelete()
		table.String("nombre").Length(100)
		table.Decimal("precio", 12, 2).Default(0)
		table.ForeignID("insumo_id").Nullable().References("insumos").NullOnDelete()
		table.Decimal("cantidad", 12, 3).Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "modificador_grupo_producto", func(table *schema.Blueprint) {
		table.ForeignID("modificador_grupo_id").References("modificador_grupos").CascadeOnDelete()
		table.ForeignID("producto_id").References("productos").CascadeOnDelete()
		table.Unique("modificador_grupo_id", "producto_id").Name("modificador_producto_unique")
	})
}

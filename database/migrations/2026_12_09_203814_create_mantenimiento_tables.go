package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los planes de mantenimiento de cada bien (qué se le hace y cada cuánto) y los mantenimientos
// hechos, preventivos (de un plan) o correctivos, con su costo y el gasto que generaron.
func createMantenimientoTables(ctx context.Context) error {
	if err := schema.Create(ctx, "mantenimiento_planes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("activo_id").References("activos").CascadeOnDelete()
		table.String("tarea").Length(150)
		table.Integer("cada")
		table.String("unidad").Length(10)
		table.Date("desde")
		table.Date("ultimo_en").Nullable()
		table.Date("proxima_en")
		table.ForeignID("responsable_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("proveedor_id").Nullable().References("proveedores").NullOnDelete()
		table.Decimal("costo_estimado", 12, 2).Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
		table.Index("activo", "proxima_en")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "mantenimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("activo_id").References("activos").CascadeOnDelete()
		table.ForeignID("plan_id").Nullable().References("mantenimiento_planes").NullOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("tipo").Length(12)
		table.Date("fecha")
		table.String("descripcion").Length(255)
		table.Decimal("costo", 12, 2).Default(0)
		table.ForeignID("proveedor_id").Nullable().References("proveedores").NullOnDelete()
		table.String("tipo_doc").Length(12).Default("ninguno")
		table.String("numero").Length(30).Nullable()
		table.ForeignID("gasto_id").Nullable().References("gastos").NullOnDelete()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
		table.Index("activo_id", "fecha")
	})
}

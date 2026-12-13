package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los turnos de cada sucursal (Mañana 07:00–15:00), cuánta gente de cada cargo necesita cada uno y
// el horario de cada empleado día por día: un turno o descanso.
func createTurnosTables(ctx context.Context) error {
	if err := schema.Create(ctx, "turnos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("nombre").Length(50)
		table.String("inicio").Length(5)
		table.String("fin").Length(5)
		table.Integer("tolerancia").Default(10)
		table.Boolean("activo").Default(true)
		table.Timestamps()
		table.Unique("sucursal_id", "nombre")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "turno_coberturas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("turno_id").References("turnos").CascadeOnDelete()
		table.String("cargo").Length(20)
		// 0 es todos los días; 1 a 7, de lunes a domingo.
		table.TinyInteger("dia").Default(0)
		table.Integer("minimo")
		table.Timestamps()
		table.Unique("turno_id", "cargo", "dia")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "turno_asignaciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("empleado_id").References("empleados").CascadeOnDelete()
		table.Date("fecha")
		// Sin turno es descanso.
		table.ForeignID("turno_id").Nullable().References("turnos").RestrictOnDelete()
		table.Timestamps()
		table.Unique("empleado_id", "fecha")
		table.Index("sucursal_id", "fecha")
	})
}

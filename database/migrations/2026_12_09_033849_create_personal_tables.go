package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El personal de cada sucursal: quiénes son, cuándo marcaron y qué se les pagó. Los pagos salen
// como gastos de sueldos, para que el resultado del periodo los cuente.
func createPersonalTables(ctx context.Context) error {
	if err := schema.Create(ctx, "empleados", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Unique().Constrained().NullOnDelete()
		table.String("tipo_doc").Length(5)
		table.String("num_doc").Length(15).Nullable().Unique()
		table.String("nombre").Length(150)
		table.String("cargo").Length(20)
		table.String("telefono").Length(30).Nullable()
		table.Date("ingreso")
		table.Decimal("sueldo", 10, 2)
		table.String("periodo_pago").Length(10)
		table.String("nota").Length(255).Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "asistencias", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("empleado_id").Constrained().CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.Date("fecha")
		table.String("entrada").Length(5)
		table.String("salida").Length(5).Nullable()
		table.Timestamps()
		table.Unique("empleado_id", "fecha")
		table.Index("sucursal_id", "fecha")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "empleado_pagos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("empleado_id").Constrained().RestrictOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo").Length(10)
		table.Date("fecha")
		table.Date("desde").Nullable()
		table.Date("hasta").Nullable()
		table.Decimal("monto", 10, 2)
		table.Decimal("bonos", 10, 2).Default(0)
		table.Decimal("descuentos", 10, 2).Default(0)
		table.Decimal("adelantos", 10, 2).Default(0)
		table.Decimal("total", 10, 2)
		table.String("metodo").Length(15)
		table.ForeignID("gasto_id").Nullable().References("gastos").NullOnDelete()
		// El sueldo que descontó este adelanto; nulo mientras el adelanto está pendiente.
		table.ForeignID("descontado_en").Nullable().References("empleado_pagos").NullOnDelete()
		table.String("estado").Length(10)
		table.String("nota").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
	})
}

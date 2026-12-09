package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que una sucursal pide comprar: lo revisa su administrador, lo aprueba gerencia si
// hace falta y lo atiende quien compra.
func createRequerimientosTable(ctx context.Context) error {
	err := schema.Create(ctx, "requerimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("estado").Length(15)
		table.String("prioridad").Length(10).Default("normal")
		table.String("nota").Length(255).Nullable()
		// Estimado con los costos de los insumos, o el que puso quien pidió.
		table.Decimal("total", 12, 2).Default(0)
		table.ForeignID("revisado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("revisado_en").Nullable()
		table.ForeignID("aprobado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("aprobado_en").Nullable()
		table.ForeignID("rechazado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("rechazado_en").Nullable()
		table.String("motivo_rechazo").Length(255).Nullable()
		table.ForeignID("atendido_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("atendido_en").Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "estado")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "requerimiento_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("requerimiento_id").Constrained().CascadeOnDelete()
		// Sin insumo: un bien o algo fuera del catálogo (una licuadora, un foco).
		table.ForeignID("insumo_id").Nullable().Constrained().NullOnDelete()
		table.String("descripcion").Length(150)
		table.String("unidad").Length(10)
		table.Decimal("cantidad", 12, 3)
		table.Decimal("cantidad_aprobada", 12, 3).Nullable()
		table.Decimal("cantidad_recibida", 12, 3).Nullable()
		table.Decimal("costo", 12, 4).Default(0)
		table.Timestamps()
	})
}

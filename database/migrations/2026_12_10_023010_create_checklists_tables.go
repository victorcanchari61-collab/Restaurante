package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los checklists de la empresa (apertura, cierre, limpieza, inocuidad) con sus ítems, asignados a
// las sucursales que los usan, y cada vez que una sucursal llenó uno. Lo llenado guarda copia de cada
// ítem para que cambiar la plantilla no cambie la historia.
func createChecklistsTables(ctx context.Context) error {
	if err := schema.Create(ctx, "checklists", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(100).Unique()
		table.String("tipo").Length(15)
		table.String("frecuencia").Length(10)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "checklist_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("checklist_id").References("checklists").CascadeOnDelete()
		table.Integer("orden")
		table.String("texto").Length(200)
		table.String("tipo").Length(10)
		table.Decimal("minimo", 10, 2).Nullable()
		table.Decimal("maximo", 10, 2).Nullable()
		table.String("unidad").Length(10).Nullable()
		table.Boolean("requerido").Default(true)
		table.Timestamps()
		table.Index("checklist_id", "orden")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "checklist_sucursal", func(table *schema.Blueprint) {
		table.ForeignID("checklist_id").References("checklists").CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.Unique("checklist_id", "sucursal_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "checklist_registros", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("checklist_id").References("checklists").RestrictOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("nombre").Length(100)
		table.String("tipo").Length(15)
		table.Date("fecha")
		table.Integer("evaluados")
		table.Integer("cumplidos")
		table.Integer("fuera_de_rango")
		table.Decimal("puntaje", 5, 2)
		table.String("observacion").Length(500).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
		table.Index("checklist_id", "fecha")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "checklist_respuestas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("registro_id").References("checklist_registros").CascadeOnDelete()
		table.ForeignID("item_id").Nullable().References("checklist_items").NullOnDelete()
		table.Integer("orden")
		table.String("texto").Length(200)
		table.String("tipo").Length(10)
		table.Decimal("minimo", 10, 2).Nullable()
		table.Decimal("maximo", 10, 2).Nullable()
		table.String("unidad").Length(10).Nullable()
		table.Boolean("si").Nullable()
		table.Decimal("numero", 10, 2).Nullable()
		table.String("respuesta").Length(500).Nullable()
		// Nulo si el ítem no se evalúa (texto, número sin rango o sin responder).
		table.Boolean("cumple").Nullable()
		table.Timestamps()
		table.Index("registro_id", "orden")
	})
}

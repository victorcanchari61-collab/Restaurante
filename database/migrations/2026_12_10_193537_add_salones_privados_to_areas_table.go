package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Un área puede ser un salón privado que se reserva entero: con su aforo, un alquiler fijo y un
// consumo mínimo (los dos opcionales). padre_id agrupa áreas: "Piso 2" con sus cuatro salones.
func addSalonesPrivadosToAreasTable(ctx context.Context) error {
	return schema.Alter(ctx, "areas", func(table *schema.Blueprint) {
		table.ForeignID("padre_id").Nullable().After("sucursal_id").References("areas").NullOnDelete()
		table.Boolean("privado").Default(false).After("activo")
		table.Integer("capacidad").Nullable().After("privado")
		table.Decimal("alquiler", 10, 2).Nullable().After("capacidad")
		table.Decimal("consumo_minimo", 10, 2).Nullable().After("alquiler")
	})
}

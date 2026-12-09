package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La cuenta de detracciones del Banco de la Nación (donde los clientes depositan la detracción de
// nuestras facturas) y si la empresa es agente de retención, con la tasa y el monto desde el que retiene.
func addTributosToEmisoresTable(ctx context.Context) error {
	return schema.Alter(ctx, "emisores", func(table *schema.Blueprint) {
		table.String("cuenta_detracciones").Length(20).Nullable().After("tasa_igv")
		table.Boolean("agente_retencion").Default(false).After("cuenta_detracciones")
		table.Decimal("retencion_tasa", 5, 2).Default(3).After("agente_retencion")
		table.Decimal("retencion_minimo", 12, 2).Default(700).After("retencion_tasa")
	})
}

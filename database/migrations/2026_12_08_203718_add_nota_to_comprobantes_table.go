package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNotaToComprobantesTable(ctx context.Context) error {
	return schema.Alter(ctx, "comprobantes", func(table *schema.Blueprint) {
		// Una nota de crédito (07) o de débito (08) corrige una boleta o factura: cuál, con qué motivo
		// (catálogos 09 y 10 de SUNAT) y el sustento que va en el XML.
		table.ForeignID("afectado_id").Nullable().References("comprobantes").RestrictOnDelete()
		table.String("motivo_codigo").Length(2).Nullable()
		table.String("motivo_descripcion").Length(250).Nullable()
	})
}

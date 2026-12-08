package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createComprobantesTable(ctx context.Context) error {
	return schema.Create(ctx, "comprobantes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("pedido_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		// Catálogo 01 de SUNAT (01 factura, 03 boleta) o NV para la nota de venta, que no va a SUNAT.
		table.String("tipo").Length(2)
		table.String("serie").Length(4)
		table.Integer("numero")
		table.String("entorno").Length(12)
		table.Timestamp("emitido_en")
		table.String("moneda").Length(3).Default("PEN")
		// El cliente tal como salió en el documento.
		table.String("cliente_tipo_doc").Length(1)
		table.String("cliente_num_doc").Length(15)
		table.String("cliente_nombre")
		table.String("cliente_direccion").Nullable()
		table.Decimal("op_gravadas", 12, 2).Default(0)
		table.Decimal("op_exoneradas", 12, 2).Default(0)
		table.Decimal("op_inafectas", 12, 2).Default(0)
		table.Decimal("igv", 12, 2).Default(0)
		table.Decimal("total", 12, 2)
		table.String("estado").Length(12).Default("pendiente")
		table.String("hash").Length(100).Nullable()
		table.MediumText("xml").Nullable()
		table.MediumText("cdr").Nullable()
		table.String("sunat_codigo").Length(20).Nullable()
		table.Text("sunat_mensaje").Nullable()
		table.Text("sunat_notas").Nullable()
		table.Timestamp("enviado_en").Nullable()
		table.Timestamps()

		// Las pruebas (beta) y producción numeran por separado.
		table.Unique("entorno", "tipo", "serie", "numero")
		table.Index("sucursal_id", "emitido_en")
		table.Index("estado")
	})
}

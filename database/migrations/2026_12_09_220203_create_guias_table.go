package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La guía de remisión remitente (tipo 09) sustenta el traslado de bienes. Nace como borrador, sin
// número; al emitirse toma el siguiente número de su serie (T001…) y va a SUNAT por su API REST.
func createGuiasTable(ctx context.Context) error {
	return schema.Create(ctx, "guias", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("user_id").Constrained().RestrictOnDelete()
		table.String("serie").Length(4).Nullable()
		table.Integer("numero").Nullable()
		table.String("entorno").Length(12).Nullable()
		table.Timestamp("emitida_en").Nullable()
		table.Date("traslado_en")
		// Catálogo 20 (motivo) y 18 (modalidad: 01 público, 02 privado).
		table.String("motivo").Length(2)
		table.String("motivo_descripcion").Length(100).Nullable()
		table.String("modalidad").Length(2)
		table.String("transportista_ruc").Length(11).Nullable()
		table.String("transportista_nombre").Nullable()
		table.String("transportista_mtc").Length(20).Nullable()
		table.String("conductor_doc").Length(15).Nullable()
		table.String("conductor_nombres").Length(100).Nullable()
		table.String("conductor_apellidos").Length(100).Nullable()
		table.String("conductor_licencia").Length(10).Nullable()
		table.String("vehiculo_placa").Length(8).Nullable()
		table.Decimal("peso_bruto", 12, 3)
		table.String("peso_unidad").Length(3).Default("KGM")
		table.Integer("bultos").Nullable()
		table.String("partida_ubigeo").Length(6)
		table.String("partida_direccion")
		table.String("partida_codigo").Length(4).Nullable()
		table.String("llegada_ubigeo").Length(6)
		table.String("llegada_direccion")
		table.String("llegada_codigo").Length(4).Nullable()
		// En un traslado entre locales propios, el local que recibe (y puede confirmar la recepción).
		table.ForeignID("destino_sucursal_id").Nullable().References("sucursales").NullOnDelete()
		table.String("destinatario_tipo_doc").Length(1)
		table.String("destinatario_num_doc").Length(15)
		table.String("destinatario_nombre")
		table.ForeignID("proveedor_id").Nullable().References("proveedores").NullOnDelete()
		// Documento relacionado (catálogo 61): la factura o boleta que sustenta el traslado.
		table.ForeignID("compra_id").Nullable().References("compras").NullOnDelete()
		table.String("doc_tipo").Length(2).Nullable()
		table.String("doc_numero").Length(20).Nullable()
		table.String("doc_ruc").Length(11).Nullable()
		table.String("observaciones").Length(250).Nullable()
		table.Boolean("mover_stock").Default(false)
		table.String("estado").Length(12).Default("borrador")
		table.String("hash").Length(100).Nullable()
		table.MediumText("xml").Nullable()
		table.MediumText("cdr").Nullable()
		table.String("ticket").Length(60).Nullable()
		table.String("sunat_codigo").Length(20).Nullable()
		table.Text("sunat_mensaje").Nullable()
		table.Text("sunat_notas").Nullable()
		table.String("sunat_qr").Length(500).Nullable()
		table.Timestamp("enviada_en").Nullable()
		table.Timestamp("recibida_en").Nullable()
		table.ForeignID("recibida_por_id").Nullable().References("users").NullOnDelete()
		table.Timestamp("anulada_en").Nullable()
		table.String("motivo_anulacion").Length(150).Nullable()
		table.Timestamps()

		// Las pruebas (beta) y producción numeran por separado; los borradores aún no tienen número.
		table.Unique("entorno", "serie", "numero")
		table.Index("sucursal_id", "traslado_en")
		table.Index("destino_sucursal_id", "estado")
		table.Index("estado")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El traslado de insumos de una sucursal a otra: sale del stock del origen al enviarse y entra al del
// destino al recibirse, con lo que llegó de cada insumo y el costo con que salió.
func createTrasladosTables(ctx context.Context) error {
	if err := schema.Create(ctx, "traslados", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("origen_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("destino_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("requerimiento_id").Nullable().References("requerimientos").NullOnDelete()
		table.String("estado").Length(10)
		table.String("nota").Length(255).Nullable()
		table.Decimal("total", 12, 2).Default(0)
		table.Decimal("faltante", 12, 2).Default(0)
		table.ForeignID("enviado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("enviado_en").Nullable()
		table.ForeignID("recibido_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("recibido_en").Nullable()
		table.String("nota_recepcion").Length(255).Nullable()
		table.ForeignID("anulado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("anulado_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("origen_id", "estado")
		table.Index("destino_id", "estado")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "traslado_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("traslado_id").Constrained().CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.ForeignID("requerimiento_item_id").Nullable().References("requerimiento_items").NullOnDelete()
		// El lote del origen del que se pidió sacar; sin él, del que vence antes.
		table.ForeignID("lote_id").Nullable().References("insumo_lotes").NullOnDelete()
		table.Decimal("cantidad", 12, 3)
		// Lo que costaba, por unidad, lo que salió del origen, y el vencimiento más cercano de sus lotes.
		table.Decimal("costo", 12, 4).Default(0)
		table.Date("vence_en").Nullable()
		table.String("codigo").Length(40).Nullable()
		table.Decimal("cantidad_recibida", 12, 3).Nullable()
		table.Timestamps()
	})
}

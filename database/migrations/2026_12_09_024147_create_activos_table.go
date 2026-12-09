package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Los bienes del restaurante: mobiliario, equipos, menaje y electrónica. No se gastan al vender;
// se cuidan, se trasladan y algún día se dan de baja.
func createActivosTable(ctx context.Context) error {
	err := schema.Create(ctx, "activos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("area_id").Nullable().References("areas").NullOnDelete()
		table.String("codigo").Length(30).Unique()
		table.String("nombre").Length(150)
		table.String("categoria").Length(15)
		table.String("marca").Length(80).Nullable()
		table.String("modelo").Length(80).Nullable()
		table.String("serie").Length(80).Nullable()
		// Lo barato y repetido (vasos, cubiertos) se registra como un solo bien con su cantidad.
		table.Integer("cantidad").Default(1)
		table.String("estado").Length(15)
		table.Decimal("costo", 12, 2).Nullable()
		table.Date("comprado_en").Nullable()
		table.ForeignID("responsable_id").Nullable().References("users").NullOnDelete()
		table.ForeignID("requerimiento_item_id").Nullable().References("requerimiento_items").NullOnDelete()
		table.String("nota").Length(255).Nullable()
		table.Timestamp("baja_en").Nullable()
		table.String("motivo_baja").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "estado")
	})
	if err != nil {
		return err
	}

	// La hoja de vida del bien: cuándo entró, por dónde pasó, cómo cambió su estado y su baja.
	return schema.Create(ctx, "activo_movimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("activo_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo").Length(15)
		table.String("detalle").Length(255)
		table.Timestamps()
	})
}

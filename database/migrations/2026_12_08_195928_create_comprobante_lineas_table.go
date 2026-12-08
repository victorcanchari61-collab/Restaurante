package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createComprobanteLineasTable(ctx context.Context) error {
	return schema.Create(ctx, "comprobante_lineas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("comprobante_id").Constrained().CascadeOnDelete()
		table.String("codigo").Length(30).Nullable()
		table.String("descripcion").Length(500)
		table.String("unidad").Length(3).Default("NIU")
		table.Decimal("cantidad", 12, 2)
		table.String("afectacion").Length(2).Default("10")
		// Precio con impuesto y valor sin impuesto, por unidad.
		table.Decimal("precio_unitario", 18, 10)
		table.Decimal("valor_unitario", 18, 10)
		table.Decimal("valor_venta", 12, 2)
		table.Decimal("igv", 12, 2)
		table.Decimal("total", 12, 2)
		table.Timestamps()
	})
}

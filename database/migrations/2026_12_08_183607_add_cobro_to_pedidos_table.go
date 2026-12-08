package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCobroToPedidosTable(ctx context.Context) error {
	return schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		// La caja que lo cobró; el total de los platos no cambia: el cobro es total - descuento + propina.
		table.ForeignID("caja_id").Nullable().References("cajas").NullOnDelete()
		table.Decimal("descuento", 10, 2).Default(0)
		table.Decimal("propina", 10, 2).Default(0)
		table.Timestamp("cobrado_en").Nullable()
	})
}

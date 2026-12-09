package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las zonas de reparto de cada sucursal con su tarifa, y en el pedido delivery: la zona, lo que se
// cobra de envío, quién lo lleva y en qué va.
func createDeliveryTables(ctx context.Context) error {
	if err := schema.Create(ctx, "zonas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("nombre").Length(100)
		table.Decimal("tarifa", 10, 2).Default(0)
		table.Integer("minutos").Default(30)
		table.Boolean("activo").Default(true)
		table.Timestamps()
		table.Unique("sucursal_id", "nombre")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		table.ForeignID("zona_id").Nullable().After("direccion").References("zonas").NullOnDelete()
		table.Decimal("envio", 10, 2).Default(0).After("zona_id")
		table.ForeignID("repartidor_id").Nullable().After("envio").References("empleados").NullOnDelete()
		table.String("reparto").Length(15).Nullable().After("repartidor_id")
		table.Timestamp("salio_en").Nullable().After("reparto")
		table.Timestamp("entregado_en").Nullable().After("salio_en")
	})
}

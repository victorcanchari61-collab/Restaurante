package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Precio por canal: el del producto es el del salón; para llevar, delivery y la carta QR puede
// tener otro. Las promociones (happy hour) ganan tipo (porcentaje, precio fijo o 2x1) y canales, y
// cada plato pedido guarda su canal y la promoción que le tocó, para mostrar precio normal y rebajado.
func addPreciosCanalYHappyHour(ctx context.Context) error {
	if err := schema.Alter(ctx, "productos", func(table *schema.Blueprint) {
		table.Decimal("precio_llevar", 12, 2).Nullable().After("precio")
		table.Decimal("precio_delivery", 12, 2).Nullable().After("precio_llevar")
		table.Decimal("precio_qr", 12, 2).Nullable().After("precio_delivery")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "promociones", func(table *schema.Blueprint) {
		table.String("tipo").Length(15).Default("porcentaje").After("nombre")
		table.Decimal("precio", 12, 2).Nullable().After("porcentaje")
		table.String("canales").Length(40).Nullable().After("alcance")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "pedido_items", func(table *schema.Blueprint) {
		table.String("canal").Length(10).Nullable().After("precio")
		table.String("promocion").Length(100).Nullable().After("canal")
		table.Decimal("promocion_descuento", 12, 2).Default(0).After("promocion")
	})
}

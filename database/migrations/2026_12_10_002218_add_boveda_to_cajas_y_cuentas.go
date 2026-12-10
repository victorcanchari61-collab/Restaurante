package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Al cerrar la caja el efectivo contado se reparte: un fondo queda para el siguiente turno y el resto
// va a la bóveda de la sucursal, una cuenta más (una por sucursal). El conteo por billetes y monedas
// queda guardado con el cierre.
func addBovedaToCajasYCuentas(ctx context.Context) error {
	if err := schema.Alter(ctx, "cuentas", func(table *schema.Blueprint) {
		table.ForeignID("sucursal_id").Nullable().After("tipo").References("sucursales").CascadeOnDelete()
		table.Unique("sucursal_id")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "cuenta_movimientos", func(table *schema.Blueprint) {
		table.ForeignID("caja_id").Nullable().After("caja_movimiento_id").References("cajas").NullOnDelete()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "cajas", func(table *schema.Blueprint) {
		table.Decimal("desde_boveda", 10, 2).Default(0).After("monto_inicial")
		table.String("nota_apertura").Nullable().After("desde_boveda")
		table.JSON("arqueo").Nullable().After("monto_contado")
		table.Decimal("fondo_siguiente", 10, 2).Nullable().After("arqueo")
	})
}

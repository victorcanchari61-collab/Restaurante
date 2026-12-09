package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Yape, Plin, el POS y la transferencia no guardan plata: cada uno, por sucursal, apunta a la
// cuenta bancaria donde cae lo que se cobra. Cada movimiento de banco lleva su número de operación,
// y el que entra por una venta recuerda de qué pago vino.
func createMediosCobroTable(ctx context.Context) error {
	if err := schema.Create(ctx, "medios_cobro", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.String("metodo").Length(15)
		table.String("nombre").Length(60)
		table.ForeignID("cuenta_id").References("cuentas").RestrictOnDelete()
		table.Boolean("activo").Default(true)
		table.Timestamps()
		table.Unique("sucursal_id", "metodo")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "pagos", func(table *schema.Blueprint) {
		table.String("operacion").Length(40).Nullable().After("vuelto")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "cuenta_movimientos", func(table *schema.Blueprint) {
		table.String("operacion").Length(40).Nullable().After("concepto")
		table.ForeignID("pago_id").Nullable().After("caja_movimiento_id").References("pagos").NullOnDelete()
		table.Index("cuenta_id", "operacion")
	}); err != nil {
		return err
	}

	_, err := db.Table("cuentas").WhereEq("tipo", "billetera").Update(ctx, db.Values{"tipo": "otro"})

	return err
}

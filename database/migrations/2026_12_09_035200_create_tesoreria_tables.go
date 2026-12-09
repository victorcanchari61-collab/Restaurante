package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las cuentas donde está la plata fuera de la caja (bancos, Yape, Plin) y cada entrada y salida.
// Los pagos de compras y los gastos pueden salir de una cuenta, para que su saldo cuadre.
func createTesoreriaTables(ctx context.Context) error {
	if err := schema.Create(ctx, "cuentas", func(table *schema.Blueprint) {
		table.ID()
		table.String("nombre").Length(100)
		table.String("tipo").Length(10)
		table.String("banco").Length(60).Nullable()
		table.String("numero").Length(30).Nullable()
		table.String("cci").Length(30).Nullable()
		table.String("titular").Length(150).Nullable()
		table.Decimal("saldo_inicial", 14, 2).Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cuenta_movimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cuenta_id").Constrained().RestrictOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo").Length(10)
		table.String("origen").Length(15)
		table.Decimal("monto", 14, 2)
		table.Date("fecha")
		table.String("concepto").Length(150)
		// En una transferencia, el movimiento de la otra cuenta.
		table.ForeignID("pareja_id").Nullable().References("cuenta_movimientos").NullOnDelete()
		table.ForeignID("caja_movimiento_id").Nullable().References("caja_movimientos").NullOnDelete()
		table.String("estado").Length(10)
		table.Timestamps()
		table.Index("cuenta_id", "fecha")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "gastos", func(table *schema.Blueprint) {
		table.ForeignID("cuenta_movimiento_id").Nullable().After("caja_movimiento_id").
			References("cuenta_movimientos").NullOnDelete()
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "compra_pagos", func(table *schema.Blueprint) {
		table.ForeignID("cuenta_movimiento_id").Nullable().After("caja_movimiento_id").
			References("cuenta_movimientos").NullOnDelete()
	})
}

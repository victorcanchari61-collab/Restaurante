package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Un gasto (o un pago al personal) puede pagarse en partes con distintos métodos: parte en
// efectivo de la caja, parte por transferencia desde el banco. Cada parte recuerda de dónde salió;
// los gastos que ya había pasan a tener una sola parte.
func createGastoPagosTable(ctx context.Context) error {
	if err := schema.Create(ctx, "gasto_pagos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("gasto_id").References("gastos").CascadeOnDelete()
		table.String("metodo").Length(15)
		table.Decimal("monto", 12, 2)
		table.ForeignID("caja_movimiento_id").Nullable().References("caja_movimientos").NullOnDelete()
		table.ForeignID("cuenta_movimiento_id").Nullable().References("cuenta_movimientos").NullOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `insert into gasto_pagos (gasto_id, metodo, monto, caja_movimiento_id, cuenta_movimiento_id, created_at, updated_at)
		select id, metodo, monto, caja_movimiento_id, cuenta_movimiento_id, created_at, updated_at from gastos`); err != nil {
		return err
	}

	return schema.Alter(ctx, "gastos", func(table *schema.Blueprint) {
		table.DropConstrainedForeignID("caja_movimiento_id")
		table.DropConstrainedForeignID("cuenta_movimiento_id")
	})
}

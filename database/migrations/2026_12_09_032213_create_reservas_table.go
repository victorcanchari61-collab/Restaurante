package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las reservas de mesa: quién, cuántos, qué día y a qué hora.
func createReservasTable(ctx context.Context) error {
	return schema.Create(ctx, "reservas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("mesa_id").Nullable().References("mesas").NullOnDelete()
		table.ForeignID("cliente_id").Nullable().References("clientes").NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("nombre").Length(150)
		table.String("telefono").Length(30).Nullable()
		table.Integer("personas")
		table.Date("fecha")
		table.String("hora").Length(5)
		table.String("estado").Length(12)
		table.String("nota").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
	})
}

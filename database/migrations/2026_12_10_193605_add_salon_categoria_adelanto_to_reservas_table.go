package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una reserva puede ser de un salón privado entero (area_id) en vez de una mesa, tiene hora de fin,
// una categoría y un adelanto: la plata que entró (a la caja o a la cuenta del medio de cobro) y qué
// pasó con ella (pendiente, aplicado al cobro de su pedido, devuelto o retenido).
func addSalonCategoriaAdelantoToReservasTable(ctx context.Context) error {
	return schema.Alter(ctx, "reservas", func(table *schema.Blueprint) {
		table.ForeignID("area_id").Nullable().After("mesa_id").References("areas").NullOnDelete()
		table.ForeignID("categoria_id").Nullable().After("area_id").References("reserva_categorias").NullOnDelete()
		table.String("hora_fin").Length(5).Nullable().After("hora")
		table.Decimal("adelanto", 10, 2).Default(0).After("nota")
		table.String("adelanto_metodo").Length(15).Nullable().After("adelanto")
		table.ForeignID("adelanto_medio_cobro_id").Nullable().After("adelanto_metodo").References("medios_cobro").NullOnDelete()
		table.String("adelanto_operacion").Length(40).Nullable().After("adelanto_medio_cobro_id")
		table.String("adelanto_estado").Length(10).Nullable().After("adelanto_operacion")
		table.ForeignID("adelanto_caja_movimiento_id").Nullable().After("adelanto_estado").References("caja_movimientos").NullOnDelete()
		table.ForeignID("adelanto_cuenta_movimiento_id").Nullable().After("adelanto_caja_movimiento_id").References("cuenta_movimientos").NullOnDelete()
		table.ForeignID("pedido_id").Nullable().After("adelanto_cuenta_movimiento_id").References("pedidos").NullOnDelete()
	})
}

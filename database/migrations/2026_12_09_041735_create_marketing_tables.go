package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Promociones que se aplican solas al cobrar, cupones que trae el cliente y los puntos que gana
// con cada compra y canjea como descuento. El pedido guarda de dónde salió cada parte del descuento.
func createMarketingTables(ctx context.Context) error {
	if err := schema.Create(ctx, "promociones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").Nullable().References("sucursales").CascadeOnDelete()
		table.String("nombre").Length(100)
		table.Decimal("porcentaje", 5, 2)
		table.String("alcance").Length(10)
		table.ForeignID("categoria_id").Nullable().References("categorias").CascadeOnDelete()
		table.ForeignID("producto_id").Nullable().References("productos").CascadeOnDelete()
		// Días de la semana (1 lunes … 7 domingo) separados por coma; vacío, todos.
		table.String("dias").Length(20).Nullable()
		table.String("hora_desde").Length(5).Nullable()
		table.String("hora_hasta").Length(5).Nullable()
		table.Date("desde").Nullable()
		table.Date("hasta").Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "cupones", func(table *schema.Blueprint) {
		table.ID()
		table.String("codigo").Length(30).Unique()
		table.String("descripcion").Length(150).Nullable()
		table.String("tipo").Length(10)
		table.Decimal("valor", 10, 2)
		table.Decimal("minimo", 10, 2).Default(0)
		table.Integer("usos_max").Nullable()
		table.Integer("usos").Default(0)
		table.Date("desde").Nullable()
		table.Date("hasta").Nullable()
		table.Boolean("activo").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "programa_puntos", func(table *schema.Blueprint) {
		table.ID()
		table.Boolean("activo").Default(false)
		table.Decimal("soles_por_punto", 10, 2).Default(10)
		table.Decimal("valor_punto", 10, 2).Default(0.1)
		table.Integer("minimo_canje").Default(50)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "clientes", func(table *schema.Blueprint) {
		table.Integer("puntos").Default(0).After("nota")
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "pedidos", func(table *schema.Blueprint) {
		table.Decimal("promocion_descuento", 10, 2).Default(0).After("descuento")
		table.ForeignID("cupon_id").Nullable().After("promocion_descuento").References("cupones").NullOnDelete()
		table.Decimal("cupon_descuento", 10, 2).Default(0).After("cupon_id")
		table.Integer("puntos_canjeados").Default(0).After("cupon_descuento")
		table.Integer("puntos_ganados").Default(0).After("puntos_canjeados")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "punto_movimientos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("cliente_id").References("clientes").CascadeOnDelete()
		table.ForeignID("pedido_id").Nullable().References("pedidos").NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo").Length(10)
		table.Integer("puntos")
		table.String("nota").Length(150).Nullable()
		table.Timestamps()
		table.Index("cliente_id", "created_at")
	})
}

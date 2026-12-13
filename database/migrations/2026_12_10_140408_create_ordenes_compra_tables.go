package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La orden de compra central: un pedido de la empresa a un proveedor, con cada insumo repartido entre
// las sucursales que lo reciben. Cada sucursal anota lo que le llegó como una compra suya.
func createOrdenesCompraTables(ctx context.Context) error {
	if err := schema.Create(ctx, "ordenes_compra", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("proveedor_id").References("proveedores")
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.String("estado").Length(12)
		table.Date("fecha")
		table.Date("entrega_en").Nullable()
		table.String("condicion").Length(10)
		table.String("nota").Length(255).Nullable()
		table.Decimal("total", 12, 2).Default(0)
		table.ForeignID("aprobado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("aprobado_en").Nullable()
		table.ForeignID("enviado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("enviado_en").Nullable()
		table.ForeignID("anulado_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("anulado_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("estado")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "orden_compra_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("orden_compra_id").References("ordenes_compra").CascadeOnDelete()
		table.ForeignID("insumo_id").Constrained().CascadeOnDelete()
		table.String("descripcion").Length(150)
		table.String("unidad").Length(10)
		table.Decimal("cantidad", 12, 3)
		table.Decimal("costo", 12, 4)
		table.Decimal("subtotal", 12, 2)
		table.Timestamps()
	}); err != nil {
		return err
	}

	// Cuánto de cada ítem va a cada sucursal y cuánto le llegó ya.
	if err := schema.Create(ctx, "orden_compra_destinos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("orden_compra_id").References("ordenes_compra").CascadeOnDelete()
		table.ForeignID("orden_compra_item_id").References("orden_compra_items").CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Decimal("recibida", 12, 3).Default(0)
		table.Timestamps()
		table.Unique("orden_compra_item_id", "sucursal_id").Name("oc_destinos_item_sucursal_unique")
	}); err != nil {
		return err
	}

	// Los requerimientos aprobados que la orden consolida.
	if err := schema.Create(ctx, "orden_compra_requerimiento", func(table *schema.Blueprint) {
		table.ForeignID("orden_compra_id").References("ordenes_compra").CascadeOnDelete()
		table.ForeignID("requerimiento_id").References("requerimientos").CascadeOnDelete()
		table.Unique("orden_compra_id", "requerimiento_id").Name("oc_requerimiento_unique")
	}); err != nil {
		return err
	}

	// Cada recepción es lo que llegó a una sucursal, registrado como una compra de esa sucursal.
	if err := schema.Create(ctx, "orden_compra_recepciones", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("orden_compra_id").References("ordenes_compra").CascadeOnDelete()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("compra_id").References("compras").CascadeOnDelete()
		table.ForeignID("user_id").Nullable().References("users").NullOnDelete()
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "orden_compra_recepcion_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("orden_compra_recepcion_id").References("orden_compra_recepciones").CascadeOnDelete()
		table.ForeignID("orden_compra_destino_id").References("orden_compra_destinos").CascadeOnDelete()
		table.Decimal("cantidad", 12, 3)
		table.Timestamps()
	})
}

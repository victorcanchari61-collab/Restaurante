package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Proveedores (comunes a todas las sucursales) y las compras que cada sucursal les hace, con lo
// que se les pagó: lo que falta pagar es la deuda con el proveedor.
func createComprasTables(ctx context.Context) error {
	err := schema.Create(ctx, "proveedores", func(table *schema.Blueprint) {
		table.ID()
		table.String("tipo_doc").Length(5)
		table.String("num_doc").Length(15).Nullable().Unique()
		table.String("razon_social").Length(150)
		table.String("nombre_comercial").Length(150).Nullable()
		table.String("rubro").Length(15)
		table.String("telefono").Length(20).Nullable()
		table.String("email").Length(120).Nullable()
		table.String("direccion").Length(200).Nullable()
		table.String("contacto").Length(100).Nullable()
		table.Integer("dias_credito").Default(0)
		table.Boolean("activo").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "compras", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").RestrictOnDelete()
		table.ForeignID("proveedor_id").Nullable().References("proveedores").RestrictOnDelete()
		table.ForeignID("requerimiento_id").Nullable().References("requerimientos").NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("tipo_doc").Length(12)
		table.String("numero").Length(30).Nullable()
		table.Date("fecha")
		table.String("condicion").Length(10)
		table.Date("vence_en").Nullable()
		table.Decimal("total", 12, 2)
		table.Decimal("pagado", 12, 2).Default(0)
		table.String("estado").Length(10)
		table.String("nota").Length(255).Nullable()
		table.Timestamp("anulada_en").Nullable()
		table.String("motivo_anulacion").Length(255).Nullable()
		table.Timestamps()
		table.Index("sucursal_id", "fecha")
		table.Index("proveedor_id", "estado")
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "compra_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("compra_id").Constrained().CascadeOnDelete()
		table.ForeignID("insumo_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("requerimiento_item_id").Nullable().References("requerimiento_items").NullOnDelete()
		table.String("descripcion").Length(150)
		table.String("unidad").Length(5)
		table.Decimal("cantidad", 12, 3)
		table.Decimal("costo", 12, 4)
		table.Decimal("subtotal", 12, 2)
		table.ForeignID("lote_id").Nullable().References("insumo_lotes").NullOnDelete()
		table.ForeignID("activo_id").Nullable().References("activos").NullOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "compra_pagos", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("compra_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("metodo").Length(15)
		table.Decimal("monto", 12, 2)
		// Si salió del efectivo de la caja, el egreso que se registró allí.
		table.ForeignID("caja_movimiento_id").Nullable().References("caja_movimientos").NullOnDelete()
		table.String("nota").Length(150).Nullable()
		table.Timestamps()
	})
}

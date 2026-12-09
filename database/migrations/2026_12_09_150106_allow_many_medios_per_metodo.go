package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Una sucursal puede tener varios Yape (o Plin, POS…), cada uno a su cuenta; al cobrar se elige
// a cuál entró. Lo que no se repite en la sucursal es el nombre. El pago recuerda su medio.
func allowManyMediosPerMetodo(ctx context.Context) error {
	if err := schema.Alter(ctx, "medios_cobro", func(table *schema.Blueprint) {
		table.Unique("sucursal_id", "nombre")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "medios_cobro", func(table *schema.Blueprint) {
		table.DropUnique("medios_cobro_sucursal_id_metodo_unique")
	}); err != nil {
		return err
	}

	return schema.Alter(ctx, "pagos", func(table *schema.Blueprint) {
		table.ForeignID("medio_cobro_id").Nullable().After("metodo").References("medios_cobro").NullOnDelete()
	})
}

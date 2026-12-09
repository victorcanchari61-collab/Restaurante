package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La bitácora guarda cada cambio que alguien hizo (o intentó sin permiso): quién, dónde, qué ruta
// y con qué datos. Sin llaves foráneas: la historia sobrevive a la sucursal o al usuario borrado.
func createBitacoraTable(ctx context.Context) error {
	return schema.Create(ctx, "bitacora", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Nullable()
		table.ForeignID("sucursal_id").Nullable()
		table.String("modulo").Length(60)
		table.String("accion").Length(30)
		table.String("ruta").Length(120).Nullable()
		table.String("metodo").Length(10)
		table.String("uri").Length(255)
		table.String("path").Length(255)
		table.JSON("parametros").Nullable()
		table.JSON("entrada").Nullable()
		table.String("canal").Length(5)
		table.String("ip").Length(45).Nullable()
		table.String("agente").Length(255).Nullable()
		table.SmallInteger("estado")
		table.Timestamp("created_at")
		table.Index("created_at")
		table.Index("modulo", "created_at")
		table.Index("user_id", "created_at")
		table.Index("sucursal_id", "created_at")
	})
}

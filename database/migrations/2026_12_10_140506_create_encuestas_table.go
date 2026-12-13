package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La calificación que el cliente deja de su visita desde el QR del ticket: una por pedido. El mozo y
// el cajero salen del pedido.
func createEncuestasTable(ctx context.Context) error {
	return schema.Create(ctx, "encuestas", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sucursal_id").References("sucursales").CascadeOnDelete()
		table.ForeignID("pedido_id").References("pedidos").CascadeOnDelete()
		table.TinyInteger("puntaje")
		table.TinyInteger("comida").Nullable()
		table.TinyInteger("atencion").Nullable()
		table.TinyInteger("rapidez").Nullable()
		table.TinyInteger("limpieza").Nullable()
		table.String("comentario").Length(1000).Nullable()
		table.String("nombre").Length(80).Nullable()
		table.String("contacto").Length(100).Nullable()
		table.Timestamps()

		table.Unique("pedido_id")
		table.Index("sucursal_id", "created_at")
	})
}

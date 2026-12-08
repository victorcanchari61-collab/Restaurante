package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Lo que alguien pidió al toparse con una acción bloqueada. Se guarda aunque se rechace:
// algo que se pide mucho y se niega siempre es señal de que el rol está mal repartido.
func createSolicitudesPermisoTable(ctx context.Context) error {
	return schema.Create(ctx, "solicitudes_permiso", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permiso").Length(60)
		table.String("motivo").Length(300).Nullable()
		table.String("estado").Length(12).Default("pendiente")
		table.ForeignID("resuelta_por").Nullable().References("users").NullOnDelete()
		table.Timestamp("resuelta_en").Nullable()
		table.String("respuesta").Length(300).Nullable()
		table.ForeignID("permiso_usuario_id").Nullable().References("permisos_usuario").NullOnDelete()
		table.Timestamps()

		table.Index("estado")
	})
}

package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addHorarioToPermissionRoleTable(ctx context.Context) error {
	return schema.Alter(ctx, "permission_role", func(table *schema.Blueprint) {
		// Desde y hasta qué hora del día (hora de Perú, "HH:MM") el rol da este permiso.
		// Nulos los dos = a cualquier hora; si desde > hasta, el horario cruza la medianoche.
		table.Char("hora_desde").Length(5).Nullable()
		table.Char("hora_hasta").Length(5).Nullable()
	})
}

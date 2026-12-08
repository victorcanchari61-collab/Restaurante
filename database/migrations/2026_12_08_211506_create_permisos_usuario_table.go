package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Un permiso suelto de una persona, que se suma a lo de su rol. No se borra al vencer,
// gastarse o retirarse: queda el rastro de quién tuvo qué y quién se lo dio.
func createPermisosUsuarioTable(ctx context.Context) error {
	return schema.Create(ctx, "permisos_usuario", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("permiso").Length(60)
		table.String("alcance").Length(12)
		table.Timestamp("expira_en").Nullable()
		table.Integer("usos").Default(0)
		table.ForeignID("otorgado_por").Nullable().References("users").NullOnDelete()
		table.String("motivo").Length(300).Nullable()
		table.Boolean("revocado").Default(false)
		table.Timestamps()

		table.Index("user_id", "permiso")
	})
}

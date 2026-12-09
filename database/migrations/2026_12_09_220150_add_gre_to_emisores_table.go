package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// Las guías de remisión van por la API REST de SUNAT, que pide las credenciales de una aplicación
// registrada en SUNAT Operaciones en Línea; el secreto se guarda cifrado como la clave SOL.
func addGreToEmisoresTable(ctx context.Context) error {
	return schema.Alter(ctx, "emisores", func(table *schema.Blueprint) {
		table.String("gre_client_id").Length(100).Nullable().After("clave_sol")
		table.Text("gre_client_secret").Nullable().After("gre_client_id")
	})
}

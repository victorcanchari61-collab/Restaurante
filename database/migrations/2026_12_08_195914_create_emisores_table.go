package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// El emisor es la empresa que emite boletas y facturas electrónicas: una sola fila.
func createEmisoresTable(ctx context.Context) error {
	return schema.Create(ctx, "emisores", func(table *schema.Blueprint) {
		table.ID()
		table.String("ruc").Length(11)
		table.String("razon_social")
		table.String("nombre_comercial").Nullable()
		table.String("direccion")
		table.String("ubigeo").Length(6)
		table.String("departamento").Length(60)
		table.String("provincia").Length(60)
		table.String("distrito").Length(60)
		table.Decimal("tasa_igv", 5, 2).Default(18)
		table.String("entorno").Length(12).Default("beta")
		table.String("usuario_sol").Length(50).Nullable()
		// Cifrados con la APP_KEY (ver el modelo).
		table.Text("clave_sol").Nullable()
		table.MediumText("certificado").Nullable()
		table.String("certificado_titular").Nullable()
		table.Timestamp("certificado_vence").Nullable()
		table.Timestamps()
	})
}

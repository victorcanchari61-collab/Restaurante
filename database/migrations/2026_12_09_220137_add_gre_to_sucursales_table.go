package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// La guía de remisión lleva el ubigeo de los puntos de partida y llegada y, si son locales de la
// empresa, su código de establecimiento anexo en SUNAT (0000 es el domicilio fiscal).
func addGreToSucursalesTable(ctx context.Context) error {
	return schema.Alter(ctx, "sucursales", func(table *schema.Blueprint) {
		table.String("ubigeo").Length(6).Nullable().After("direccion")
		table.String("codigo_establecimiento").Length(4).Nullable().After("ubigeo")
	})
}

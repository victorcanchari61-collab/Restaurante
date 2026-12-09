package migrations

import (
	"context"
	"crypto/rand"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// La carta QR: cada mesa lleva un token secreto (el de su código QR, se puede regenerar o
// apagar) y cada sucursal uno para ver la carta sin mesa; la sucursal decide si la carta recibe
// pedidos.
func addCartaQrToMesasAndSucursales(ctx context.Context) error {
	if err := schema.Alter(ctx, "mesas", func(table *schema.Blueprint) {
		table.String("qr_token").Length(40).Nullable().Unique().After("unida_a")
		table.Boolean("qr_activo").Default(true).After("qr_token")
	}); err != nil {
		return err
	}
	if err := schema.Alter(ctx, "sucursales", func(table *schema.Blueprint) {
		table.String("carta_token").Length(40).Nullable().Unique().After("food_cost_objetivo")
		table.Boolean("carta_pedidos").Default(true).After("carta_token")
	}); err != nil {
		return err
	}

	if err := darTokens(ctx, "mesas", "qr_token"); err != nil {
		return err
	}

	return darTokens(ctx, "sucursales", "carta_token")
}

func darTokens(ctx context.Context, tabla, columna string) error {
	ids, err := db.Table(tabla).WhereNull(columna).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := db.Table(tabla).WhereEq("id", id).Update(ctx, db.Values{columna: rand.Text()}); err != nil {
			return err
		}
	}

	return nil
}

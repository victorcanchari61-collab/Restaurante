// Package porcobraranulaciones anula lo que un cliente debe por una venta al crédito, cuando no se
// le cobrará (la venta se deshizo o la deuda se da por perdida).
package porcobraranulaciones

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/abonoanulaciones"
	"app/handlers/porcobrar"
	"app/models"
)

// Anular lo comparten la web y la API.
func Anular(r *web.Request) (models.CuentaPorCobrar, *web.Response) {
	if err := auth.Authorize(r, models.Can("porcobrar.anular")); err != nil {
		return models.CuentaPorCobrar{}, web.Fail(err)
	}

	cuenta, fail := porcobrar.DelUsuario(r)
	if fail != nil {
		return cuenta, fail
	}

	form, err := r.Validate[abonoanulaciones.AnulacionForm]()
	if err != nil {
		return cuenta, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if cuenta, err = porcobrar.Bloqueada(ctx, cuenta.ID); err != nil {
			return err
		}
		conAbonos, err := model.Query[models.Abono]().
			WhereEq("cuenta_por_cobrar_id", cuenta.ID).WhereEq("estado", models.AbonoVigente).Exists(ctx)
		switch {
		case err != nil:
			return err
		case cuenta.Estado == models.PorCobrarAnulada:
			fail = web.Invalid("motivo", "Esta cuenta ya está anulada.")
		case conAbonos:
			fail = web.Invalid("motivo", "Esta cuenta tiene abonos: anúlalos primero.")
		}
		if fail != nil {
			return nil
		}
		return porcobrar.Anular(ctx, &cuenta, form.Motivo)
	})
	if err != nil {
		return cuenta, web.Fail(err)
	}

	return cuenta, fail
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cuenta por cobrar anulada")

	return web.Back()
}

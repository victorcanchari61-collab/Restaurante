// Package qrrechazos rechaza un pedido QR que no se atenderá (una broma, un plato agotado): el
// cliente ve el motivo en su pantalla.
package qrrechazos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/pedidosqr"
	"app/models"
	"app/reglas"
)

type RechazoForm struct {
	Motivo string `json:"motivo"`
}

func (f *RechazoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.Requerido, reglas.MaxTexto(150)).Label("motivo"),
	)
}

// Rechazar lo comparten la web y la API.
func Rechazar(r *web.Request) (models.PedidoQr, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.PedidoQr{}, web.Fail(err)
	}

	solicitud, fail := pedidosqr.DelUsuario(r)
	if fail != nil {
		return solicitud, fail
	}
	form, err := r.Validate[RechazoForm]()
	if err != nil {
		return solicitud, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		bloqueada, err := model.Query[models.PedidoQr]().WhereEq("id", solicitud.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if fail = pedidosqr.SinAtender(bloqueada); fail != nil {
			return nil
		}

		return model.Update(ctx, &solicitud, db.Values{
			"estado": models.PedidoQrRechazado, "motivo": form.Motivo,
			"user_id": models.CurrentUser(r).ID, "resuelto_en": date.Now(ctx),
		})
	})
	if err != nil {
		return solicitud, web.Fail(err)
	}

	return solicitud, fail
}

func Store(r *web.Request) *web.Response {
	solicitud, fail := Rechazar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Pedido QR rechazado")

	return web.RedirectRoute("pedidos.index", "sucursal", solicitud.SucursalID)
}

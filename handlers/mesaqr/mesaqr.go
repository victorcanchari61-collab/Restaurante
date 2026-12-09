// Package mesaqr regenera o apaga el código QR de una mesa. Regenerarlo invalida el anterior (por
// ejemplo, si alguien se llevó una foto del código); apagado, la carta de la mesa responde 404.
package mesaqr

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/mesas"
	"app/models"
)

// Regenerar le da a la mesa de la ruta un token nuevo; lo comparten la web y la API.
func Regenerar(r *web.Request) (models.Mesa, *web.Response) {
	mesa, fail := mesaEditable(r)
	if fail != nil {
		return mesa, fail
	}

	if err := model.Update(r, &mesa, db.Values{"qr_token": models.NuevoTokenQR()}); err != nil {
		return mesa, web.Fail(err)
	}

	return mesa, nil
}

type EstadoForm struct {
	QrActivo bool `json:"qr_activo"`
}

// Cambiar prende o apaga el código QR de la mesa de la ruta; lo comparten la web y la API.
func Cambiar(r *web.Request) (models.Mesa, *web.Response) {
	mesa, fail := mesaEditable(r)
	if fail != nil {
		return mesa, fail
	}
	form, err := r.Bind[EstadoForm]()
	if err != nil {
		return mesa, web.Fail(err)
	}

	if err := model.Update(r, &mesa, db.Values{"qr_activo": form.QrActivo}); err != nil {
		return mesa, web.Fail(err)
	}

	return mesa, nil
}

func mesaEditable(r *web.Request) (models.Mesa, *web.Response) {
	if err := auth.Authorize(r, models.Can("cartaqr.edit")); err != nil {
		return models.Mesa{}, web.Fail(err)
	}

	return mesas.MesaDelUsuario(r)
}

func Store(r *web.Request) *web.Response {
	mesa, fail := Regenerar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Código QR de la mesa "+mesa.Numero+" regenerado: el anterior ya no sirve")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	mesa, fail := Cambiar(r)
	if fail != nil {
		return fail
	}

	if mesa.QrActivo {
		inertia.Flash(r, "toast", "Código QR de la mesa "+mesa.Numero+" activado")
	} else {
		inertia.Flash(r, "toast", "Código QR de la mesa "+mesa.Numero+" desactivado")
	}

	return web.Back()
}

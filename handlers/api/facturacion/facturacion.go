package facturacion

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/facturacion"
	"app/models"
)

// Show devuelve la empresa emisora (sin clave SOL ni certificado), o null si aún no se configura.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return web.Fail(err)
	}

	var logo *string
	if emisor != nil {
		logo = emisor.Logo
	}

	return web.JSON(map[string]any{"data": emisor, "listo": emisor != nil && emisor.Listo(), "logo": logo})
}

func Update(r *web.Request) *web.Response {
	e, fail := facturacion.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": e, "listo": e.Listo()})
}

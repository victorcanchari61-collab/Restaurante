package planillaanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/planillaanulaciones"
)

func Store(r *web.Request) *web.Response {
	pago, fail := planillaanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pago})
}

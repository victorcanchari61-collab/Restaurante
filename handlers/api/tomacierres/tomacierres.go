package tomacierres

import (
	"go.laravel.com/web"

	"app/handlers/tomacierres"
)

func Store(r *web.Request) *web.Response {
	toma, fail := tomacierres.Cerrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": toma})
}

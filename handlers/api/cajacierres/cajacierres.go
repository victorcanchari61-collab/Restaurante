package cajacierres

import (
	"go.laravel.com/web"

	"app/handlers/cajacierres"
)

func Store(r *web.Request) *web.Response {
	caja, fail := cajacierres.Cerrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": caja})
}

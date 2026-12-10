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

// Show devuelve el detalle del cierre de una caja: sus cifras, movimientos, arqueo y bóveda.
func Show(r *web.Request) *web.Response {
	return cajacierres.Show(r)
}

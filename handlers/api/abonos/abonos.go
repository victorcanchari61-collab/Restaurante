package abonos

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/abonos"
)

func Store(r *web.Request) *web.Response {
	abono, fail := abonos.Abonar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": abono}).WithStatus(http.StatusCreated)
}

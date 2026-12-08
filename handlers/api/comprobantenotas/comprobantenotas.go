package comprobantenotas

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/comprobantenotas"
)

func Store(r *web.Request) *web.Response {
	nota, fail := comprobantenotas.Emitir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": nota}).WithStatus(http.StatusCreated)
}

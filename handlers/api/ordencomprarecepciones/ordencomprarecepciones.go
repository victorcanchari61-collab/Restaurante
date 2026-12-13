package ordencomprarecepciones

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/ordencomprarecepciones"
)

func Store(r *web.Request) *web.Response {
	orden, fail := ordencomprarecepciones.Recibir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": orden}).WithStatus(http.StatusCreated)
}

package cartacopias

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/cartacopias"
)

func Store(r *web.Request) *web.Response {
	_, copia, fail := cartacopias.Copiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": copia}).WithStatus(http.StatusCreated)
}

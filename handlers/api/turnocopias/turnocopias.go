package turnocopias

import (
	"go.laravel.com/web"

	"app/handlers/turnocopias"
)

func Store(r *web.Request) *web.Response {
	semana, copiadas, fail := turnocopias.Copiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": semana, "copiadas": copiadas})
}

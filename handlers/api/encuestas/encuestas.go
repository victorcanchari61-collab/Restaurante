package encuestas

import (
	"go.laravel.com/web"

	"app/handlers/encuestas"
)

func Index(r *web.Request) *web.Response {
	_, filtros, respuestas, resumen, fail := encuestas.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": respuestas, "resumen": resumen, "filtros": filtros})
}

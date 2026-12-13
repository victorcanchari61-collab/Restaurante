package auditorias

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/auditoriadetalles"
	"app/handlers/auditorias"
)

func Index(r *web.Request) *web.Response {
	lista, fail := auditorias.Historial(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Show(r *web.Request) *web.Response {
	registro, fail := auditoriadetalles.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": registro})
}

func Store(r *web.Request) *web.Response {
	registro, fail := auditorias.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": registro}).WithStatus(http.StatusCreated)
}

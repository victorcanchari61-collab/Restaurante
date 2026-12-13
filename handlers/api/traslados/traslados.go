package traslados

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/traslados"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	_, lista, fail := traslados.Listar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	traslado, fail := traslados.Crear(r)
	if fail != nil {
		return fail
	}

	traslado, err := traslados.Detalle(r, traslado.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": traslado}).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("traslado.list")); err != nil {
		return web.Fail(err)
	}

	traslado, fail := traslados.DelUsuario(r)
	if fail != nil {
		return fail
	}

	traslado, err := traslados.Detalle(r, traslado.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": traslado})
}

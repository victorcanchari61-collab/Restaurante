package producciones

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/producciones"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	_, lista, fail := producciones.Listar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	produccion, fail := producciones.Producir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": produccion}).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("produccion.list")); err != nil {
		return web.Fail(err)
	}

	produccion, fail := producciones.DelUsuario(r)
	if fail != nil {
		return fail
	}

	produccion, err := producciones.Detalle(r, produccion.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": produccion})
}

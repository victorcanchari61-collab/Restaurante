package mantenimientoplanes

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/mantenimientoplanes"
)

func Index(r *web.Request) *web.Response {
	planes, fail := mantenimientoplanes.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": planes})
}

// Show devuelve el plan con los mantenimientos hechos por él.
func Show(r *web.Request) *web.Response {
	plan, fail := mantenimientoplanes.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": plan})
}

func Store(r *web.Request) *web.Response {
	plan, fail := mantenimientoplanes.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": plan}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	plan, fail := mantenimientoplanes.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": plan})
}

func Destroy(r *web.Request) *web.Response {
	if fail := mantenimientoplanes.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

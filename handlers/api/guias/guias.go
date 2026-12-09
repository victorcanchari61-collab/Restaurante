package guias

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/guias"
)

// Index lista las guías que salen de la sucursal o llegan a ella, con los mismos filtros de la web.
func Index(r *web.Request) *web.Response {
	_, _, lista, fail := guias.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Show(r *web.Request) *web.Response {
	g, fail := guias.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}

func Store(r *web.Request) *web.Response {
	g, fail := guias.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	g, fail := guias.Editar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := guias.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

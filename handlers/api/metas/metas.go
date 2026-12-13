package metas

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/metas"
)

func Index(r *web.Request) *web.Response {
	lista, fail := metas.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	meta, fail := metas.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": meta}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	meta, fail := metas.Editar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": meta})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := metas.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

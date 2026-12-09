package clientes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/clientes"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cliente.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := clientes.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	cliente, fail := clientes.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cliente}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	cliente, fail := clientes.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cliente})
}

func Destroy(r *web.Request) *web.Response {
	if fail := clientes.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

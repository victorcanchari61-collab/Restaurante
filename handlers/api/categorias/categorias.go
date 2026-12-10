package categorias

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/categorias"
	"app/models"
)

// Index devuelve la carta de la sucursal: las categorías en orden, cada una con sus productos.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	list, err := categorias.Carta(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	categoria, fail := categorias.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": categoria}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	categoria, fail := categorias.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": categoria})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := categorias.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

package productos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/productos"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	list, err := productos.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	producto, fail := productos.DelUsuario(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": producto})
}

func Store(r *web.Request) *web.Response {
	producto, fail := productos.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": producto}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	producto, fail := productos.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": producto})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := productos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

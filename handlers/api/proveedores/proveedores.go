package proveedores

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/proveedores"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("proveedor.list")); err != nil {
		return web.Fail(err)
	}

	lista, _, err := proveedores.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	proveedor, fail := proveedores.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": proveedor}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	proveedor, fail := proveedores.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": proveedor})
}

func Destroy(r *web.Request) *web.Response {
	if fail := proveedores.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

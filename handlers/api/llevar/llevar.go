package llevar

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/llevar"
	"app/models"
)

// Index lista los pedidos para llevar y delivery de la sucursal que aún no se cobran.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	pedidos, err := llevar.EnCurso(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": pedidos})
}

func Store(r *web.Request) *web.Response {
	pedido, fail := llevar.Abrir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedido}).WithStatus(http.StatusCreated)
}

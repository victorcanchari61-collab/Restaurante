package pedidos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/pedidos"
	"app/models"
)

// Index lista los pedidos en curso de la sucursal, para pintar el salón.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	list, err := pedidos.Abiertos(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	pedido, creado, fail := pedidos.Abrir(r)
	if fail != nil {
		return fail
	}

	if !creado {
		return web.JSON(map[string]any{"data": pedido})
	}

	return web.JSON(map[string]any{"data": pedido}).WithStatus(http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	encontrado, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return fail
	}

	pedido, err := pedidos.ConItems(r, encontrado.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": pedido})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := pedidos.Cancelar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

package cartaqr

import (
	"go.laravel.com/web"

	"app/handlers/cartaqr"
)

// Show trae los códigos QR de las mesas de la sucursal por área y el de su carta general.
func Show(r *web.Request) *web.Response {
	sucursal, fail := cartaqr.DeLaSucursal(r)
	if fail != nil {
		return fail
	}

	lista, general, err := cartaqr.Codigos(r, sucursal, 0)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{
		"areas": lista, "general": general, "carta_pedidos": sucursal.CartaPedidos,
	}})
}

func Update(r *web.Request) *web.Response {
	sucursal, fail := cartaqr.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": sucursal})
}

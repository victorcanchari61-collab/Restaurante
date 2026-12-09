package foodcost

import (
	"go.laravel.com/web"

	"app/handlers/foodcost"
)

// Index costea la carta en la sucursal, con el resumen de los platos activos.
func Index(r *web.Request) *web.Response {
	sucursal, platos, fail := foodcost.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": platos, "resumen": foodcost.Resumir(platos, sucursal)})
}

func Show(r *web.Request) *web.Response {
	plato, fail := foodcost.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": plato})
}

// Package metaavances dice cómo va el mes frente a la meta de venta: en una sucursal o en todas las
// del usuario, de la que más cumple a la que menos.
package metaavances

import (
	"go.laravel.com/web"

	"app/handlers/metas"
)

func Index(r *web.Request) *web.Response {
	ranking, fail := metas.DeLaEmpresa(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": ranking})
}

func Show(r *web.Request) *web.Response {
	_, avance, fail := metas.DeLaSucursal(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": avance})
}

// Package cadena es el panel consolidado de las sucursales del usuario en un periodo.
package cadena

import (
	"go.laravel.com/web"

	"app/handlers/cadena"
)

func Index(r *web.Request) *web.Response {
	panel, fail := cadena.Armar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": panel})
}

package bitacora

import (
	"go.laravel.com/web"

	"app/handlers/bitacora"
)

// Index lista lo anotado en la bitácora en el periodo, lo último primero, con los mismos filtros
// de la web.
func Index(r *web.Request) *web.Response {
	filtros, registros, fail := bitacora.Buscar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": registros, "filtros": filtros, "limite": bitacora.Limite})
}

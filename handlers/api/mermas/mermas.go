package mermas

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/mermas"
)

// Index son las mermas de la sucursal; ?desde, ?hasta, ?motivo e ?insumo las filtran.
func Index(r *web.Request) *web.Response {
	_, filtros, lista, fail := mermas.Listar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista, "filtros": filtros})
}

func Store(r *web.Request) *web.Response {
	merma, fail := mermas.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": merma}).WithStatus(http.StatusCreated)
}

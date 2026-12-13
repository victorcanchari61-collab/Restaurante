package turnocoberturas

import (
	"go.laravel.com/web"

	"app/handlers/turnocoberturas"
)

func Update(r *web.Request) *web.Response {
	turno, fail := turnocoberturas.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": turno})
}

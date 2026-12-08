package mesajuntas

import (
	"go.laravel.com/web"

	"app/handlers/mesajuntas"
)

// Store responde con el grupo: la mesa principal primero y luego las unidas.
func Store(r *web.Request) *web.Response {
	principal, fail := mesajuntas.Juntar(r)
	if fail != nil {
		return fail
	}

	principal.Area = nil
	grupo, err := mesajuntas.Grupo(r, principal)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": grupo})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := mesajuntas.Separar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

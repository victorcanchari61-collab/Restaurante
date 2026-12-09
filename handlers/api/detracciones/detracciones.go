package detracciones

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/detracciones"
)

// Index lista el catálogo, que es público (SUNAT): lo necesita quien registra compras o factura.
func Index(r *web.Request) *web.Response {
	codigos, err := detracciones.Catalogo(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": codigos})
}

func Store(r *web.Request) *web.Response {
	codigo, fail := detracciones.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": codigo}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	codigo, fail := detracciones.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": codigo})
}

func Destroy(r *web.Request) *web.Response {
	if fail := detracciones.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

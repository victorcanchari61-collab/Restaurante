package comprobantenotas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/comprobantenotas"
	"app/handlers/comprobantes"
	"app/models"
)

// Index lista las notas de crédito y débito de la sucursal, cada una con el comprobante que modifica.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := comprobantes.NotasDeSucursal(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	nota, fail := comprobantenotas.Emitir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": nota}).WithStatus(http.StatusCreated)
}

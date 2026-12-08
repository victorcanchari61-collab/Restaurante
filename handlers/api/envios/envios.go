package envios

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/envios"
	"app/handlers/pedidos"
)

func Store(r *web.Request) *web.Response {
	enviado, fail := envios.Enviar(r)
	if fail != nil {
		return fail
	}

	pedido, err := pedidos.ConItems(r, enviado.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": pedido}).WithStatus(http.StatusCreated)
}

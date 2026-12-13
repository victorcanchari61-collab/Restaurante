// Package encuestaenlaces da el enlace de la encuesta de un pedido, para mostrar su QR al cliente.
package encuestaenlaces

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/calificaciones"
	"app/handlers/pedidos"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return fail
	}
	enlace, err := calificaciones.Enlace(r, pedido.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": map[string]any{
		"token": models.TokenEncuesta(r, pedido.ID),
		"url":   enlace,
	}})
}

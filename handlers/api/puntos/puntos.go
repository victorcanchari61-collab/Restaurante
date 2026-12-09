package puntos

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/programapuntos"
	"app/handlers/puntoajustes"
	"app/handlers/puntos"
	"app/models"
)

// Index devuelve el programa, los clientes con puntos y los últimos movimientos.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("puntos.list")); err != nil {
		return web.Fail(err)
	}

	res, err := puntos.Leer(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": res})
}

func Programa(r *web.Request) *web.Response {
	programa, fail := programapuntos.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": programa})
}

func Ajuste(r *web.Request) *web.Response {
	cliente, fail := puntoajustes.Ajustar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cliente})
}

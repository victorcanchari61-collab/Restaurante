// Package bancos expone a la API las cuentas, sus movimientos, transferencias y depósitos.
package bancos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cuentaanulaciones"
	"app/handlers/cuentamovimientos"
	"app/handlers/depositos"
	"app/handlers/transferencias"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.list")); err != nil {
		return web.Fail(err)
	}

	cuentas, err := bancos.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": cuentas})
}

func Store(r *web.Request) *web.Response {
	cuenta, fail := bancos.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cuenta}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	cuenta, fail := bancos.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cuenta})
}

func Destroy(r *web.Request) *web.Response {
	if fail := bancos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

// Movimientos lista los movimientos de la cuenta, los últimos primero.
func Movimientos(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.list")); err != nil {
		return web.Fail(err)
	}

	cuenta, err := model.FromRoute[models.Cuenta](r, "cuenta")
	if err != nil {
		return web.Fail(err)
	}
	lista, err := bancos.Movimientos(r, cuenta.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Movimiento(r *web.Request) *web.Response {
	mov, fail := cuentamovimientos.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mov}).WithStatus(http.StatusCreated)
}

func Transferencia(r *web.Request) *web.Response {
	mov, fail := transferencias.Transferir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mov}).WithStatus(http.StatusCreated)
}

func Deposito(r *web.Request) *web.Response {
	mov, fail := depositos.Depositar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mov}).WithStatus(http.StatusCreated)
}

func Anulacion(r *web.Request) *web.Response {
	mov, fail := cuentaanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mov})
}

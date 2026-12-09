// Package porpagar junta lo que se les debe a los proveedores en todas las sucursales del usuario:
// las compras al crédito que faltan pagar, con su vencimiento.
package porpagar

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/sucursalactiva"
	"app/models"
)

// EnSucursales filtra por las sucursales dadas; arma "col in (?, ?, …)" porque la lista varía.
func EnSucursales(col string, ids []int64) (string, []any) {
	marcas := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		marcas[i], args[i] = "?", id
	}
	if len(ids) == 0 {
		return "1 = 0", nil
	}

	return col + " in (" + strings.Join(marcas, ", ") + ")", args
}

// Deudas son las compras de esas sucursales con algo por pagar, la que vence antes primero: el neto al
// proveedor o la detracción que falta depositar en su cuenta del Banco de la Nación.
func Deudas(ctx context.Context, sucursales []int64) ([]models.Compra, error) {
	filtro, args := EnSucursales("sucursal_id", sucursales)

	return model.Query[models.Compra]().
		WhereRaw(filtro, args...).
		WhereEq("estado", models.CompraRegistrada).
		WhereRaw("(" + models.CompraDebeSQL + " or " + models.DetraccionPendienteSQL + ")").
		With("proveedor").
		OrderBy("vence_en").OrderBy("fecha").
		Get(ctx)
}

func ids(sucursales []models.Sucursal) []int64 {
	lista := make([]int64, len(sucursales))
	for i, s := range sucursales {
		lista[i] = s.ID
	}

	return lista
}

// Listado autoriza y trae las deudas de las sucursales del usuario; lo comparten la web y la API.
func Listado(r *web.Request) ([]models.Compra, []models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("porpagar.list")); err != nil {
		return nil, nil, web.Fail(err)
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, nil, web.Fail(err)
	}
	deudas, err := Deudas(r, ids(sucursales))
	if err != nil {
		return nil, nil, web.Fail(err)
	}

	return deudas, sucursales, nil
}

func Index(r *web.Request) *web.Response {
	deudas, sucursales, fail := Listado(r)
	if fail != nil {
		return fail
	}

	var (
		cuentas []models.Cuenta
		cajas   []models.Caja
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			cuentas, err = model.Query[models.Cuenta]().WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			filtro, args := EnSucursales("sucursal_id", ids(sucursales))
			cajas, err = model.Query[models.Caja]().WhereRaw(filtro, args...).WhereEq("estado", models.CajaAbierta).Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	conCaja := make([]int64, len(cajas))
	for i, c := range cajas {
		conCaja[i] = c.SucursalID
	}

	return inertia.Render("PorPagar/Index", inertia.Props{
		"compras":        deudas,
		"sucursales":     sucursales,
		"cuentas":        cuentas,
		"cajas_abiertas": conCaja,
		"metodos":        models.MetodosPago,
		"hoy":            date.Of(models.Ahora()),
	})
}

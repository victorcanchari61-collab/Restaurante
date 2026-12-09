// Package kardex muestra los movimientos de insumos de una sucursal, de todos o de uno.
package kardex

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "kardex.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var filtro stock.Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return web.Fail(err)
	}

	var (
		movimientos []models.InventarioMovimiento
		insumos     []models.Insumo
		sucursales  []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			movimientos, err = stock.Kardex(ctx, sucursal.ID, filtro.Insumo)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Kardex/Index", inertia.Props{
		"sucursal":    sucursal,
		"sucursales":  sucursales,
		"movimientos": movimientos,
		"insumos":     insumos,
		"filtro":      filtro,
	})
}

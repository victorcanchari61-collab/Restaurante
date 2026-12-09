// Package lotes muestra los lotes de insumos de una sucursal con su vencimiento.
package lotes

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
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

	return sucursalactiva.Ir(r, "lotes.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		lotes      []models.InsumoLote
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			lotes, err = stock.Lotes(ctx, sucursal.ID)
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

	return inertia.Render("Lotes/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"lotes":      lotes,
		"hoy":        models.Ahora().Format("2006-01-02"),
		"por_vencer": models.DiasPorVencer,
	})
}

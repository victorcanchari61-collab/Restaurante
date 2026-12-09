package repartos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/repartos"
	"app/models"
)

// Index devuelve los pedidos delivery en curso y los de hoy, con los repartidores de la sucursal.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reparto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		pedidos      []models.Pedido
		repartidores []models.Empleado
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			pedidos, err = repartos.Tablero(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			repartidores, err = repartos.Repartidores(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": pedidos, "repartidores": repartidores})
}

func Update(r *web.Request) *web.Response {
	pedido, fail := repartos.Mover(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedido})
}

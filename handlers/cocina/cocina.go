// Package cocina es la pantalla de cocina (KDS): los platos enviados de la sucursal, por estación.
package cocina

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

// EnCurso lista los platos que la cocina aún no entregó, del más antiguo al más nuevo. Lo de más de
// un día se da por perdido: un plato que nadie marcó no debe quedar en la pantalla para siempre.
func EnCurso(ctx context.Context, sucursalID int64) ([]models.PedidoItem, error) {
	return model.Query[models.PedidoItem]().
		WhereIn("estado", models.EnCocina).
		WhereGt("created_at", time.Now().Add(-24*time.Hour)).
		WhereRelationEq("pedido", "sucursal_id", sucursalID).
		WhereRelation("pedido", "estado", "<>", models.PedidoAnulado).
		With("pedido.mesa", "pedido.user").
		OrderBy("id").
		Get(ctx)
}

// Index lleva a la cocina de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cocina.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "cocina.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cocina.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		items      []models.PedidoItem
		estaciones []models.Estacion
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			items, err = EnCurso(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			estaciones, err = model.Query[models.Estacion]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("activo", true).OrderBy("nombre").Get(ctx)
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

	return inertia.Render("Cocina/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"estaciones": estaciones,
		"items":      items,
	})
}

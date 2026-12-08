package dashboard

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	var sucursales, usuarios, roles int

	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = model.Query[models.Sucursal]().WhereEq("activo", true).Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			usuarios, err = model.Query[models.User]().WhereEq("activo", true).Count(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			roles, err = model.Query[models.Role]().Count(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"stats": map[string]int{"sucursales": sucursales, "usuarios": usuarios, "roles": roles},
	})
}

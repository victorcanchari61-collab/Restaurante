// Package dashboard es Inicio: cada módulo con sus pantallas, lo que la persona ya puede hacer en
// ellas y, lo que no, se pide desde aquí con un clic.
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
	yo := models.CurrentUser(r)

	var (
		tiene   []string
		pedidos []string
		roles   []models.Role
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			tiene, err = yo.PermissionNames(ctx)
			return err
		},
		func(ctx context.Context) error {
			abiertas, err := model.Query[models.SolicitudPermiso]().
				WhereEq("user_id", yo.ID).WhereEq("estado", models.SolicitudPendiente).Get(ctx)
			for _, s := range abiertas {
				pedidos = append(pedidos, s.Permiso)
			}
			return err
		},
		func(ctx context.Context) (err error) {
			roles, err = model.Query[models.Role]().
				WhereRaw("id in (select role_id from role_user where user_id = ?)", yo.ID).Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	nombres := make([]string, len(roles))
	for i, rol := range roles {
		nombres[i] = rol.Name
	}

	return inertia.Render("Dashboard", inertia.Props{
		"catalogo": models.Catalogo,
		"acciones": models.Acciones,
		"tiene":    tiene,
		"pedidos":  pedidos,
		"roles":    nombres,
	})
}

// Package dashboard es Inicio: cada módulo con sus pantallas, lo que la persona ya puede hacer en
// ellas y, lo que no, se pide desde aquí con un clic.
package dashboard

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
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
		marca   map[string]any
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
		func(ctx context.Context) (err error) {
			marca, err = miAsistencia(ctx, yo.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	// Los gráficos de Inicio son cifras del negocio: solo para quien puede ver reportes.
	var tab *Tablero
	if slices.Contains(tiene, "reporte.list") {
		if tab, err = tablero(r); err != nil {
			return web.Fail(err)
		}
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
		"marca":    marca,
		"tablero":  tab,
	})
}

// miAsistencia dice, si el usuario es un empleado activo, cómo va su marca de hoy; nil si no lo es.
func miAsistencia(ctx context.Context, userID int64) (map[string]any, error) {
	empleado, err := model.Query[models.Empleado]().WhereEq("user_id", userID).WhereEq("activo", true).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	marca := map[string]any{"entrada": nil, "salida": nil}
	hoy, err := model.Query[models.Asistencia]().
		WhereEq("empleado_id", empleado.ID).WhereEq("fecha", date.Of(models.Ahora()).String()).First(ctx)
	if db.IsNotFound(err) {
		return marca, nil
	}
	if err != nil {
		return nil, err
	}
	marca["entrada"], marca["salida"] = hoy.Entrada, hoy.Salida

	return marca, nil
}

// Package dashboard es la portada: el saludo, la marca de asistencia y los gráficos del negocio, con
// una vista general y otras por tema (ventas, finanzas, equipo y en vivo).
package dashboard

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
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
		tiene []string
		roles []models.Role
		marca map[string]any
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			tiene, err = yo.PermissionNames(ctx)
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

	// Los gráficos son cifras del negocio: solo para quien puede ver reportes.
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
		"roles":   nombres,
		"marca":   marca,
		"tablero": tab,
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

// Las vistas del dashboard aparte de la general.
var vistas = []string{"ventas", "finanzas", "equipo", "en-vivo"}

// Vista es una de las vistas por tema del dashboard.
func Vista(r *web.Request) *web.Response {
	vista := r.PathValue("vista")
	if !slices.Contains(vistas, vista) {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.Can("reporte.list")); err != nil {
		return web.Fail(err)
	}

	tab, err := tablero(r)
	if err != nil {
		return web.Fail(err)
	}
	if tab == nil {
		return web.Abortf(http.StatusNotFound, "No hay una sucursal activa.")
	}

	return inertia.Render("Dashboard/Vista", inertia.Props{"vista": vista, "tablero": tab})
}

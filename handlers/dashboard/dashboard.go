// Package dashboard son los gráficos del negocio: una vista general y otras por tema (ventas,
// finanzas, equipo y en vivo).
package dashboard

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Show es el dashboard general: las cifras del negocio para quien puede ver reportes.
func Show(r *web.Request) *web.Response {
	tiene, err := models.CurrentUser(r).PermissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	var tab *Tablero
	if slices.Contains(tiene, "reporte.list") {
		if tab, err = tablero(r); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Dashboard", inertia.Props{"tablero": tab})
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

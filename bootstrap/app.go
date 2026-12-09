package bootstrap

import (
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/envivo"
	"app/handlers/sucursalactiva"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
				// El navegador solo cifra el historial en un contexto seguro (HTTPS).
				EncryptHistory: strings.HasPrefix(cfg.App.URL, "https://"),
			})
			m.Web.Append(models.GastarAlTerminar{})
			m.API.Append(models.GastarAlTerminar{})
			m.Web.Append(envivo.Avisar{})
			m.API.Append(envivo.Avisar{})
		},
		Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})},
		Views: resources.Views,

		Drivers:    []db.Driver{mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	user := models.CurrentUser(r)
	permissions := []string{}
	sucursales := []models.Sucursal{}
	var elegida int64
	pendientes := 0
	avisos := map[string]int{}

	if user != nil {
		var err error
		if permissions, err = user.PermissionNames(r); err != nil {
			return nil, err
		}
		if sucursales, err = sucursalactiva.Disponibles(r); err != nil {
			return nil, err
		}
		elegida = sucursalactiva.Elegida(r, sucursales)
		// Quien resuelve solicitudes ve cuántas esperan, sin tener que entrar a Accesos.
		if slices.Contains(permissions, "acceso.edit") {
			if pendientes, err = model.Query[models.SolicitudPermiso]().WhereEq("estado", models.SolicitudPendiente).Count(r); err != nil {
				return nil, err
			}
		}
		if avisos, err = avisosDe(r, user, permissions); err != nil {
			return nil, err
		}
	}

	return inertia.Props{
		"name":                   config.From(r).App.Name,
		"status":                 r.Session().Get("status"),
		"auth.user":              user,
		"auth.permissions":       permissions,
		"sucursales":             sucursales,
		"sucursal_activa":        elegida,
		"solicitudes_pendientes": pendientes,
		"avisos":                 avisos,
	}, nil
}

// avisosDe cuenta, por vista del menú, lo que espera al usuario: los requerimientos en el paso
// que él resuelve y los lotes vencidos o por vencer de su sucursal.
func avisosDe(r *web.Request, user *models.User, permisos []string) (map[string]int, error) {
	avisos := map[string]int{}
	enSuSucursal := func(tabla string) *db.Query {
		q := db.Table(tabla)
		if user.SucursalID != nil {
			q = q.WhereEq("sucursal_id", *user.SucursalID)
		}
		return q
	}

	var estados []string
	pasos := map[string]string{
		"requerimiento.revisar": models.RequerimientoPendiente,
		"requerimiento.aprobar": models.RequerimientoPorAprobar,
		"requerimiento.atender": models.RequerimientoAprobado,
	}
	for permiso, estado := range pasos {
		if slices.Contains(permisos, permiso) {
			estados = append(estados, estado)
		}
	}
	if len(estados) > 0 {
		n, err := enSuSucursal("requerimientos").WhereIn("estado", estados).Count(r)
		if err != nil {
			return nil, err
		}
		avisos["/requerimientos"] = int(n)
	}

	if slices.Contains(permisos, "stock.list") {
		limite := models.Ahora().AddDate(0, 0, models.DiasPorVencer).Format("2006-01-02")
		n, err := enSuSucursal("insumo_lotes").WhereGt("cantidad", 0).WhereNotNull("vence_en").
			WhereLe("vence_en", limite).Count(r)
		if err != nil {
			return nil, err
		}
		avisos["/lotes"] = int(n)
	}

	return avisos, nil
}

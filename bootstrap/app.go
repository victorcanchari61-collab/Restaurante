package bootstrap

import (
	"context"
	"slices"
	"strings"
	"sync"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/alertas"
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
			// En el servidor nginx atiende el HTTPS y le pasa la petición a la app por 127.0.0.1: sin confiar en
			// él, la app se cree en http y redirige a http://, que el navegador bloquea (contenido mixto).
			m.Proxies = []string{"127.0.0.1", "::1"}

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
	pendientes := 0

	if user != nil {
		var err error
		if permissions, err = user.PermissionNames(r); err != nil {
			return nil, err
		}
		if sucursales, err = sucursalactiva.Disponibles(r); err != nil {
			return nil, err
		}
		// Quien resuelve solicitudes ve cuántas esperan, sin tener que entrar a Accesos.
		if slices.Contains(permissions, "acceso.edit") {
			if pendientes, err = model.Query[models.SolicitudPermiso]().WhereEq("estado", models.SolicitudPendiente).Count(r); err != nil {
				return nil, err
			}
		}
	}

	// Las alertas se calculan después del handler (ya con sus cambios) y una sola vez para la
	// campana y los números del menú; una recarga parcial que no las pide no las calcula.
	calcular := sync.OnceValues(func() ([]alertas.Alerta, error) {
		if user == nil {
			return []alertas.Alerta{}, nil
		}
		return alertas.Para(r, permissions, sucursales)
	})

	return inertia.Props{
		"name":             config.From(r).App.Name,
		"status":           r.Session().Get("status"),
		"auth.user":        user,
		"auth.permissions": permissions,
		"sucursales":       sucursales,
		// Después del handler: la página que se abre puede recordar su sucursal como la elegida.
		"sucursal_activa": inertia.Lazy(func(context.Context) (int64, error) {
			if user == nil {
				return 0, nil
			}
			return sucursalactiva.Elegida(r, sucursales), nil
		}),
		"solicitudes_pendientes": pendientes,
		"alertas": inertia.Lazy(func(context.Context) ([]alertas.Alerta, error) {
			return calcular()
		}),
		"avisos": inertia.Lazy(func(context.Context) (map[string]int, error) {
			lista, err := calcular()
			return alertas.Avisos(lista), err
		}),
	}, nil
}

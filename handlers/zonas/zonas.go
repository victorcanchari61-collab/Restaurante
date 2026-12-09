// Package zonas guarda las zonas de reparto de cada sucursal y lo que cuesta llevar un pedido a cada una.
package zonas

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type ZonaForm struct {
	Nombre  string          `json:"nombre"`
	Tarifa  numeric.Decimal `json:"tarifa"`
	Minutos int             `json:"minutos"`
	Activo  bool            `json:"activo"`
}

func (f *ZonaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100)).Label("nombre"),
		rule.Field(&f.Tarifa, reglas.MinNumero(0), reglas.MaxNumero(9999)).Label("tarifa").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Minutos, reglas.MinNumero(0), reglas.MaxNumero(600)).Label("minutos").Invalid(reglas.NoEsNumero),
	)
}

func (f *ZonaForm) Fill(z *models.Zona) {
	z.Nombre = strings.TrimSpace(f.Nombre)
	z.Tarifa = f.Tarifa.Round(2)
	z.Minutos = f.Minutos
	z.Activo = f.Activo
}

// DeLaSucursal lista las zonas de la sucursal por nombre; con soloActivas, las que se pueden elegir.
func DeLaSucursal(ctx context.Context, sucursalID int64, soloActivas bool) ([]models.Zona, error) {
	q := model.Query[models.Zona]().WhereEq("sucursal_id", sucursalID)
	if soloActivas {
		q = q.WhereEq("activo", true)
	}

	return q.OrderBy("nombre").Get(ctx)
}

// Elegible trae la zona si es de la sucursal y está activa; si no, el error para el campo zona_id.
func Elegible(ctx context.Context, zonaID, sucursalID int64) (models.Zona, *web.Response, error) {
	zona, err := model.Query[models.Zona]().
		WhereEq("id", zonaID).WhereEq("sucursal_id", sucursalID).WhereEq("activo", true).First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return zona, web.Invalid("zona_id", "Esa zona no es de esta sucursal o está desactivada."), nil
		}
		return zona, nil, err
	}

	return zona, nil, nil
}

func repetida(ctx context.Context, sucursalID int64, nombre string, actual int64) (*web.Response, error) {
	hay, err := model.Query[models.Zona]().
		WhereEq("sucursal_id", sucursalID).WhereEq("nombre", strings.TrimSpace(nombre)).WhereNe("id", actual).Exists(ctx)
	if err != nil || !hay {
		return nil, err
	}

	return web.Invalid("nombre", "Ya hay una zona con ese nombre en esta sucursal."), nil
}

// DelUsuario trae la zona de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Zona, *web.Response) {
	zona, err := model.FromRoute[models.Zona](r, "zona")
	if err != nil {
		return zona, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(zona.SucursalID) {
		return zona, web.Abort(http.StatusNotFound)
	}

	return zona, nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Zona, *web.Response) {
	var zona models.Zona
	if err := auth.Authorize(r, models.Can("zona.create")); err != nil {
		return zona, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return zona, fail
	}

	form, err := r.Validate[ZonaForm]()
	if err != nil {
		return zona, web.Fail(err)
	}
	if fail, err := repetida(r, sucursal.ID, form.Nombre, 0); err != nil || fail != nil {
		if err != nil {
			return zona, web.Fail(err)
		}
		return zona, fail
	}

	zona.SucursalID = sucursal.ID
	form.Fill(&zona)
	if err := model.Create(r, &zona); err != nil {
		return zona, web.Fail(err)
	}

	return zona, nil
}

func Actualizar(r *web.Request) (models.Zona, *web.Response) {
	if err := auth.Authorize(r, models.Can("zona.edit")); err != nil {
		return models.Zona{}, web.Fail(err)
	}

	zona, fail := DelUsuario(r)
	if fail != nil {
		return zona, fail
	}

	form, err := r.Validate[ZonaForm]()
	if err != nil {
		return zona, web.Fail(err)
	}
	if fail, err := repetida(r, zona.SucursalID, form.Nombre, zona.ID); err != nil || fail != nil {
		if err != nil {
			return zona, web.Fail(err)
		}
		return zona, fail
	}

	form.Fill(&zona)
	if err := model.Save(r, &zona); err != nil {
		return zona, web.Fail(err)
	}

	return zona, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("zona.delete")); err != nil {
		return web.Fail(err)
	}

	zona, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}

	usada, err := model.Query[models.Pedido]().WhereEq("zona_id", zona.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usada {
		return web.Invalid("zona", "Esta zona ya tiene pedidos: desactívala en vez de borrarla.")
	}

	if err := model.Delete(r, &zona); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("zona.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "zonas.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("zona.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		zonas      []models.Zona
		sucursales []models.Sucursal
		pedidos    map[int64]int
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			zonas, err = DeLaSucursal(ctx, sucursal.ID, false)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) error {
			// Cuántos pedidos fueron a cada zona en los últimos 30 días.
			lista, err := model.Query[models.Pedido]().
				WhereEq("sucursal_id", sucursal.ID).WhereNotNull("zona_id").WhereNe("estado", models.PedidoAnulado).
				WhereGe("created_at", models.Ahora().AddDate(0, 0, -30)).Get(ctx)
			pedidos = map[int64]int{}
			for _, p := range lista {
				pedidos[*p.ZonaID]++
			}
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Zonas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"zonas":      zonas,
		"pedidos":    pedidos,
	})
}

func Store(r *web.Request) *web.Response {
	zona, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Zona %s creada", zona.Nombre))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Zona actualizada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Zona eliminada")

	return web.Back()
}

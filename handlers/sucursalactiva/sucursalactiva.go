// Package sucursalactiva recuerda en la sesión la sucursal con la que trabaja quien no tiene una fija.
package sucursalactiva

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

const clave = "sucursal_activa"

// Disponibles lista las sucursales activas que el usuario puede elegir: solo la suya si tiene una fija.
func Disponibles(r *web.Request) ([]models.Sucursal, error) {
	query := model.Query[models.Sucursal]().WhereEq("activo", true).OrderBy("nombre")
	if user := models.CurrentUser(r); user.SucursalID != nil {
		query = query.WhereEq("id", *user.SucursalID)
	}

	return query.Get(r)
}

// Elegida es la sucursal fija del usuario, o la que eligió en el menú, o la primera disponible; 0 si no hay.
func Elegida(r *web.Request, disponibles []models.Sucursal) int64 {
	if user := models.CurrentUser(r); user.SucursalID != nil {
		return *user.SucursalID
	}

	id, _ := r.Session().Value[int64](clave)
	if slices.ContainsFunc(disponibles, func(s models.Sucursal) bool { return s.ID == id }) {
		return id
	}
	if len(disponibles) > 0 {
		return disponibles[0].ID
	}

	return 0
}

// Ir redirige a la ruta nombrada de la sucursal elegida.
func Ir(r *web.Request, ruta string) *web.Response {
	disponibles, err := Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	id := Elegida(r, disponibles)
	if id == 0 {
		inertia.Flash(r, "toast", "Primero crea una sucursal")

		return web.RedirectRoute("sucursales.index")
	}

	return web.RedirectRoute(ruta, "sucursal", id)
}

type ElegirForm struct {
	SucursalID int64 `json:"sucursal_id"`
}

func (f *ElegirForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SucursalID, reglas.Requerido).Label("sucursal").Invalid(reglas.NoEsNumero),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ElegirForm]()
	if err != nil {
		return web.Fail(err)
	}

	disponibles, err := Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}
	i := slices.IndexFunc(disponibles, func(s models.Sucursal) bool { return s.ID == form.SucursalID })
	if i < 0 {
		return web.Invalid("sucursal_id", "No puedes trabajar en esa sucursal.")
	}

	r.Session().Put(clave, form.SucursalID)
	inertia.Flash(r, "toast", "Trabajando en "+disponibles[i].Nombre)

	return web.Back()
}

// Recordada es la sucursal elegida guardada en la sesión; 0 si no hay sesión (la API) o no eligió.
func Recordada(r *web.Request) int64 {
	if !r.HasSession() {
		return 0
	}
	id, _ := r.Session().Value[int64](clave)

	return id
}

// Recordar deja como elegida la sucursal que el usuario abrió (solo en rutas web, que tienen sesión).
func Recordar(r *web.Request, sucursalID int64) {
	r.Session().Put(clave, sucursalID)
}

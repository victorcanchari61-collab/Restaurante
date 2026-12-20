// Package solicitudespermiso deja que cualquiera pida un permiso que no tiene, justo cuando se topa
// con la acción bloqueada. Sin esto la petición viaja por WhatsApp y se concede sin constancia.
package solicitudespermiso

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type SolicitudForm struct {
	Permiso string  `json:"permiso"`
	Motivo  *string `json:"motivo"`
}

func (f *SolicitudForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Permiso, reglas.Requerido, reglas.Opcion(models.Permisos()...)).Label("permiso"),
		rule.Field(&f.Motivo, reglas.MaxTexto(300)).Label("motivo"),
	)
}

// Create da lo que se puede pedir: el catálogo, lo que la persona ya tiene y lo que ya pidió.
func Create(r *web.Request) *web.Response {
	yo := models.CurrentUser(r)
	tiene, err := yo.PermissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	// Lo que ya pidió y espera respuesta, para no dejarlo pedir dos veces.
	abiertas, err := model.Query[models.SolicitudPermiso]().
		WhereEq("user_id", yo.ID).WhereEq("estado", models.SolicitudPendiente).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	pedidos := make([]string, len(abiertas))
	for i, s := range abiertas {
		pedidos[i] = s.Permiso
	}

	return web.JSON(map[string]any{"catalogo": models.Catalogo, "acciones": models.Acciones, "tiene": tiene, "pedidos": pedidos})
}

// Index da lo que espera respuesta, para resolverlo desde el modal del menú sin entrar a Accesos.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return web.Fail(err)
	}

	pendientes, err := model.Query[models.SolicitudPermiso]().With("user").
		WhereEq("estado", models.SolicitudPendiente).OrderBy("id").Limit(100).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"solicitudes": pendientes, "catalogo": models.Catalogo, "acciones": models.Acciones})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Solicitar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Solicitud enviada; un administrador la verá en Accesos")

	return web.Back()
}

func Solicitar(r *web.Request) (models.SolicitudPermiso, *web.Response) {
	var solicitud models.SolicitudPermiso
	form, err := r.Validate[SolicitudForm]()
	if err != nil {
		return solicitud, web.Fail(err)
	}

	yo := models.CurrentUser(r)
	tiene, err := yo.PermissionNames(r)
	if err != nil {
		return solicitud, web.Fail(err)
	}
	if slices.Contains(tiene, form.Permiso) {
		return solicitud, web.Invalid("permiso", "Ya puedes "+models.DescribirPermiso(form.Permiso)+".")
	}

	// Pulsar dos veces no debe llenar la bandeja de copias: se devuelve la que ya está abierta.
	solicitud, err = model.Query[models.SolicitudPermiso]().
		WhereEq("user_id", yo.ID).WhereEq("permiso", form.Permiso).WhereEq("estado", models.SolicitudPendiente).
		First(r)
	if err == nil {
		return solicitud, nil
	}
	if !db.IsNotFound(err) {
		return solicitud, web.Fail(err)
	}

	solicitud = models.SolicitudPermiso{UserID: yo.ID, Permiso: form.Permiso, Motivo: form.Motivo, Estado: models.SolicitudPendiente}
	if err := model.Create(r, &solicitud); err != nil {
		return solicitud, web.Fail(err)
	}

	return solicitud, nil
}

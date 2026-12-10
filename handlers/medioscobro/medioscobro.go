// Package medioscobro dice a qué cuenta bancaria cae lo que una sucursal cobra por Yape, Plin, el
// POS o transferencia.
package medioscobro

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/models"
	"app/reglas"
)

type MedioForm struct {
	SucursalID int64  `json:"sucursal_id"`
	Metodo     string `json:"metodo"`
	Nombre     string `json:"nombre"`
	CuentaID   int64  `json:"cuenta_id"`
	Activo     bool   `json:"activo"`
}

func (f *MedioForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SucursalID, reglas.Requerido).Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Metodo, reglas.Requerido, reglas.Opcion(models.MetodosDigitales...)).Label("método"),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(60)).Label("nombre"),
		rule.Field(&f.CuentaID, reglas.Requerido).Label("cuenta").Invalid(reglas.NoEsNumero),
	)
}

// Listado son los medios de las sucursales del usuario, con su cuenta.
func Listado(ctx context.Context, sucursales []models.Sucursal) ([]models.MedioCobro, error) {
	ids := make([]any, len(sucursales))
	for i, s := range sucursales {
		ids[i] = s.ID
	}
	if len(ids) == 0 {
		return nil, nil
	}

	return model.Query[models.MedioCobro]().With("cuenta").WhereIn("sucursal_id", ids).
		OrderBy("sucursal_id").OrderBy("metodo").OrderBy("nombre").Get(ctx)
}

// guardar valida el formulario y lo vuelca en el medio (nuevo o existente).
func guardar(r *web.Request, medio *models.MedioCobro) *web.Response {
	form, err := r.Validate[MedioForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(form.SucursalID) {
		return web.Invalid("sucursal_id", "Esa sucursal no es tuya.")
	}
	cuenta, err := bancos.Activa(r, form.CuentaID)
	switch {
	case err == bancos.ErrInactiva:
		return web.Invalid("cuenta_id", "Esa cuenta no existe o está desactivada.")
	case err != nil:
		return web.Fail(err)
	case cuenta.EsBoveda():
		return web.Invalid("cuenta_id", "Los cobros digitales no caen en una bóveda.")
	}
	repetido, err := model.Query[models.MedioCobro]().WhereEq("sucursal_id", form.SucursalID).
		WhereEq("nombre", strings.TrimSpace(form.Nombre)).WhereNe("id", medio.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if repetido {
		return web.Invalid("nombre", "Ya hay un medio de cobro con ese nombre en esta sucursal.")
	}

	medio.SucursalID, medio.Metodo, medio.CuentaID = form.SucursalID, form.Metodo, form.CuentaID
	medio.Nombre, medio.Activo = strings.TrimSpace(form.Nombre), form.Activo

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.MedioCobro, *web.Response) {
	var medio models.MedioCobro
	if err := auth.Authorize(r, models.Can("cuenta.create")); err != nil {
		return medio, web.Fail(err)
	}
	if fail := guardar(r, &medio); fail != nil {
		return medio, fail
	}

	if err := model.Create(r, &medio); err != nil {
		return medio, web.Fail(err)
	}

	return medio, nil
}

func Actualizar(r *web.Request) (models.MedioCobro, *web.Response) {
	if err := auth.Authorize(r, models.Can("cuenta.edit")); err != nil {
		return models.MedioCobro{}, web.Fail(err)
	}
	medio, fail := delUsuario(r)
	if fail != nil {
		return medio, fail
	}
	if fail := guardar(r, &medio); fail != nil {
		return medio, fail
	}

	if err := model.Save(r, &medio); err != nil {
		return medio, web.Fail(err)
	}

	return medio, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.delete")); err != nil {
		return web.Fail(err)
	}
	medio, fail := delUsuario(r)
	if fail != nil {
		return fail
	}

	if err := model.Delete(r, &medio); err != nil {
		return web.Fail(err)
	}

	return nil
}

func delUsuario(r *web.Request) (models.MedioCobro, *web.Response) {
	medio, err := model.FromRoute[models.MedioCobro](r, "medio")
	if err != nil {
		return medio, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(medio.SucursalID) {
		return medio, web.Abort(http.StatusNotFound)
	}

	return medio, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Medio de cobro registrado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Medio de cobro actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Medio de cobro eliminado")

	return web.Back()
}

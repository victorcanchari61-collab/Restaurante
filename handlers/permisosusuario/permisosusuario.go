// Package permisosusuario da y retira permisos sueltos a una persona, sin cambiarle el rol.
package permisosusuario

import (
	"context"
	"slices"
	"time"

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

type ConcederForm struct {
	Permisos []string   `json:"permisos"`
	Alcance  string     `json:"alcance"`
	ExpiraEn *time.Time `json:"expira_en"`
	Motivo   *string    `json:"motivo"`
}

func (f *ConcederForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Permisos, rule.Required.Message("Marca al menos un permiso."), rule.Max(100)).Label("permisos"),
		rule.Field(&f.Alcance, reglas.Requerido, reglas.Opcion(models.Alcances...)).Label("hasta cuándo"),
		rule.Field(&f.Motivo, reglas.MaxTexto(300)).Label("motivo"),
	)
}

func Store(r *web.Request) *web.Response {
	if _, fail := Conceder(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Permisos concedidos")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := Revocar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Permiso retirado")

	return web.Back()
}

func Conceder(r *web.Request) ([]models.PermisoUsuario, *web.Response) {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return nil, web.Fail(err)
	}

	usuario, err := model.FromRoute[models.User](r, "usuario")
	if err != nil {
		return nil, web.Fail(err)
	}

	form, err := r.Validate[ConcederForm]()
	if err != nil {
		return nil, web.Fail(err)
	}

	creados, fail := Otorgar(r, usuario, form.Permisos, form.Alcance, form.ExpiraEn, form.Motivo)
	if fail != nil {
		return nil, fail
	}

	return creados, nil
}

// Otorgar crea los permisos sueltos; también lo usa la aprobación de una solicitud.
func Otorgar(r *web.Request, usuario models.User, permisos []string, alcance string, expira *time.Time, motivo *string) ([]models.PermisoUsuario, *web.Response) {
	esSuper, err := usuario.HasRole(r, models.RoleSuperAdmin)
	if err != nil {
		return nil, web.Fail(err)
	}
	if esSuper {
		return nil, web.Invalid("permisos", "Un Super Admin ya tiene todos los permisos.")
	}

	if alcance == models.AlcanceTemporal {
		// "Hasta las 8" cuando ya son las 9 nacería vencido y la persona seguiría bloqueada sin saber por qué.
		if expira == nil || !expira.After(time.Now()) {
			return nil, web.Invalid("expira_en", "Elige una hora que todavía no llegue.")
		}
	} else {
		expira = nil
	}

	propios, err := models.CurrentUser(r).PermissionNames(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	for _, p := range permisos {
		if !models.PermisoValido(p) {
			return nil, web.Invalid("permisos", "El permiso "+p+" no existe.")
		}
		// Nadie reparte lo que no tiene.
		if !slices.Contains(propios, p) {
			return nil, web.Invalid("permisos", "No puedes dar "+models.DescribirPermiso(p)+" porque tú no lo tienes.")
		}
	}

	otorgante := models.CurrentUser(r).ID
	creados := make([]models.PermisoUsuario, 0, len(permisos))
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, p := range permisos {
			permiso := models.PermisoUsuario{
				UserID: usuario.ID, Permiso: p, Alcance: alcance, ExpiraEn: expira,
				OtorgadoPor: &otorgante, Motivo: motivo,
			}
			if err := model.Create(ctx, &permiso); err != nil {
				return err
			}
			creados = append(creados, permiso)
		}

		return nil
	})
	if err != nil {
		return nil, web.Fail(err)
	}

	return creados, nil
}

// Revocar no borra la fila: el historial de quién tuvo qué es lo que se consulta cuando algo sale mal.
func Revocar(r *web.Request) (models.PermisoUsuario, *web.Response) {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return models.PermisoUsuario{}, web.Fail(err)
	}

	permiso, err := model.FromRoute[models.PermisoUsuario](r, "permiso")
	if err != nil {
		return permiso, web.Fail(err)
	}

	if err := model.Update(r, &permiso, db.Values{"revocado": true}); err != nil {
		return permiso, web.Fail(err)
	}

	return permiso, nil
}

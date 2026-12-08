// Package horarios limita a qué hora del día un rol da cada permiso: "los meseros cambian
// el estado de las mesas solo hasta las 11 p. m.".
package horarios

import (
	"context"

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

type Horario struct {
	Permiso string  `json:"permiso"`
	Desde   *string `json:"desde"`
	Hasta   *string `json:"hasta"`
}

type HorariosForm struct {
	Horarios []Horario `json:"horarios"`
}

const hora = `^([01]\d|2[0-3]):[0-5]\d$`

func (f *HorariosForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Horarios, rule.Max(200)))
}

func (h *Horario) Rules() validation.Rules {
	return validation.For(h,
		rule.Field(&h.Permiso, reglas.Requerido).Label("permiso"),
		rule.Field(&h.Desde, reglas.Formato(hora, "La hora debe tener el formato HH:MM.")).Label("desde"),
		rule.Field(&h.Hasta, reglas.Formato(hora, "La hora debe tener el formato HH:MM.")).Label("hasta"),
	)
}

func Update(r *web.Request) *web.Response {
	if fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Horarios guardados")

	return web.Back()
}

// Guardar reemplaza los horarios del rol. Solo se le pone horario a lo que el rol ya tiene.
func Guardar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return web.Fail(err)
	}

	role, err := model.Query[models.Role]().With("permissions").Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}
	if role.Name == models.RoleSuperAdmin {
		return web.Invalid("horarios", "Super Admin puede todo a cualquier hora: no lleva horarios.")
	}

	form, err := r.Validate[HorariosForm]()
	if err != nil {
		return web.Fail(err)
	}

	ids := map[string]int64{}
	for _, p := range role.Permissions {
		ids[p.Name] = p.ID
	}
	for _, h := range form.Horarios {
		if _, ok := ids[h.Permiso]; !ok {
			return web.Invalid("horarios", "El rol no tiene "+models.DescribirPermiso(h.Permiso)+": dáselo primero en Por rol.")
		}
		if h.Desde == nil && h.Hasta == nil {
			return web.Invalid("horarios", "Indica desde o hasta qué hora vale.")
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		_, err := db.Table("permission_role").WhereEq("role_id", role.ID).
			Update(ctx, db.Values{"hora_desde": nil, "hora_hasta": nil})
		if err != nil {
			return err
		}

		for _, h := range form.Horarios {
			_, err := db.Table("permission_role").WhereEq("role_id", role.ID).WhereEq("permission_id", ids[h.Permiso]).
				Update(ctx, db.Values{"hora_desde": h.Desde, "hora_hasta": h.Hasta})
			if err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

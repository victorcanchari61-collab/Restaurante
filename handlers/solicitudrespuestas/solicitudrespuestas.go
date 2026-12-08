// Package solicitudrespuestas aprueba o rechaza una solicitud de permiso. Aprobarla crea el
// permiso suelto con el alcance que elige quien aprueba.
package solicitudrespuestas

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/permisosusuario"
	"app/models"
	"app/reglas"
)

type RespuestaForm struct {
	Aprobada  bool       `json:"aprobada"`
	Alcance   string     `json:"alcance"`
	ExpiraEn  *time.Time `json:"expira_en"`
	Respuesta *string    `json:"respuesta"`
}

func (f *RespuestaForm) Rules() validation.Rules {
	alcance := []validation.Rule{reglas.Opcion(models.Alcances...)}
	if f.Aprobada {
		alcance = append([]validation.Rule{reglas.Requerido}, alcance...)
	}

	return validation.For(f,
		rule.Field(&f.Alcance, alcance...).Label("hasta cuándo"),
		rule.Field(&f.Respuesta, reglas.MaxTexto(300)).Label("respuesta"),
	)
}

func Store(r *web.Request) *web.Response {
	solicitud, fail := Responder(r)
	if fail != nil {
		return fail
	}

	mensaje := "Solicitud rechazada"
	if solicitud.Estado == models.SolicitudAprobada {
		mensaje = "Solicitud aprobada"
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}

func Responder(r *web.Request) (models.SolicitudPermiso, *web.Response) {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return models.SolicitudPermiso{}, web.Fail(err)
	}

	solicitud, err := model.FromRoute[models.SolicitudPermiso](r, "solicitud")
	if err != nil {
		return solicitud, web.Fail(err)
	}
	// Dos administradores con la bandeja abierta: el segundo no debe conceder algo ya resuelto.
	if solicitud.Estado != models.SolicitudPendiente {
		return solicitud, web.Invalid("solicitud", "Esa solicitud ya fue resuelta.")
	}

	form, err := r.Validate[RespuestaForm]()
	if err != nil {
		return solicitud, web.Fail(err)
	}

	cambios := db.Values{
		"estado":       models.SolicitudRechazada,
		"resuelta_por": models.CurrentUser(r).ID,
		"resuelta_en":  time.Now(),
		"respuesta":    form.Respuesta,
	}

	if form.Aprobada {
		usuario, err := model.Find[models.User](r, solicitud.UserID)
		if err != nil {
			return solicitud, web.Fail(err)
		}

		// El motivo lo escribió quien pidió: el permiso dice para qué era sin abrir la solicitud.
		creados, fail := permisosusuario.Otorgar(r, usuario, []string{solicitud.Permiso}, form.Alcance, form.ExpiraEn, solicitud.Motivo)
		if fail != nil {
			return solicitud, fail
		}
		cambios["estado"] = models.SolicitudAprobada
		cambios["permiso_usuario_id"] = creados[0].ID
	}

	if err := model.Update(r, &solicitud, cambios); err != nil {
		return solicitud, web.Fail(err)
	}

	return solicitud, nil
}

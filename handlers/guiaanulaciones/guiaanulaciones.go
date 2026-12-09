// Package guiaanulaciones anula en el sistema una guía que SUNAT no aceptó (pendiente, con error de
// envío o rechazada). La GRE no tiene comunicación de baja por servicio web: una guía aceptada solo
// se da de baja en SUNAT Operaciones en Línea, y aquí no se toca.
package guiaanulaciones

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/guias"
	"app/models"
	"app/reglas"
)

type AnulacionForm struct {
	Motivo *string `json:"motivo"`
}

func (f *AnulacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.MaxTexto(150)).Label("motivo"),
	)
}

// Anular lo comparten la web y la API.
func Anular(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.anular")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := guias.DelOrigen(r)
	if fail != nil {
		return g, fail
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return g, web.Fail(err)
	}

	switch g.Estado {
	case models.GuiaBorrador:
		return g, web.Invalid("guia", "Un borrador no se anula: elimínalo.")
	case models.GuiaEnviando, models.GuiaEnviada:
		return g, web.Invalid("guia", "SUNAT aún no responde por esta guía: consulta su estado antes de anularla.")
	case models.GuiaAceptada, models.GuiaObservada:
		return g, web.Invalid("guia", "SUNAT ya aceptó la guía "+g.Documento()+": no se anula desde el sistema. "+
			"Si el traslado no empezó, dala de baja en SUNAT Operaciones en Línea.")
	case models.GuiaAnulada:
		return g, web.Invalid("guia", "La guía ya está anulada.")
	}

	anulada, err := model.Query[models.Guia]().WhereEq("id", g.ID).WhereEq("estado", g.Estado).Update(r, db.Values{
		"estado": models.GuiaAnulada, "anulada_en": time.Now(), "motivo_anulacion": activos.Limpio(form.Motivo),
		"updated_at": time.Now(),
	})
	if err != nil {
		return g, web.Fail(err)
	}
	if anulada == 0 {
		return g, web.Invalid("guia", "La guía cambió mientras tanto: vuelve a intentarlo.")
	}
	g.Estado = models.GuiaAnulada

	return g, nil
}

func Store(r *web.Request) *web.Response {
	g, fail := Anular(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Guía "+g.Documento()+" anulada")

	return web.Back()
}

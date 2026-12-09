// Package credencialesgre guarda las credenciales de la API REST de SUNAT con que se envían las guías
// de remisión: el client_id y el client_secret de la aplicación registrada en SUNAT Operaciones en
// Línea (el usuario y la clave SOL son los de la facturación).
package credencialesgre

import (
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
	"app/reglas"
)

type CredencialesForm struct {
	ClientID string `json:"gre_client_id"`
	// Vacío conserva el guardado.
	ClientSecret *string `json:"gre_client_secret"`
}

func (f *CredencialesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ClientID, reglas.Requerido, reglas.MaxTexto(100)).Label("client_id"),
		rule.Field(&f.ClientSecret, reglas.MaxTexto(200)).Label("client_secret"),
	)
}

// Guardar lo comparten la web y la API; la empresa debe estar configurada antes.
func Guardar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	form, err := r.Validate[CredencialesForm]()
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}
	if emisor == nil {
		return models.Emisor{}, web.Invalid("gre_client_id", "Primero guarda los datos de la empresa.")
	}

	valores := db.Values{"gre_client_id": form.ClientID}
	if form.ClientSecret != nil && *form.ClientSecret != "" {
		valores["gre_client_secret"] = crypt.NewEncrypted(*form.ClientSecret)
	} else if emisor.GreClientSecret == nil {
		return *emisor, web.Invalid("gre_client_secret", "Escribe el client_secret.")
	}
	if err := model.Update(r, emisor, valores); err != nil {
		return *emisor, web.Fail(err)
	}

	return *emisor, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Credenciales de guías guardadas")

	return web.Back()
}

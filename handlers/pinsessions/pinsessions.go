package pinsessions

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type PinLogin struct {
	Pin string `json:"pin"`
}

func (f *PinLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Pin, reglas.Requerido, reglas.Formato(`^[0-9]{4}$`, "El PIN debe tener 4 dígitos.")).Label("PIN"),
	)
}

// Un PIN tiene solo 10.000 combinaciones: el límite va por IP, no por usuario.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[PinLogin]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "pin-login:" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("pin", "Demasiados intentos. Vuelve a intentarlo en un minuto."))
		}

		return web.Fail(err)
	}

	user, err := models.FindByPin(r, form.Pin)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("pin", "PIN incorrecto.")
	}

	_ = rate.Clear(r, key)

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

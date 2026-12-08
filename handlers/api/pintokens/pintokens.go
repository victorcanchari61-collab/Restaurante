package pintokens

import (
	"errors"

	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api/tokens"
	"app/models"
	"app/reglas"
)

type PinLogin struct {
	Pin        string `json:"pin"`
	DeviceName string `json:"device_name"`
}

func (f *PinLogin) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Pin, reglas.Requerido, reglas.Formato(`^[0-9]{4}$`, "El PIN debe tener 4 dígitos.")).Label("PIN"),
		rule.Field(&f.DeviceName, reglas.Requerido, reglas.MaxTexto(255)).Label("nombre del dispositivo"),
	)
}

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

	return tokens.Issue(r, user, form.DeviceName)
}

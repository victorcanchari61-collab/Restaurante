package tokens

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type Login struct {
	Email      string `json:"email" transform:"lowercase"`
	Password   string `json:"password"`
	DeviceName string `json:"device_name"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, reglas.Requerido, reglas.Email).Label("correo electrónico"),
		rule.Field(&f.Password, reglas.Requerido).Label("contraseña"),
		rule.Field(&f.DeviceName, reglas.Requerido, reglas.MaxTexto(255)).Label("nombre del dispositivo"),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "api-login:" + strings.ToLower(form.Email) + "|" + r.IP()

	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Demasiados intentos. Vuelve a intentarlo en un minuto."))
		}

		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		_ = rate.Hit(r, key, limit)

		return web.Invalid("email", "Las credenciales no son correctas.")
	}

	_ = rate.Clear(r, key)

	return Issue(r, user, form.DeviceName)
}

// Entrega el token junto con el usuario y sus permisos, para que la app arme su menú sin otra petición.
func Issue(r *web.Request, user *models.User, deviceName string) *web.Response {
	token, err := models.IssueToken(r, user, deviceName)
	if err != nil {
		return web.Fail(err)
	}

	permissions, err := user.PermissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"token":       token,
		"token_type":  "Bearer",
		"user":        user,
		"permissions": permissions,
	}).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	_, err := model.Query[models.ApiToken]().WhereEq("token_hash", models.HashToken(r.BearerToken())).Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}

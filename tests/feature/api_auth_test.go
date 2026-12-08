package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func apiLogin(t *testing.T, client *laraveltest.Client, email string) string {
	t.Helper()
	var token string

	client.PostJSON("/api/login", map[string]any{"email": email, "password": "password", "device_name": "test"}).
		AssertCreated().
		AssertJSONPath("token_type", "Bearer").
		AssertJSONPath("user.email", email).
		AssertJSONMissingPath("user.password").
		AssertJSONPathWhere("token", func(tok string) bool { token = tok; return tok != "" })

	return token
}

func TestTheAPIRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/me").AssertUnauthorized()
	client.WithToken("token-invalido").GetJSON("/api/me").AssertUnauthorized()
}

func TestTheAPIIssuesAndRevokesTokens(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	token := apiLogin(t, client, user.Email)

	client.WithToken(token).GetJSON("/api/me").
		AssertOK().
		AssertJSONPath("user.id", user.ID).
		AssertJSONCount("permissions", 0)

	client.WithToken(token).PostJSON("/api/logout", nil).AssertNoContent()
	client.WithToken(token).GetJSON("/api/me").AssertUnauthorized()
}

func TestTheAPIRejectsWrongCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "mala", "device_name": "test"}).
		AssertUnprocessable().
		AssertInvalid("email")

	client.PostJSON("/api/login", map[string]any{"email": user.Email, "password": "password"}).
		AssertInvalid("device_name")
}

func TestDeactivatedUsersLoseAPIAccess(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	token := apiLogin(t, client, user.Email)

	user.Activo = false
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).GetJSON("/api/me").AssertUnauthorized()
}

func TestOperatorsGetATokenWithTheirPin(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	hash := models.HashPin(client.Context(), "2468")
	user.PinHash = &hash
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.PostJSON("/api/login/pin", map[string]any{"pin": "2468", "device_name": "caja-01"}).
		AssertCreated().
		AssertJSONPath("user.id", user.ID)

	client.PostJSON("/api/login/pin", map[string]any{"pin": "1111", "device_name": "caja-01"}).
		AssertInvalid("pin")
}

func TestValidationMessagesAreInSpanish(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.create")

	client.PostJSON("/api/login", map[string]any{"email": "x"}).
		AssertInvalidMessage("email", "El campo correo electrónico debe ser un correo electrónico válido.").
		AssertInvalidMessage("password", "El campo contraseña es obligatorio.")

	client.ActingAs(&admin).PostJSON("/api/sucursales", map[string]any{"impuesto": "abc"}).
		AssertInvalidMessage("direccion", "El campo dirección es obligatorio.").
		AssertInvalidMessage("impuesto", "El campo impuesto debe ser un número.")

	client.ActingAs(&mesero).GetJSON("/api/sucursales").
		AssertForbidden().
		AssertJSONPath("message", "Tu rol no te deja entrar a Sucursales. Puedes solicitar el permiso.")
}

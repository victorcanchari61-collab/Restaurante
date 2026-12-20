package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestCerrarSesionDesdeUnaPestanaViejaFuncionaSinTokenCSRF(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	vieja := client.WithHeader("Sec-Fetch-Site", "cross-site")
	vieja.Put("/sucursal-activa", nil).AssertStatus(419)
	vieja.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestInactiveUsersCannotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Inactivo))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestTheDashboardSharesThePermissions(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, "Admin", "sucursal.list")

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("auth.permissions", []string{"sucursal.list"})
}

func TestEnInicioSePideUnPermisoQueFalta(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, "Cajero", "caja.list")
	web := client.ActingAs(&user).From("/dashboard")

	web.Post("/solicitudes-permiso", url.Values{"permiso": {"stock.list"}}).AssertRedirect("/dashboard")
	web.Get("/dashboard").AssertOK().
		AssertInertia("Dashboard").
		AssertProp("roles", []string{"Cajero"})
	// El modal de permisos muestra lo que tiene y lo que ya pidió, para no pedirlo dos veces.
	web.GetJSON("/solicitudes-permiso/create").AssertOK().
		AssertJSONPath("tiene.0", "caja.list").
		AssertJSONPath("pedidos.0", "stock.list")
}

func TestLasVistasDelDashboardSonParaQuienVeReportes(t *testing.T) {
	client := tests.New(t)
	gerente := userWithRole(t, client, "Gerente", "reporte.list")
	cajero := userWithRole(t, client, "Cajero", "caja.list")

	client.ActingAs(&gerente).Get("/dashboard").AssertOK().AssertInertia("Dashboard")
	client.ActingAs(&cajero).Get("/dashboard").AssertOK().AssertProp("tablero", nil)
	client.ActingAs(&cajero).Get("/dashboard/ventas").AssertForbidden()
	client.ActingAs(&gerente).Get("/dashboard/otra").AssertNotFound()
}

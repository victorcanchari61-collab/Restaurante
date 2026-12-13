package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func TestLogoDeLaEmpresa(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config")
	cajero := userWithRole(t, client, models.RoleCajero, "caja.list")
	web := client.ActingAs(&admin).From("/facturacion")

	web.Upload("/facturacion/logo", nil, webtest.FakeImage("archivo", "logo.png", 300, 120)).
		AssertInvalid("archivo")

	facturacionBeta(t, client, admin, 0)
	client.ActingAs(&cajero).Upload("/api/facturacion/logo", nil, webtest.FakeImage("archivo", "logo.png", 300, 120)).
		AssertForbidden()
	web.Upload("/facturacion/logo", nil, webtest.FakeFile("archivo", "logo.png", 20)).AssertInvalid("archivo")
	web.Upload("/facturacion/logo", nil, webtest.FakeImage("archivo", "logo.png", 300, 120)).
		AssertRedirect("/facturacion")

	emisor, err := model.Query[models.Emisor]().First(client.Context())
	if err != nil || emisor.Logo == nil || !strings.HasPrefix(*emisor.Logo, "data:image/png;base64,") {
		t.Fatalf("logo guardado = %v %v", emisor.Logo, err)
	}
	web.Get("/facturacion").AssertOK().AssertInertia("Facturacion/Index")
	api := client.ActingAs(&admin)
	api.GetJSON("/api/facturacion").AssertOK().AssertJSONPath("logo", *emisor.Logo)

	api.DeleteJSON("/api/facturacion/logo").AssertNoContent()
	api.GetJSON("/api/facturacion").AssertOK().AssertJSONPath("logo", nil)
	api.Upload("/api/facturacion/logo", nil, webtest.FakeImage("archivo", "logo.png", 80, 80)).AssertCreated()
}

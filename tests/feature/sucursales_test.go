package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func validSucursal() url.Values {
	return url.Values{
		"nombre":    {"Sede Miraflores"},
		"direccion": {"Av. Larco 123"},
		"telefono":  {"01 4445555"},
		"impuesto":  {"18.00"},
		"activo":    {"true"},
	}
}

func TestUsersWithoutPermissionCannotManageSucursales(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&mesero).Get("/sucursales").AssertForbidden()
	client.ActingAs(&mesero).Post("/sucursales", validSucursal()).AssertForbidden()
	client.ActingAs(&mesero).Delete("/sucursales/" + itoa(sucursal.ID)).AssertForbidden()
	client.AssertDatabaseHas("sucursales", db.Values{"id": sucursal.ID})
}

func TestSucursalesAreListed(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.list")
	client.Create(factories.Sucursal, func(s *models.Sucursal) { s.Nombre = "Sede Centro" })

	client.ActingAs(&admin).Get("/sucursales").
		AssertOK().
		AssertInertia("Sucursales/Index").
		AssertSee("Sede Centro")
}

func TestSucursalesAreValidated(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.create")

	client.ActingAs(&admin).Post("/sucursales", url.Values{"impuesto": {"150"}}).
		AssertInvalid("nombre", "direccion", "impuesto")
	client.AssertDatabaseCount("sucursales", 0)
}

func TestSucursalesCanBeCreated(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.create")

	client.ActingAs(&admin).Post("/sucursales", validSucursal()).AssertRedirect("/sucursales")
	client.AssertDatabaseHas("sucursales", db.Values{"nombre": "Sede Miraflores", "activo": true})
}

func TestSucursalesCanBeUpdatedWithJSON(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.edit")
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&admin).PutJSON("/sucursales/"+itoa(sucursal.ID), map[string]any{
		"nombre":    "Sede Surco",
		"direccion": "Av. Primavera 456",
		"telefono":  nil,
		"impuesto":  "10.50",
		"activo":    false,
	}).AssertValid()

	client.AssertDatabaseHas("sucursales", db.Values{"id": sucursal.ID, "nombre": "Sede Surco", "impuesto": "10.50", "activo": false})
}

func TestSucursalesCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "sucursal.delete")
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&admin).Delete("/sucursales/" + itoa(sucursal.ID)).AssertRedirect("/sucursales")
	client.AssertDatabaseMissing("sucursales", db.Values{"id": sucursal.ID})
}

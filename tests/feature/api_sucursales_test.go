package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAPISucursalesRequirePermission(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)

	client.ActingAs(&mesero).GetJSON("/api/sucursales").AssertForbidden()
}

func TestAPISucursalesCRUD(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"sucursal.list", "sucursal.create", "sucursal.edit", "sucursal.delete")
	api := client.ActingAs(&admin)
	existente := client.Create(factories.Sucursal, func(s *models.Sucursal) { s.Nombre = "Sede Centro" })

	api.GetJSON("/api/sucursales").
		AssertOK().
		AssertJSONPath("data.0.nombre", "Sede Centro")

	api.GetJSON("/api/sucursales/"+itoa(existente.ID)).AssertOK().AssertJSONPath("data.id", existente.ID)

	api.PostJSON("/api/sucursales", map[string]any{"impuesto": "150"}).
		AssertUnprocessable().
		AssertInvalid("nombre", "direccion", "impuesto")

	api.PostJSON("/api/sucursales", map[string]any{
		"nombre": "Sede Norte", "direccion": "Av. Túpac Amaru 100", "impuesto": "18.00", "activo": true,
	}).AssertCreated().AssertJSONPath("data.nombre", "Sede Norte")
	client.AssertDatabaseHas("sucursales", db.Values{"nombre": "Sede Norte"})

	api.PutJSON("/api/sucursales/"+itoa(existente.ID), map[string]any{
		"nombre": "Sede Centro 2", "direccion": "Jr. de la Unión 1", "impuesto": "10.00", "activo": false,
	}).AssertOK().AssertJSONPath("data.nombre", "Sede Centro 2")

	api.DeleteJSON("/api/sucursales/" + itoa(existente.ID)).AssertNoContent()
	client.AssertDatabaseMissing("sucursales", db.Values{"id": existente.ID})
}

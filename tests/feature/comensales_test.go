package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMesaConNinosYPlatosPorComensal(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "4")
	papa := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Niños").ID, "Salchipapa")
	api := client.ActingAs(&mesero).From("/pos")

	api.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2, "ninos": 3}).
		AssertInvalidMessage("ninos", "El campo niños no debe ser mayor que 2.")

	// Una mesa de 4 con 6 personas: dos sillas extra para los niños.
	api.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 6, "ninos": 2}).
		AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "personas": 6, "ninos": 2})
	envios := "/pedidos/" + itoa(pedido.ID) + "/envios"

	api.PostJSON(envios, map[string]any{"items": []map[string]any{{"producto_id": papa.ID, "cantidad": 1, "comensal": 7}}}).
		AssertInvalidMessage("items.0.comensal", "Ese comensal no está en la mesa.")
	api.PostJSON(envios, map[string]any{"items": []map[string]any{
		{"producto_id": papa.ID, "cantidad": 1, "comensal": 6},
		{"producto_id": papa.ID, "cantidad": 1},
	}}).AssertRedirect("/pedidos/" + itoa(pedido.ID))
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": pedido.ID, "comensal": 6})
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": pedido.ID, "comensal": nil})

	comensales := "/pedidos/" + itoa(pedido.ID) + "/comensales"
	api.PutJSON(comensales, map[string]any{"personas": 5, "ninos": 1}).
		AssertInvalidMessage("personas", "El comensal 6 ya tiene platos: no puedes bajar de 6 personas.")
	api.PutJSON(comensales, map[string]any{"personas": 7, "ninos": 3}).AssertRedirect("/pos")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "personas": 7, "ninos": 3})

	api.PutJSON("/api"+comensales, map[string]any{"personas": 8, "ninos": 3}).
		AssertOK().
		AssertJSONPath("data.personas", 8)
}

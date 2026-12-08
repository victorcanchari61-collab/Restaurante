package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMesasJuntasSiguenALaPrincipal(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "mesa.estado", "pedido.list", "pedido.create")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Primer piso")
	principal := crearMesa(t, client, area.ID, "1")
	dos := crearMesa(t, client, area.ID, "2")
	tres := crearMesa(t, client, area.ID, "3")
	otraArea := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Terraza").ID, "9")
	api := client.ActingAs(&mesero).From("/pos")
	juntas := "/mesas/" + itoa(principal.ID) + "/juntas"

	api.PostJSON(juntas, map[string]any{"mesas": []int64{principal.ID}}).
		AssertInvalidMessage("mesas", "No puedes juntar una mesa consigo misma.")
	api.PostJSON(juntas, map[string]any{"mesas": []int64{otraArea.ID}}).
		AssertInvalidMessage("mesas", "Solo puedes juntar mesas de la misma área.")

	api.PostJSON(juntas, map[string]any{"mesas": []int64{dos.ID, tres.ID}}).AssertRedirect("/pos")
	client.AssertDatabaseHas("mesas", db.Values{"id": dos.ID, "unida_a": principal.ID})
	client.AssertDatabaseHas("mesas", db.Values{"id": tres.ID, "unida_a": principal.ID})

	// Una mesa unida se atiende desde la principal.
	api.PostJSON("/mesas/"+itoa(dos.ID)+"/pedidos", map[string]any{"personas": 2}).
		AssertInvalidMessage("mesa", "Esta mesa está unida a otra: atiéndela desde la mesa principal.")
	api.PostJSON(juntas, map[string]any{"mesas": []int64{dos.ID}}).
		AssertInvalidMessage("mesas", "La mesa 2 no está libre.")

	api.PostJSON("/mesas/"+itoa(principal.ID)+"/pedidos", map[string]any{"personas": 10}).AssertRedirectContains("/pedidos/")
	client.AssertDatabaseHas("mesas", db.Values{"id": tres.ID, "estado": "ocupada"})

	// Separar una unida la deja libre y sola; las demás siguen juntas.
	api.Delete("/mesas/" + itoa(tres.ID) + "/juntas").AssertRedirect("/pos")
	client.AssertDatabaseHas("mesas", db.Values{"id": tres.ID, "estado": "libre", "unida_a": nil})
	client.AssertDatabaseHas("mesas", db.Values{"id": dos.ID, "estado": "ocupada", "unida_a": principal.ID})

	// Al liberarse la principal el grupo se deshace.
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", principal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.Delete("/pedidos/" + itoa(pedido.ID)).AssertRedirectContains("/pedidos")
	client.AssertDatabaseHas("mesas", db.Values{"id": dos.ID, "estado": "libre", "unida_a": nil})

	api.Delete(juntas).AssertInvalidMessage("mesa", "Esta mesa no está junta con otra.")
}

func TestAPIDeMesasJuntas(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "mesa.estado")
	sucursal := client.Create(factories.Sucursal)
	area := crearArea(t, client, sucursal.ID, "Salón")
	principal := crearMesa(t, client, area.ID, "1")
	dos := crearMesa(t, client, area.ID, "2")
	api := client.ActingAs(&mesero)

	api.PostJSON("/api/mesas/"+itoa(principal.ID)+"/juntas", map[string]any{"mesas": []int64{dos.ID}}).
		AssertOK().
		AssertJSONPath("data.0.id", principal.ID).
		AssertJSONPath("data.1.unida_a", principal.ID)

	api.DeleteJSON("/api/mesas/" + itoa(principal.ID) + "/juntas").AssertNoContent()
	client.AssertDatabaseHas("mesas", db.Values{"id": dos.ID, "unida_a": nil})
}

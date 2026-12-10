package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCocinaPreparaYElMozoEntrega(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	cocinero := userWithRole(t, client, models.RoleCocinero, "cocina.list", "cocina.preparar")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "7")
	parrilla := crearEstacion(t, client, sucursal.ID, "Parrilla")
	anticucho := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Entradas").ID, "Anticucho")
	if err := model.Update(client.Context(), &anticucho, db.Values{"estacion_id": parrilla.ID}); err != nil {
		t.Fatal(err)
	}

	salon := client.ActingAs(&mesero)
	salon.PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertCreated()
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salon.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": anticucho.ID, "cantidad": 2, "nota": "bien cocido"}},
	}).AssertCreated()
	item, err := model.Query[models.PedidoItem]().WhereEq("pedido_id", pedido.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	cocina := client.ActingAs(&cocinero)
	cocina.Get("/cocina").AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/cocina")
	cocina.Get("/sucursales/" + itoa(sucursal.ID) + "/cocina").AssertOK().AssertInertia("Cocina/Index").AssertSee("Anticucho")
	cocina.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/cocina").AssertOK().
		AssertJSONPath("data.0.nombre", "Anticucho").
		AssertJSONPath("data.0.pedido.mesa.numero", "7")

	estado := func(estado string) map[string]any { return map[string]any{"items": []int64{item.ID}, "estado": estado} }

	// El mozo no cocina, y el cocinero no entrega.
	salon.PutJSON("/api/pedido-items/estado", estado("listo")).AssertForbidden()
	cocina.PutJSON("/api/pedido-items/estado", estado("entregado")).AssertForbidden()

	cocina.PutJSON("/api/pedido-items/estado", estado("preparando")).AssertOK().
		AssertJSONPath("data.0.estado", "preparando")
	cocina.PutJSON("/api/pedido-items/estado", estado("listo")).AssertOK()
	client.AssertDatabaseHas("pedido_items", db.Values{"id": item.ID, "estado": "listo"})

	// Lo que ya cambió en otra pantalla no se vuelve a mover.
	cocina.PutJSON("/api/pedido-items/estado", estado("listo")).
		AssertInvalidMessage("items", "Esos platos ya cambiaron; la pantalla se actualizó.")

	salon.PutJSON("/api/pedido-items/estado", estado("entregado")).AssertOK()
	client.AssertDatabaseHas("pedido_items", db.Values{"id": item.ID, "estado": "entregado"})
	cocina.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/cocina").AssertOK().AssertJSONCount("data", 0)

	cocina.PutJSON("/api/pedido-items/estado", map[string]any{"items": []int64{item.ID}, "estado": "volando"}).
		AssertInvalid("estado")
}

func TestCocinaSoloVeSuSucursal(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	cocinero := userWithRole(t, client, models.RoleCocinero, "cocina.list", "cocina.preparar")
	asignarSucursal(t, client, &cocinero, sucursal.ID)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	mesa := crearMesa(t, client, crearArea(t, client, otra.ID, "Terraza").ID, "1")
	ceviche := crearProducto(t, client, crearCategoria(t, client, otra.ID, "Fondos").ID, "Ceviche")

	salon := client.ActingAs(&mesero)
	salon.PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 1}).AssertCreated()
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salon.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": ceviche.ID, "cantidad": 1}},
	}).AssertCreated()
	item, err := model.Query[models.PedidoItem]().WhereEq("pedido_id", pedido.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	cocina := client.ActingAs(&cocinero)
	cocina.GetJSON("/api/sucursales/" + itoa(otra.ID) + "/cocina").AssertNotFound()
	cocina.PutJSON("/api/pedido-items/estado", map[string]any{"items": []int64{item.ID}, "estado": "listo"}).
		AssertInvalid("items")
}

package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestMeseroAtiendeUnaMesaDeInicioAFin(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Primer piso").ID, "4")
	cocina := crearEstacion(t, client, sucursal.ID, "Cocina caliente")
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	lomo := crearProducto(t, client, fondos.ID, "Lomo saltado")
	if err := model.Update(client.Context(), &lomo, db.Values{"estacion_id": cocina.ID, "precio": "38.50"}); err != nil {
		t.Fatal(err)
	}
	gaseosa := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Bebidas").ID, "Inca Kola")
	api := client.ActingAs(&mesero)

	api.Get("/pos").AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/pedidos")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/pedidos").AssertOK().AssertInertia("Pedidos/Index")

	api.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 3}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": "ocupada"})

	// Abrir otra vez la misma mesa lleva al mismo pedido.
	api.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirect("/pedidos/" + itoa(pedido.ID))
	client.AssertDatabaseCount("pedidos", 1)

	api.Get("/pedidos/" + itoa(pedido.ID)).AssertOK().AssertInertia("Pedidos/Show").AssertSee("Lomo saltado")

	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{"items": []any{}}).AssertInvalid("items")
	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": 9999, "cantidad": 1}},
	}).AssertInvalidMessage("items.0.producto_id", "Este producto ya no está a la venta.")

	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{
			{"producto_id": lomo.ID, "cantidad": 2, "nota": "uno sin cebolla"},
			{"producto_id": gaseosa.ID, "cantidad": 1},
		},
	}).AssertRedirect("/pedidos/" + itoa(pedido.ID))
	client.AssertDatabaseHas("pedido_items", db.Values{
		"pedido_id": pedido.ID, "nombre": "Lomo saltado", "precio": "38.50", "cantidad": 2,
		"estacion_id": cocina.ID, "ronda": 1, "estado": "enviado", "nota": "uno sin cebolla",
	})
	client.AssertDatabaseHas("pedido_items", db.Values{"pedido_id": pedido.ID, "nombre": "Inca Kola", "estacion_id": nil})

	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": gaseosa.ID, "cantidad": 1}},
	}).AssertRedirect("/pedidos/" + itoa(pedido.ID))
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "rondas": 2, "total": "127.00", "estado": "abierto"})

	api.Delete("/pedidos/"+itoa(pedido.ID)).
		AssertInvalidMessage("pedido", "Solo se puede cancelar un pedido sin platos enviados.")

	api.Post("/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/pedidos")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": "por_cobrar"})
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": "por_cobrar"})

	api.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": gaseosa.ID, "cantidad": 1}},
	}).AssertInvalidMessage("items", "El pedido ya no recibe platos.")
}

func TestMesaSinPlatosSeLibera(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.create", "pedido.cuenta")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Terraza").ID, "1")
	api := client.ActingAs(&mesero)

	api.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	api.Post("/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertInvalidMessage("pedido", "El pedido aún no tiene platos.")
	api.Delete("/pedidos/" + itoa(pedido.ID)).AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/pedidos")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": "anulado"})
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": "libre"})
}

func TestPedidosDeOtraSucursalNoSeVen(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	propia := client.Create(factories.Sucursal)
	ajena := client.Create(factories.Sucursal)
	asignarSucursal(t, client, &mesero, propia.ID)
	mesaAjena := crearMesa(t, client, crearArea(t, client, ajena.ID, "Salón").ID, "1")

	client.ActingAs(&mesero).Get("/pos").AssertRedirect("/sucursales/" + itoa(propia.ID) + "/pedidos")
	client.ActingAs(&mesero).PostJSON("/mesas/"+itoa(mesaAjena.ID)+"/pedidos", map[string]any{"personas": 2}).AssertNotFound()
	client.AssertDatabaseCount("pedidos", 0)
}

func TestCocineroNoTomaPedidos(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero)
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")

	client.ActingAs(&cocinero).Get("/pos").AssertForbidden()
	client.ActingAs(&cocinero).PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertForbidden()
}

func TestElegirSucursalActiva(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "pedido.list")
	client.Create(factories.Sucursal, func(s *models.Sucursal) { s.Nombre = "A Centro" })
	norte := client.Create(factories.Sucursal, func(s *models.Sucursal) { s.Nombre = "B Norte" })
	api := client.ActingAs(&admin)

	api.Put("/sucursal-activa", nil).AssertInvalid("sucursal_id")
	api.From("/dashboard").PutJSON("/sucursal-activa", map[string]any{"sucursal_id": norte.ID}).AssertRedirect("/dashboard")
	api.Get("/pos").AssertRedirect("/sucursales/" + itoa(norte.ID) + "/pedidos")
}

func TestAPIDelMesero(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "7")
	ceviche := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Entradas").ID, "Ceviche")
	api := client.ActingAs(&mesero)

	api.PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 4}).
		AssertCreated().
		AssertJSONPath("data.personas", 4)
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 4}).
		AssertOK().
		AssertJSONPath("data.id", pedido.ID)

	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/pedidos").AssertOK().AssertJSONPath("data.0.id", pedido.ID)

	api.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{
		"items": []map[string]any{{"producto_id": ceviche.ID, "cantidad": 2}},
	}).AssertCreated().
		AssertJSONPath("data.total", "50.00").
		AssertJSONPath("data.items.0.nombre", "Ceviche")

	api.GetJSON("/api/pedidos/"+itoa(pedido.ID)).AssertOK().AssertJSONPath("data.rondas", 1)
	api.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertOK().AssertJSONPath("data.estado", "por_cobrar")
}

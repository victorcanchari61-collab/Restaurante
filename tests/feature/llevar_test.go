package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPedidoParaLlevarYDeliveryHastaCobrarlo(t *testing.T) {
	client := tests.New(t)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	cajero := userWithRole(t, client, models.RoleCajero, "caja.list", "caja.abrir", "pedido.cobrar", "venta.list")
	sucursal := client.Create(factories.Sucursal)
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	llevar := "/sucursales/" + itoa(sucursal.ID) + "/llevar"

	salon := client.ActingAs(&mozo).From(llevar)
	salon.Get("/llevar").AssertRedirect(llevar)
	salon.Get(llevar).AssertOK().AssertInertia("Llevar/Index")

	salon.PostJSON("/api"+llevar, map[string]any{"tipo": "delivery", "cliente_nombre": "Ana"}).
		AssertUnprocessable().AssertInvalid("telefono", "direccion")
	salon.PostJSON("/api"+llevar, map[string]any{"tipo": "mesa", "cliente_nombre": "Ana"}).AssertInvalid("tipo")

	salon.PostJSON("/api"+llevar, map[string]any{
		"tipo": "delivery", "cliente_nombre": " Ana Torres ", "telefono": "987654321", "direccion": "Av. Larco 345",
	}).AssertCreated().AssertJSONPath("data.cliente_nombre", "Ana Torres").AssertJSONPath("data.mesa_id", nil)
	// Quien pide delivery queda como cliente; si vuelve a pedir, se reconoce por su teléfono.
	client.AssertDatabaseHas("clientes", db.Values{"nombre": "Ana Torres", "telefono": "987654321", "direccion": "Av. Larco 345"})
	ana, err := model.Query[models.Cliente]().WhereEq("telefono", "987654321").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salon.PostJSON("/api"+llevar, map[string]any{
		"tipo": "delivery", "cliente_nombre": "Ana", "telefono": "987654321", "direccion": "Jr. Cusco 12",
	}).AssertCreated().AssertJSONPath("data.cliente_id", ana.ID)
	client.AssertDatabaseHas("clientes", db.Values{"id": ana.ID, "direccion": "Jr. Cusco 12"})
	if n, _ := model.Query[models.Cliente]().WhereEq("telefono", "987654321").Count(client.Context()); n != 1 {
		t.Fatalf("clientes con ese teléfono: %d", n)
	}

	salon.PostJSON(llevar, map[string]any{"tipo": "llevar", "cliente_nombre": "Luis"}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("cliente_nombre", "Luis").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "tipo": "llevar", "direccion": nil, "mesa_id": nil})
	salon.GetJSON("/api"+llevar).AssertOK().AssertJSONCount("data", 3)

	ruta := "/pedidos/" + itoa(pedido.ID)
	salon.Get(ruta).AssertOK().AssertInertia("Pedidos/Show")
	salon.PostJSON(ruta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 1}}}).
		AssertRedirect(ruta)
	salon.PostJSON(ruta+"/cuenta", nil).AssertRedirect(llevar)

	caja := client.ActingAs(&cajero).From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"}).AssertRedirect("/caja")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "yape", "monto": "25"}}}).
		AssertRedirect("/caja")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": models.PedidoPagado})

	// Ya cobrado, sale de la lista de en curso y entra al historial.
	salon.GetJSON("/api"+llevar).AssertOK().AssertJSONCount("data", 2)
	caja.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/ventas?tipo=llevar").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.cliente_nombre", "Luis").
		AssertJSONPath("resumen.pedidos", 1).
		AssertJSONPath("resumen.vendido", "25.00").
		AssertJSONPath("resumen.por_metodo.yape", "25.00")
}

func TestHistorialDeVentasFiltraYNecesitaPermiso(t *testing.T) {
	client := tests.New(t)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	admin := userWithRole(t, client, models.RoleAdmin, "venta.list")
	sucursal := client.Create(factories.Sucursal)
	ventas := "/sucursales/" + itoa(sucursal.ID) + "/ventas"

	client.ActingAs(&mozo).GetJSON("/api" + ventas).AssertForbidden()

	// Un pedido cancelado cuenta como cancelado, no como venta.
	salon := client.ActingAs(&mozo)
	salon.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/llevar", map[string]any{"tipo": "llevar", "cliente_nombre": "Rosa"}).
		AssertCreated()
	pedido, err := model.Query[models.Pedido]().WhereEq("cliente_nombre", "Rosa").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salon.DeleteJSON("/api/pedidos/" + itoa(pedido.ID)).AssertNoContent()

	api := client.ActingAs(&admin)
	api.Get("/ventas").AssertRedirect(ventas)
	api.Get(ventas).AssertOK().AssertInertia("Ventas/Index")
	api.GetJSON("/api"+ventas).AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.estado", "anulado").
		AssertJSONPath("resumen.anulados", 1).
		AssertJSONPath("resumen.pedidos", 0)
	api.GetJSON("/api"+ventas+"?estado=pagado").AssertOK().AssertJSONCount("data", 0)
	api.GetJSON("/api"+ventas+"?desde=2020-01-01&hasta=2020-01-31").AssertOK().AssertJSONCount("data", 0)
}

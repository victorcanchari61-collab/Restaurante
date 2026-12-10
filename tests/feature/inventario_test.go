package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestInventarioRecetaDescuentaAlEnviarACocina(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"insumo.list", "insumo.create", "insumo.delete", "stock.list", "stock.movimiento", "producto.edit",
		"pedido.list", "pedido.create")
	sucursal := client.Create(factories.Sucursal)
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	api := client.ActingAs(&admin)

	en := []int64{sucursal.ID}
	api.PostJSON("/api/insumos", map[string]any{"nombre": "Lomo fino", "categoria": "cocina", "unidad": "kg", "costo": "45", "activo": true}).
		AssertInvalidMessage("sucursales", "Asigna al menos una sucursal.")
	api.PostJSON("/api/insumos", map[string]any{"nombre": "Lomo fino", "categoria": "cocina", "unidad": "kg", "costo": "45",
		"activo": true, "sucursales": en}).AssertCreated().AssertJSONPath("data.sucursales.0.id", sucursal.ID)
	api.PostJSON("/api/insumos", map[string]any{"nombre": "Detergente", "categoria": "limpieza", "unidad": "l", "activo": true,
		"sucursales": en}).AssertCreated()
	api.PostJSON("/api/insumos", map[string]any{"nombre": "Lomo fino", "categoria": "cocina", "unidad": "kg", "sucursales": en}).
		AssertInvalid("nombre")
	api.PostJSON("/api/insumos", map[string]any{"nombre": "Sal", "categoria": "joyas", "unidad": "saco"}).
		AssertInvalid("categoria", "unidad")
	carne, err := model.Query[models.Insumo]().WhereEq("nombre", "Lomo fino").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	limpieza, err := model.Query[models.Insumo]().WhereEq("nombre", "Detergente").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Un lomo saltado lleva 200 g de lomo.
	receta := "/api/productos/" + itoa(lomo.ID) + "/receta"
	api.PutJSON(receta, map[string]any{"insumos": []map[string]any{{"insumo_id": carne.ID, "cantidad": "0"}}}).
		AssertInvalid("insumos.0.cantidad")
	api.PutJSON(receta, map[string]any{"insumos": []map[string]any{{"insumo_id": carne.ID, "cantidad": "0.2"}}}).
		AssertOK()

	movimientos := "/api/sucursales/" + itoa(sucursal.ID) + "/inventario-movimientos"
	api.PostJSON(movimientos, map[string]any{"insumo_id": carne.ID, "tipo": "entrada", "cantidad": "0"}).
		AssertInvalidMessage("cantidad", "La cantidad debe ser mayor que 0.")
	api.PostJSON(movimientos, map[string]any{"insumo_id": limpieza.ID, "tipo": "salida", "cantidad": "1"}).
		AssertInvalid("motivo")
	api.PostJSON(movimientos, map[string]any{"insumo_id": carne.ID, "tipo": "entrada", "cantidad": "5", "motivo": "Compra"}).
		AssertCreated().AssertJSONPath("data.saldo", "5.000")

	// Dos lomos a cocina: salen 0.4 kg.
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	salon := client.ActingAs(&admin).From("/pos")
	salon.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	salon.PostJSON("/pedidos/"+itoa(pedido.ID)+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 2}}}).
		AssertRedirect("/pedidos/" + itoa(pedido.ID))
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": carne.ID, "sucursal_id": sucursal.ID, "cantidad": "4.600"})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{"insumo_id": carne.ID, "tipo": models.MovVenta, "cantidad": "-0.400", "pedido_id": pedido.ID})

	// Se cuentan 4.5 kg: el ajuste deja el saldo en lo contado.
	api.PostJSON(movimientos, map[string]any{"insumo_id": carne.ID, "tipo": "ajuste", "cantidad": "4.5"}).
		AssertCreated().AssertJSONPath("data.cantidad", "-0.100").AssertJSONPath("data.saldo", "4.500")

	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/stock").AssertOK().
		AssertJSONPath("data.0.nombre", "Detergente").
		AssertJSONPath("data.1.cantidad", "4.500").
		AssertJSONPath("data.1.valor", "202.50")
	api.GetJSON(movimientos+"?insumo="+itoa(carne.ID)).AssertOK().AssertJSONCount("data", 3)

	api.DeleteJSON("/api/insumos/" + itoa(carne.ID)).AssertInvalid("insumo")
	api.DeleteJSON("/api/insumos/" + itoa(limpieza.ID)).AssertNoContent()

	client.ActingAs(&admin).Get("/stock").AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/stock")
	ruta := "/sucursales/" + itoa(sucursal.ID)
	client.ActingAs(&admin).Get(ruta + "/stock").AssertOK().AssertInertia("Stock/Index")
	client.ActingAs(&admin).Get(ruta + "/lotes").AssertOK().AssertInertia("Lotes/Index")
	client.ActingAs(&admin).Get(ruta+"/kardex?insumo="+itoa(carne.ID)).AssertOK().
		AssertInertia("Kardex/Index").AssertProp("filtro.insumo", carne.ID)
	client.ActingAs(&admin).Get("/insumos").AssertOK().AssertInertia("Insumos/Index")
}

func TestStockNecesitaPermiso(t *testing.T) {
	client := tests.New(t)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&mozo).GetJSON("/api/sucursales/" + itoa(sucursal.ID) + "/stock").AssertForbidden()
	client.ActingAs(&mozo).GetJSON("/api/insumos").AssertForbidden()
}

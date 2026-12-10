package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCajaCobraCuentasYCuadraAlCerrar(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	cajero := userWithRole(t, client, models.RoleCajero,
		"caja.list", "caja.abrir", "caja.cerrar", "caja.movimiento", "pedido.cobrar")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")

	// El mesero atiende la mesa: dos lomos de S/ 25 y pide la cuenta.
	salon := client.ActingAs(&mesero).From("/pos")
	salon.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/pedidos/" + itoa(pedido.ID)
	salon.PostJSON(ruta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 2}}}).
		AssertRedirect(ruta)
	salon.PostJSON(ruta+"/cuenta", nil).AssertRedirectContains("/pedidos")

	caja := client.ActingAs(&cajero).From("/caja")
	cobro := map[string]any{
		"descuento": "5",
		"propina":   "10",
		"pagos": []map[string]any{
			{"metodo": "efectivo", "monto": "30", "recibido": "50"},
			{"metodo": "yape", "monto": "25"},
		},
	}
	caja.PostJSON(ruta+"/cobro", cobro).AssertInvalidMessage("pedido", "Abre la caja antes de cobrar.")

	abrir := "/sucursales/" + itoa(sucursal.ID) + "/caja"
	caja.PostJSON(abrir, map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")
	caja.PostJSON(abrir, map[string]any{"monto_inicial": "50"}).
		AssertInvalidMessage("monto_inicial", "Esta sucursal ya tiene una caja abierta.")
	abierta, err := model.Query[models.Caja]().WhereEq("sucursal_id", sucursal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "tarjeta", "monto": "40"}}}).
		AssertInvalid("pagos")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "efectivo", "monto": "50", "recibido": "20"}}}).
		AssertInvalidMessage("pagos.0.recibido", "Lo recibido no alcanza para el monto.")

	// 50 de platos - 5 de descuento + 10 de propina = 55, en efectivo y Yape.
	caja.PostJSON(ruta+"/cobro", cobro).AssertRedirect("/caja")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": models.PedidoPagado, "caja_id": abierta.ID})
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": models.MesaLibre})
	client.AssertDatabaseHas("pagos", db.Values{"pedido_id": pedido.ID, "metodo": "yape"})
	caja.PostJSON(ruta+"/cobro", cobro).AssertInvalidMessage("pedido", "Esta cuenta ya fue cobrada.")

	movimientos := "/cajas/" + itoa(abierta.ID) + "/movimientos"
	caja.PostJSON(movimientos, map[string]any{"tipo": "egreso", "monto": "0", "concepto": "Hielo"}).
		AssertInvalidMessage("monto", "El monto debe ser mayor que 0.")
	caja.PostJSON(movimientos, map[string]any{"tipo": "egreso", "monto": "10", "concepto": "Hielo"}).AssertRedirect("/caja")

	caja.GetJSON("/api"+abrir).
		AssertOK().
		AssertJSONPath("data.resumen.cuentas", 1)

	// En el cajón: 100 de fondo + 30 en efectivo - 10 de hielo = 120; se cuentan 118.
	caja.PostJSON("/cajas/"+itoa(abierta.ID)+"/cierre", map[string]any{"monto_contado": "118"}).AssertRedirect("/caja")
	cerrada, err := model.Query[models.Caja]().WhereEq("id", abierta.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if cerrada.Estado != models.CajaCerrada || cerrada.MontoEsperado.Cmp(numeric.MustParse("120")) != 0 ||
		cerrada.MontoContado.Cmp(numeric.MustParse("118")) != 0 {
		t.Fatalf("cierre: estado %s, esperado %v, contado %v", cerrada.Estado, cerrada.MontoEsperado, cerrada.MontoContado)
	}
	caja.PostJSON(movimientos, map[string]any{"tipo": "ingreso", "monto": "5", "concepto": "Sencillo"}).
		AssertInvalidMessage("monto", "La caja ya está cerrada.")
}

func TestMeseroNoCobraNiAbreCaja(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta")
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&mesero).PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"}).
		AssertForbidden()
	client.ActingAs(&mesero).Get("/caja").AssertForbidden()
}

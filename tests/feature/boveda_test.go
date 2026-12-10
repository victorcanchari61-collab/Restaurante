package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/handlers/cajas"
	"app/models"
	"app/tests"
)

func ultimaCaja(t *testing.T, client *laraveltest.Client, sucursalID int64) models.Caja {
	t.Helper()
	caja, err := model.Query[models.Caja]().WhereEq("sucursal_id", sucursalID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return caja
}

func saldoDe(t *testing.T, client *laraveltest.Client, cuenta models.Cuenta) string {
	t.Helper()
	saldo, err := cuenta.Saldo(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return saldo.String()
}

func TestCierreRepartePorBovedaYLaAperturaTraeElFondo(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	cajero := userWithRole(t, client, models.RoleCajero,
		"caja.list", "caja.abrir", "caja.cerrar", "cuenta.list", "cuenta.create", "cuenta.edit", "cuenta.movimiento")
	sucursal := client.Create(factories.Sucursal)
	web := client.ActingAs(&cajero).From("/caja")
	abrir := "/sucursales/" + itoa(sucursal.ID) + "/caja"

	// Sin un cierre anterior, se abre con cualquier monto.
	web.PostJSON(abrir, map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")
	caja := ultimaCaja(t, client, sucursal.ID)
	cierre := "/cajas/" + itoa(caja.ID) + "/cierre"

	// El conteo por billetes y monedas debe ser lo contado.
	web.PostJSON(cierre, map[string]any{"monto_contado": "200", "arqueo": []map[string]any{
		{"denominacion": "200", "cantidad": 1}, {"denominacion": "0.50", "cantidad": 3},
	}}).AssertInvalidMessage("monto_contado", "El conteo por billetes y monedas suma S/ 201.50.")
	web.PostJSON(cierre, map[string]any{"monto_contado": "6", "arqueo": []map[string]any{
		{"denominacion": "3", "cantidad": 2},
	}}).AssertInvalid("arqueo.0.denominacion")
	web.PostJSON(cierre, map[string]any{"monto_contado": "201.50", "fondo": "300"}).AssertInvalid("fondo")

	// Se cuentan S/ 201.50: quedan 80 de fondo y 121.50 van a la bóveda.
	web.PostJSON(cierre, map[string]any{"monto_contado": "201.50", "fondo": "80", "arqueo": []map[string]any{
		{"denominacion": "0.5", "cantidad": 3}, {"denominacion": "200", "cantidad": 1}, {"denominacion": "20", "cantidad": 0},
	}}).AssertRedirect("/caja")
	cerrada := ultimaCaja(t, client, sucursal.ID)
	if cerrada.Estado != models.CajaCerrada || cerrada.FondoSiguiente.Cmp(numeric.MustParse("80")) != 0 {
		t.Fatalf("cierre: estado %s, fondo %v", cerrada.Estado, cerrada.FondoSiguiente)
	}
	if cerrada.Arqueo == nil || len(cerrada.Arqueo.V) != 2 || cerrada.Arqueo.V[0].Denominacion.String() != "200" ||
		cerrada.Arqueo.V[1].Cantidad != 3 {
		t.Fatalf("arqueo guardado: %+v", cerrada.Arqueo)
	}
	boveda, err := cajas.BovedaDe(ctx, sucursal.ID)
	if err != nil || boveda == nil {
		t.Fatalf("no se creó la bóveda: %v", err)
	}
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{
		"cuenta_id": boveda.ID, "caja_id": caja.ID, "tipo": "ingreso", "origen": "cierre", "monto": "121.50",
	})
	web.Get(abrir).AssertOK().AssertProp("apertura.fondo_anterior", "80.00").AssertProp("apertura.boveda", "121.50")

	// Abrir con otro monto pide explicarlo; lo que se trae de la bóveda debe estar en ella.
	web.PostJSON(abrir, map[string]any{"monto_inicial": "100"}).
		AssertInvalidMessage("nota", "En el cierre anterior quedaron S/ 80.00 de fondo: explica la diferencia.")
	web.PostJSON(abrir, map[string]any{"monto_inicial": "80", "desde_boveda": "200"}).
		AssertInvalidMessage("desde_boveda", "La bóveda no tiene ese efectivo.")
	web.PostJSON(abrir, map[string]any{"monto_inicial": "80", "desde_boveda": "50"}).AssertRedirect("/caja")
	segunda := ultimaCaja(t, client, sucursal.ID)
	if segunda.MontoInicial.Cmp(numeric.MustParse("130")) != 0 || segunda.DesdeBoveda.Cmp(numeric.MustParse("50")) != 0 {
		t.Fatalf("apertura: inicial %v, desde bóveda %v", segunda.MontoInicial, segunda.DesdeBoveda)
	}
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{
		"cuenta_id": boveda.ID, "caja_id": segunda.ID, "tipo": "egreso", "origen": "apertura", "monto": "50.00",
	})
	if saldo := saldoDe(t, client, *boveda); saldo != "71.50" {
		t.Fatalf("saldo de la bóveda: %s", saldo)
	}

	// Lo del cierre no se anula a mano.
	delCierre, err := model.Query[models.CuentaMovimiento]().WhereEq("origen", "cierre").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&cajero)
	api.PostJSON("/api/banco-movimientos/"+itoa(delCierre.ID)+"/anulacion", nil).AssertInvalid("movimiento")

	// La bóveda se deposita al banco con una transferencia; nunca queda en negativo.
	api.PostJSON("/api/bancos", map[string]any{"nombre": "BCP", "tipo": "banco", "activo": true}).AssertCreated()
	bcp, err := model.Query[models.Cuenta]().WhereEq("nombre", "BCP").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": boveda.ID, "destino_id": bcp.ID, "monto": "71.50"}).
		AssertInvalid("operacion")
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": boveda.ID, "destino_id": bcp.ID, "monto": "71.50", "operacion": "D-1"}).
		AssertCreated()
	if saldo := saldoDe(t, client, *boveda); saldo != "0.00" {
		t.Fatalf("saldo de la bóveda tras el depósito: %s", saldo)
	}
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": boveda.ID, "destino_id": bcp.ID, "monto": "1", "operacion": "D-2"}).
		AssertInvalidMessage("monto", "La bóveda no tiene ese efectivo.")
	api.PostJSON("/api/bancos/"+itoa(boveda.ID)+"/movimientos", map[string]any{"tipo": "egreso", "monto": "5", "concepto": "Ajuste"}).
		AssertInvalidMessage("monto", "La bóveda no tiene ese efectivo.")
	api.PutJSON("/api/bancos/"+itoa(boveda.ID), map[string]any{"nombre": "Caja fuerte", "tipo": "otro", "activo": false}).
		AssertInvalid("nombre")
}

func TestAperturaYCierreConBovedaPorApi(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	cajero := userWithRole(t, client, models.RoleCajero, "caja.list", "caja.abrir", "caja.cerrar")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&cajero)
	caja := "/api/sucursales/" + itoa(sucursal.ID) + "/caja"

	api.PostJSON(caja, map[string]any{"monto_inicial": "50", "desde_boveda": "10"}).
		AssertInvalidMessage("desde_boveda", "La bóveda no tiene ese efectivo.")
	api.PostJSON(caja, map[string]any{"monto_inicial": "50"}).AssertCreated().AssertJSONPath("data.monto_inicial", "50.00")
	cierre := "/api/cajas/" + itoa(ultimaCaja(t, client, sucursal.ID).ID) + "/cierre"

	api.PostJSON(cierre, map[string]any{"monto_contado": "70", "arqueo": []map[string]any{{"denominacion": "50", "cantidad": 1}}}).
		AssertInvalidMessage("monto_contado", "El conteo por billetes y monedas suma S/ 50.00.")
	api.PostJSON(cierre, map[string]any{"monto_contado": "70", "fondo": "70.10"}).AssertInvalid("fondo")
	// Sin fondo, queda en caja lo mismo con que se abrió: 50, y 20 van a la bóveda.
	api.PostJSON(cierre, map[string]any{"monto_contado": "70", "arqueo": []map[string]any{
		{"denominacion": "50", "cantidad": 1}, {"denominacion": "10", "cantidad": 2},
	}}).AssertOK().AssertJSONPath("data.fondo_siguiente", "50.00").AssertJSONPath("data.arqueo.0.cantidad", 1)

	api.GetJSON(caja).AssertOK().
		AssertJSONPath("apertura.fondo_anterior", "50.00").AssertJSONPath("apertura.boveda", "20.00")
	api.PostJSON(caja, map[string]any{"monto_inicial": "40"}).AssertInvalid("nota")
	api.PostJSON(caja, map[string]any{"monto_inicial": "40", "desde_boveda": "20", "nota": "Faltaba sencillo"}).
		AssertCreated().AssertJSONPath("data.monto_inicial", "60.00").AssertJSONPath("data.nota_apertura", "Faltaba sencillo")
	boveda, err := cajas.Boveda(ctx, sucursal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if saldo := saldoDe(t, client, boveda); saldo != "0.00" {
		t.Fatalf("saldo de la bóveda: %s", saldo)
	}
}

func TestBovedaSoloLaVeQuienTrabajaEnSuSucursal(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	bovedaCentro, err := cajas.Boveda(ctx, centro.ID)
	if err != nil {
		t.Fatal(err)
	}
	bovedaNorte, err := cajas.Boveda(ctx, norte.ID)
	if err != nil {
		t.Fatal(err)
	}
	if otra, err := cajas.Boveda(ctx, norte.ID); err != nil || otra.ID != bovedaNorte.ID {
		t.Fatalf("una sola bóveda por sucursal: %v", err)
	}

	encargado := userWithRole(t, client, "Encargado", "cuenta.list", "cuenta.movimiento")
	if _, err := model.Query[models.User]().WhereEq("id", encargado.ID).Update(ctx, db.Values{"sucursal_id": norte.ID}); err != nil {
		t.Fatal(err)
	}
	encargado.SucursalID = &norte.ID
	api := client.ActingAs(&encargado)

	api.GetJSON("/api/bancos").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.id", bovedaNorte.ID)
	client.ActingAs(&encargado).Get("/bancos").AssertOK().
		AssertProp("cuentas.0.id", bovedaNorte.ID).AssertPropMissing("cuentas.1")
	api.GetJSON("/api/bancos/" + itoa(bovedaCentro.ID) + "/movimientos").AssertNotFound()
	api.PostJSON("/api/bancos/"+itoa(bovedaCentro.ID)+"/movimientos", map[string]any{"tipo": "ingreso", "monto": "5", "concepto": "Sencillo"}).
		AssertNotFound()
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": bovedaCentro.ID, "destino_id": bovedaNorte.ID, "monto": "5"}).
		AssertInvalidMessage("origen_id", "Esa cuenta no existe o está desactivada.")

	// En su bóveda mueve efectivo sin N° de operación.
	api.PostJSON("/api/bancos/"+itoa(bovedaNorte.ID)+"/movimientos", map[string]any{"tipo": "ingreso", "monto": "5", "concepto": "Sencillo"}).
		AssertCreated()
}

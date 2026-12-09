package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTesoreriaCuentasPorPagarBancosYFlujo(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"cuenta.list", "cuenta.create", "cuenta.edit", "cuenta.delete", "cuenta.movimiento",
		"porpagar.list", "flujo.list", "compra.pagar", "compra.anular", "gasto.create", "gasto.anular")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	api := client.ActingAs(&admin)

	// Cuentas y su saldo.
	api.PostJSON("/api/bancos", map[string]any{"nombre": "", "tipo": "cofre", "cci": "123"}).AssertInvalid("nombre", "tipo", "cci")
	api.PostJSON("/api/bancos", map[string]any{"nombre": "BCP soles", "tipo": "banco", "banco": "BCP", "saldo_inicial": "1000", "activo": true}).AssertCreated()
	api.PostJSON("/api/bancos", map[string]any{"nombre": "Yape", "tipo": "billetera", "activo": true}).AssertInvalid("tipo")
	api.PostJSON("/api/bancos", map[string]any{"nombre": "Interbank", "tipo": "banco", "activo": true}).AssertCreated()
	bcp, err := model.Query[models.Cuenta]().WhereEq("nombre", "BCP soles").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ibk, err := model.Query[models.Cuenta]().WhereEq("nombre", "Interbank").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	banco := "/api/bancos/" + itoa(bcp.ID)

	// Todo movimiento de banco lleva su N° de operación, y no se repite en la cuenta.
	api.PostJSON(banco+"/movimientos", map[string]any{"tipo": "egreso", "monto": "15", "concepto": "Comisión"}).
		AssertInvalidMessage("operacion", "Escribe el número de operación.")
	api.PostJSON(banco+"/movimientos", map[string]any{"tipo": "egreso", "monto": "15", "concepto": "Comisión", "operacion": " 00 1 "}).
		AssertCreated().AssertJSONPath("data.operacion", "001")
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": ibk.ID, "destino_id": ibk.ID, "monto": "10", "operacion": "002"}).AssertInvalid("destino_id")
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": bcp.ID, "destino_id": ibk.ID, "monto": "200", "operacion": "001"}).
		AssertInvalidMessage("operacion", "Ese número de operación ya está registrado en esta cuenta.")
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": bcp.ID, "destino_id": ibk.ID, "monto": "200", "operacion": "002"}).
		AssertCreated().AssertJSONPath("data.concepto", "A Interbank")
	api.GetJSON("/api/bancos").AssertOK().
		AssertJSONPath("data.0.nombre", "BCP soles").AssertJSONPath("data.0.saldo", "785.00").
		AssertJSONPath("data.1.saldo", "200.00")

	// Anular una transferencia anula sus dos lados.
	salida, err := model.Query[models.CuentaMovimiento]().WhereEq("origen", "transferencia").WhereEq("tipo", "egreso").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/banco-movimientos/"+itoa(salida.ID)+"/anulacion", nil).AssertOK()
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"id": *salida.ParejaID, "estado": "anulado"})
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "985.00").AssertJSONPath("data.1.saldo", "0.00")

	// El efectivo de la caja se deposita al banco.
	api.PostJSON(banco+"/depositos", map[string]any{"sucursal_id": sucursal.ID, "monto": "300", "operacion": "003"}).
		AssertInvalidMessage("sucursal_id", "Esa sucursal no tiene caja abierta.")
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(banco+"/depositos", map[string]any{"sucursal_id": sucursal.ID, "monto": "300"}).AssertInvalid("operacion")
	api.PostJSON(banco+"/depositos", map[string]any{"sucursal_id": sucursal.ID, "monto": "300", "operacion": "003"}).AssertCreated()
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "300.00", "concepto": "Depósito a BCP soles"})

	// Un gasto pagado desde la cuenta baja su saldo; al anularlo, vuelve.
	gastos := "/api/sucursales/" + itoa(sucursal.ID) + "/gastos"
	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Internet", "monto": "30", "metodo": "efectivo", "cuenta_id": bcp.ID}).
		AssertInvalid("cuenta_id")
	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Internet", "monto": "30", "metodo": "transferencia", "cuenta_id": bcp.ID}).
		AssertInvalid("operacion")
	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Internet", "monto": "30", "metodo": "transferencia", "cuenta_id": bcp.ID, "operacion": "004"}).
		AssertCreated()
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"cuenta_id": bcp.ID, "origen": "gasto", "operacion": "004"})
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1255.00")
	gasto, err := model.Query[models.Gasto]().WhereEq("concepto", "Internet").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	salidaGasto, err := model.Query[models.GastoPago]().WhereEq("gasto_id", gasto.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/banco-movimientos/"+itoa(*salidaGasto.CuentaMovimientoID)+"/anulacion", nil).AssertInvalid("movimiento")

	// Un gasto pagado en partes: S/ 20 en efectivo de la caja y S/ 30 por transferencia desde BCP.
	mixto := map[string]any{"categoria": "servicios", "concepto": "Luz", "monto": "50", "pagos": []map[string]any{
		{"metodo": "efectivo", "monto": "20", "desde_caja": true},
		{"metodo": "transferencia", "monto": "20", "cuenta_id": bcp.ID, "operacion": "006"},
	}}
	api.PostJSON(gastos, mixto).AssertInvalidMessage("pagos", "Los pagos suman S/ 40.00 y el total es S/ 50.00.")
	mixto["pagos"].([]map[string]any)[1]["monto"] = "30"
	mixto["pagos"].([]map[string]any)[1]["operacion"] = nil
	api.PostJSON(gastos, mixto).AssertInvalid("pagos.1.operacion")
	mixto["pagos"].([]map[string]any)[1]["operacion"] = "006"
	api.PostJSON(gastos, mixto).AssertCreated().AssertJSONPath("data.metodo", "mixto")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "20.00", "concepto": "Gasto: Luz"})
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1225.00")
	luz, err := model.Query[models.Gasto]().WhereEq("concepto", "Luz").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/gastos/"+itoa(luz.ID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1255.00")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "ingreso", "monto": "20.00"})

	// Cuentas por pagar: la compra al crédito aparece hasta que se paga; el abono sale del banco.
	compra := models.CompraDe(sucursal.ID, nil, "factura", nil, date.Of(models.Ahora()), models.CompraCredito, nil)
	compra.Total, compra.Estado = numeric.MustParse("300"), models.CompraRegistrada
	if err := model.Create(ctx, &compra); err != nil {
		t.Fatal(err)
	}
	api.GetJSON("/api/cuentas-por-pagar").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.total", "300.00")
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/pagos", map[string]any{"metodo": "transferencia", "monto": "100", "cuenta_id": bcp.ID, "operacion": "004"}).
		AssertInvalid("operacion")
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/pagos", map[string]any{"metodo": "transferencia", "monto": "100", "cuenta_id": bcp.ID, "operacion": "005"}).
		AssertCreated()
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1155.00")

	// Flujo: lo cobrado en ventas contra lo pagado a proveedores y los gastos.
	cobrado := time.Now()
	pedido := models.Pedido{SucursalID: sucursal.ID, UserID: admin.ID, Tipo: models.PedidoEnMesa, Estado: models.PedidoPagado,
		Personas: 2, Total: numeric.MustParse("50"), CobradoEn: &cobrado}
	if err := model.Create(ctx, &pedido); err != nil {
		t.Fatal(err)
	}
	if err := model.Create(ctx, &models.Pago{PedidoID: pedido.ID, CajaID: caja.ID, UserID: admin.ID, Metodo: "yape", Monto: numeric.MustParse("50")}); err != nil {
		t.Fatal(err)
	}
	hoy := models.Ahora().Format("2006-01-02")
	api.GetJSON("/api/flujo?desde="+hoy+"&hasta="+hoy+"&sucursal="+itoa(sucursal.ID)).AssertOK().
		AssertJSONPath("data.entro", "50.00").
		AssertJSONPath("data.salio", "130.00").
		AssertJSONPath("data.neto", "-80.00").
		AssertJSONPath("data.en_cuentas", "1155.00").
		AssertJSONPath("data.salidas.0.nombre", "compras")

	// Anular la compra devuelve el abono a la cuenta y la saca de por pagar.
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1255.00")
	api.GetJSON("/api/cuentas-por-pagar").AssertJSONCount("data", 0)

	api.DeleteJSON(banco).AssertInvalid("cuenta")
	for _, pagina := range []string{"/bancos", "/cuentas-por-pagar", "/flujo"} {
		api.Get(pagina).AssertOK()
	}
}

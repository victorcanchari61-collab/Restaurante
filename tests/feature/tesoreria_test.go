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
	api.PostJSON("/api/bancos", map[string]any{"nombre": "Yape", "tipo": "billetera", "activo": true}).AssertCreated()
	bcp, err := model.Query[models.Cuenta]().WhereEq("nombre", "BCP soles").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	yape, err := model.Query[models.Cuenta]().WhereEq("nombre", "Yape").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	banco := "/api/bancos/" + itoa(bcp.ID)

	api.PostJSON(banco+"/movimientos", map[string]any{"tipo": "egreso", "monto": "15", "concepto": "Comisión"}).AssertCreated()
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": yape.ID, "destino_id": yape.ID, "monto": "10"}).AssertInvalid("destino_id")
	api.PostJSON("/api/transferencias", map[string]any{"origen_id": bcp.ID, "destino_id": yape.ID, "monto": "200"}).
		AssertCreated().AssertJSONPath("data.concepto", "A Yape")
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
	api.PostJSON(banco+"/depositos", map[string]any{"sucursal_id": sucursal.ID, "monto": "300"}).
		AssertInvalidMessage("sucursal_id", "Esa sucursal no tiene caja abierta.")
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(banco+"/depositos", map[string]any{"sucursal_id": sucursal.ID, "monto": "300"}).AssertCreated()
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "300.00", "concepto": "Depósito a BCP soles"})

	// Un gasto pagado desde la cuenta baja su saldo; al anularlo, vuelve.
	gastos := "/api/sucursales/" + itoa(sucursal.ID) + "/gastos"
	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Internet", "monto": "30", "metodo": "efectivo", "cuenta_id": bcp.ID}).
		AssertInvalid("cuenta_id")
	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Internet", "monto": "30", "metodo": "transferencia", "cuenta_id": bcp.ID}).
		AssertCreated()
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "1255.00")
	gasto, err := model.Query[models.Gasto]().WhereEq("concepto", "Internet").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/banco-movimientos/"+itoa(*gasto.CuentaMovimientoID)+"/anulacion", nil).AssertInvalid("movimiento")

	// Cuentas por pagar: la compra al crédito aparece hasta que se paga; el abono sale del banco.
	compra := models.CompraDe(sucursal.ID, nil, "factura", nil, date.Of(models.Ahora()), models.CompraCredito, nil)
	compra.Total, compra.Estado = numeric.MustParse("300"), models.CompraRegistrada
	if err := model.Create(ctx, &compra); err != nil {
		t.Fatal(err)
	}
	api.GetJSON("/api/cuentas-por-pagar").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.total", "300.00")
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/pagos", map[string]any{"metodo": "transferencia", "monto": "100", "cuenta_id": bcp.ID}).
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

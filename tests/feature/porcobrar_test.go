package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func pedidoPorCobrar(t *testing.T, client *laraveltest.Client, sucursalID, userID int64, total string) string {
	t.Helper()
	pedido := models.Pedido{SucursalID: sucursalID, UserID: userID, Tipo: models.PedidoEnMesa, Estado: models.PedidoPorCobrar,
		Personas: 1, Rondas: 1, Total: numeric.MustParse(total)}
	if err := model.Create(client.Context(), &pedido); err != nil {
		t.Fatal(err)
	}

	return "/api/pedidos/" + itoa(pedido.ID) + "/cobro"
}

func credito(monto string, clienteID any, otros ...map[string]any) map[string]any {
	pagos := append(otros, map[string]any{"metodo": "credito", "monto": monto})
	return map[string]any{"cliente_id": clienteID, "pagos": pagos}
}

func TestVentaAlCreditoYSusAbonos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"pedido.cobrar", "cliente.create", "cliente.edit", "cuenta.create", "cuenta.list", "cuenta.movimiento",
		"porcobrar.list", "porcobrar.cobrar", "porcobrar.anular", "flujo.list")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	api := client.ActingAs(&admin)
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}

	// El crédito del cliente se configura en su ficha.
	empresa := map[string]any{"tipo_doc": "ruc", "num_doc": "20123456789", "nombre": "Empresa SAC", "activo": true,
		"limite_credito": "-5", "dias_credito": 15}
	api.PostJSON("/api/clientes", empresa).AssertInvalid("limite_credito")
	empresa["limite_credito"] = "150"
	api.PostJSON("/api/clientes", empresa).AssertCreated().
		AssertJSONPath("data.limite_credito", "150.00").AssertJSONPath("data.dias_credito", 15)
	api.PostJSON("/api/clientes", map[string]any{"tipo_doc": "otro", "nombre": "Juan", "activo": true}).AssertCreated()
	conCredito, err := model.Query[models.Cliente]().WhereEq("nombre", "Empresa SAC").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sinCredito, err := model.Query[models.Cliente]().WhereEq("nombre", "Juan").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// El crédito pide un cliente que lo tenga y que no pase su límite; si no, no se cobra nada.
	cobro := pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "200")
	api.PostJSON(cobro, credito("200", nil)).AssertInvalidMessage("cliente_id", "Elige al cliente que queda debiendo.")
	api.PostJSON(cobro, credito("200", sinCredito.ID)).AssertInvalidMessage("cliente_id", "Juan no tiene crédito.")
	api.PostJSON(cobro, credito("200", conCredito.ID)).
		AssertInvalidMessage("pagos", "Pasa el crédito de Empresa SAC: le quedan S/ 150.00.")
	client.AssertDatabaseMissing("pagos", db.Values{"caja_id": caja.ID})
	client.AssertDatabaseHas("pedidos", db.Values{"estado": models.PedidoPorCobrar})

	// Parte en efectivo, parte al crédito: lo fiado queda por cobrar y no entra a la caja.
	api.PostJSON(cobro, credito("120", conCredito.ID, map[string]any{"metodo": "efectivo", "monto": "80"})).AssertOK()
	hoy := date.Of(models.Ahora())
	client.AssertDatabaseHas("pagos", db.Values{"caja_id": caja.ID, "metodo": "credito", "monto": "120.00"})
	client.AssertDatabaseHas("cuentas_por_cobrar", db.Values{
		"cliente_id": conCredito.ID, "monto": "120.00", "abonado": "0.00", "estado": "pendiente",
	})
	cuenta, err := model.Query[models.CuentaPorCobrar]().WhereEq("cliente_id", conCredito.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cuenta.VenceEn != hoy.AddDays(15) {
		t.Fatalf("vence_en = %s, se esperaba %s", cuenta.VenceEn, hoy.AddDays(15))
	}
	api.PostJSON(pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "50"), credito("50", conCredito.ID)).
		AssertInvalidMessage("pagos", "Pasa el crédito de Empresa SAC: le quedan S/ 30.00.")
	api.GetJSON("/api/cuentas-por-cobrar").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.cliente.nombre", "Empresa SAC").AssertJSONPath("data.0.monto", "120.00")

	// Abonos: no más de lo que se debe; el efectivo entra a la caja, lo demás a una cuenta con su operación.
	api.PostJSON("/api/bancos", map[string]any{"nombre": "BCP", "tipo": "banco", "activo": true}).AssertCreated()
	bcp, err := model.Query[models.Cuenta]().WhereEq("nombre", "BCP").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	abonos := "/api/cuentas-por-cobrar/" + itoa(cuenta.ID) + "/abonos"
	api.PostJSON(abonos, map[string]any{"metodo": "efectivo", "monto": "130"}).
		AssertInvalidMessage("monto", "Es más de lo que se debe (S/ 120.00).")
	api.PostJSON(abonos, map[string]any{"metodo": "transferencia", "monto": "30"}).AssertInvalid("cuenta_id")
	api.PostJSON(abonos, map[string]any{"metodo": "transferencia", "monto": "30", "cuenta_id": bcp.ID}).
		AssertInvalidMessage("operacion", "Escribe el número de operación.")
	api.PostJSON(abonos, map[string]any{"metodo": "efectivo", "monto": "50"}).AssertCreated()
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "ingreso", "monto": "50.00",
		"concepto": "Cobranza #" + itoa(cuenta.ID) + " · Empresa SAC"})
	api.PostJSON(abonos, map[string]any{"metodo": "yape", "monto": "30", "cuenta_id": bcp.ID, "operacion": "777"}).AssertCreated()
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"cuenta_id": bcp.ID, "tipo": "ingreso", "origen": "cobranza", "operacion": "777"})
	api.PostJSON(abonos, map[string]any{"metodo": "yape", "monto": "40", "cuenta_id": bcp.ID, "operacion": "777"}).
		AssertInvalidMessage("operacion", "Ese número de operación ya está registrado en esta cuenta.")
	api.PostJSON(abonos, map[string]any{"metodo": "yape", "monto": "40", "cuenta_id": bcp.ID, "operacion": "778"}).AssertCreated()
	client.AssertDatabaseHas("cuentas_por_cobrar", db.Values{"id": cuenta.ID, "abonado": "120.00", "estado": "pagada"})
	api.PostJSON(abonos, map[string]any{"metodo": "efectivo", "monto": "1"}).
		AssertInvalidMessage("monto", "Esta cuenta ya no tiene saldo por cobrar.")
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "70.00")

	// Anular un abono saca la plata de donde entró y la cuenta vuelve a deberse.
	registrados, err := model.Query[models.Abono]().OrderBy("id").Get(ctx)
	if err != nil || len(registrados) != 3 {
		t.Fatalf("abonos: %v %v", len(registrados), err)
	}
	efectivo, ultimo := registrados[0], registrados[2]
	api.PostJSON("/api/banco-movimientos/"+itoa(*ultimo.CuentaMovimientoID)+"/anulacion", nil).AssertInvalid("movimiento")
	anular := "/api/abonos/" + itoa(ultimo.ID) + "/anulacion"
	api.PostJSON(anular, map[string]any{"motivo": ""}).AssertInvalid("motivo")
	api.PostJSON(anular, map[string]any{"motivo": "Yape rebotado"}).AssertOK().AssertJSONPath("data.estado", "anulado")
	api.PostJSON(anular, map[string]any{"motivo": "Otra vez"}).AssertInvalidMessage("motivo", "Este abono ya está anulado.")
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"id": *ultimo.CuentaMovimientoID, "estado": "anulado"})
	client.AssertDatabaseHas("cuentas_por_cobrar", db.Values{"id": cuenta.ID, "abonado": "80.00", "estado": "pendiente"})
	api.GetJSON("/api/bancos").AssertJSONPath("data.0.saldo", "30.00")

	api.PostJSON("/api/abonos/"+itoa(efectivo.ID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "50.00",
		"concepto": "Abono #" + itoa(efectivo.ID) + " anulado"})
	api.GetJSON("/api/cuentas-por-cobrar/"+itoa(cuenta.ID)).AssertOK().
		AssertJSONPath("data.abonado", "30.00").AssertJSONCount("data.abonos", 3)

	// Flujo: entra lo cobrado en efectivo y los abonos vigentes, no lo fiado.
	dia := models.Ahora().Format("2006-01-02")
	api.GetJSON("/api/flujo?desde="+dia+"&hasta="+dia+"&sucursal="+itoa(sucursal.ID)).AssertOK().
		AssertJSONPath("data.entro", "110.00")

	// Una cuenta con abonos no se anula; sin ellos, sí, y ya no ocupa el crédito del cliente.
	api.PostJSON("/api/cuentas-por-cobrar/"+itoa(cuenta.ID)+"/anulacion", map[string]any{"motivo": "Devolución"}).
		AssertInvalidMessage("motivo", "Esta cuenta tiene abonos: anúlalos primero.")
	api.PostJSON(pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "60"), credito("60", conCredito.ID)).AssertOK()
	otra, err := model.Query[models.CuentaPorCobrar]().WhereNe("id", cuenta.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "10"), credito("10", conCredito.ID)).
		AssertInvalidMessage("pagos", "Pasa el crédito de Empresa SAC: le quedan S/ 0.00.")
	api.PostJSON("/api/cuentas-por-cobrar/"+itoa(otra.ID)+"/anulacion", map[string]any{"motivo": "Devolución"}).AssertOK().
		AssertJSONPath("data.estado", "anulada")
	api.PostJSON(pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "10"), credito("10", conCredito.ID)).AssertOK()

	// La web: la pantalla y el abono desde ella.
	api.Get("/cuentas-por-cobrar").AssertOK()
	client.ActingAs(&admin).From("/cuentas-por-cobrar").
		PostJSON("/cuentas-por-cobrar/"+itoa(cuenta.ID)+"/abonos", map[string]any{"metodo": "efectivo", "monto": "90"}).
		AssertRedirect("/cuentas-por-cobrar")
	client.AssertDatabaseHas("cuentas_por_cobrar", db.Values{"id": cuenta.ID, "estado": "pagada"})
}

func TestCuentasPorCobrarPidenPermiso(t *testing.T) {
	client := tests.New(t)
	cajero := userWithRole(t, client, models.RoleCajero, "pedido.cobrar")
	lector := userWithRole(t, client, models.RoleAdmin, "porcobrar.list")
	sucursal := client.Create(factories.Sucursal)
	cliente := models.Cliente{TipoDoc: "otro", Nombre: "Ana", Activo: true}
	if err := model.Create(client.Context(), &cliente); err != nil {
		t.Fatal(err)
	}
	cuenta := models.CuentaPorCobrar{SucursalID: sucursal.ID, ClienteID: cliente.ID, Fecha: date.Of(models.Ahora()),
		VenceEn: date.Of(models.Ahora()), Monto: numeric.MustParse("40"), Estado: models.PorCobrarPendiente}
	if err := model.Create(client.Context(), &cuenta); err != nil {
		t.Fatal(err)
	}
	ruta := "/api/cuentas-por-cobrar/" + itoa(cuenta.ID)

	client.ActingAs(&cajero).GetJSON("/api/cuentas-por-cobrar").AssertForbidden()
	client.ActingAs(&cajero).Get("/cuentas-por-cobrar").AssertForbidden()
	client.ActingAs(&lector).GetJSON(ruta).AssertOK().AssertJSONPath("data.cliente.nombre", "Ana")
	client.ActingAs(&lector).PostJSON(ruta+"/abonos", map[string]any{"metodo": "efectivo", "monto": "10"}).AssertForbidden()
	client.ActingAs(&lector).PostJSON(ruta+"/anulacion", map[string]any{"motivo": "x"}).AssertForbidden()
}

func TestNotaDeCreditoEsperaQueSeCobreOAnuleLaVentaAlCredito(t *testing.T) {
	client := tests.New(t)
	httpclienttest.New(client).Respond("e-beta.sunat.gob.pe/*", httpclienttest.AnswerFunc(
		func(*httpclienttest.Request) httpclienttest.Answer {
			return httpclienttest.Text(respuestaSunat(t, "0", "El comprobante ha sido aceptado"))
		},
	))
	admin := userWithRole(t, client, models.RoleAdmin, "facturacion.config", "comprobante.nota", "pedido.cobrar",
		"porcobrar.list", "porcobrar.anular")
	sucursal := client.Create(factories.Sucursal)
	facturacionBeta(t, client, admin, sucursal.ID, models.TipoBoleta, "B001", models.TipoNotaCredito, "BC01")
	ctx := client.Context()
	if err := model.Create(ctx, &models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}); err != nil {
		t.Fatal(err)
	}
	limite := numeric.MustParse("500")
	cliente := models.Cliente{TipoDoc: "otro", Nombre: "Ana", Activo: true, LimiteCredito: &limite, DiasCredito: 7}
	if err := model.Create(ctx, &cliente); err != nil {
		t.Fatal(err)
	}

	api := client.ActingAs(&admin)
	venta := credito("50", cliente.ID)
	venta["comprobante"] = map[string]any{"tipo": models.TipoBoleta}
	api.PostJSON(pedidoPorCobrar(t, client, sucursal.ID, admin.ID, "50"), venta).AssertOK()
	boleta := comprobanteDe(t, client, models.TipoBoleta, "B001")
	cuenta, err := model.Query[models.CuentaPorCobrar]().WhereEq("comprobante_id", boleta.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	notas := "/api/comprobantes/" + itoa(boleta.ID) + "/notas"
	api.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "01"}).
		AssertInvalidMessage("tipo", "B001-1 se vendió al crédito y aún debe S/ 50.00: cóbralo o anula su cuenta por cobrar primero.")
	api.PostJSON("/api/cuentas-por-cobrar/"+itoa(cuenta.ID)+"/anulacion", map[string]any{"motivo": "Venta anulada"}).AssertOK()
	api.PostJSON(notas, map[string]any{"tipo": "07", "motivo": "01"}).AssertSuccessful()
}

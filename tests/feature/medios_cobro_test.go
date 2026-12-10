package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLasVentasDigitalesEntranALaCuentaDeSuMedio(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"cuenta.list", "cuenta.create", "cuenta.edit", "cuenta.delete",
		"pedido.list", "pedido.create", "pedido.cuenta", "pedido.cobrar", "caja.list", "caja.abrir")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	bcp := models.Cuenta{Nombre: "BCP soles", Tipo: "banco", Activo: true}
	ahorros := models.Cuenta{Nombre: "BCP ahorros", Tipo: "banco", Activo: true}
	for _, c := range []*models.Cuenta{&bcp, &ahorros} {
		if err := model.Create(ctx, c); err != nil {
			t.Fatal(err)
		}
	}
	api := client.ActingAs(&admin)

	// Dos Yape en la sucursal, cada uno a su cuenta; el nombre no se repite y el efectivo no es medio.
	medio := map[string]any{"sucursal_id": sucursal.ID, "metodo": "yape", "nombre": "Yape 987", "cuenta_id": bcp.ID, "activo": true}
	api.PostJSON("/api/medios-cobro", medio).AssertCreated().AssertJSONPath("data.cuenta_id", float64(bcp.ID))
	api.PostJSON("/api/medios-cobro", medio).AssertInvalidMessage("nombre", "Ya hay un medio de cobro con ese nombre en esta sucursal.")
	api.PostJSON("/api/medios-cobro", map[string]any{"sucursal_id": sucursal.ID, "metodo": "efectivo", "nombre": "Caja", "cuenta_id": bcp.ID}).
		AssertInvalid("metodo")
	api.PostJSON("/api/medios-cobro", map[string]any{"sucursal_id": sucursal.ID, "metodo": "yape", "nombre": "Yape 912", "cuenta_id": ahorros.ID, "activo": true}).
		AssertCreated()
	api.GetJSON("/api/medios-cobro").AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.1.cuenta.nombre", "BCP soles")
	segundo, err := model.Query[models.MedioCobro]().WhereEq("nombre", "Yape 912").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	// Una cuenta de S/ 50: efectivo, Yape (con su N° de operación) y Plin, que no tiene medio.
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	web := client.ActingAs(&admin).From("/caja")
	web.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/pedidos/" + itoa(pedido.ID)
	web.PostJSON(ruta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 2}}})
	web.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")

	usada := models.CuentaMovimiento{CuentaID: bcp.ID, Tipo: "ingreso", Origen: "manual", Monto: numeric.MustParse("1"),
		Fecha: date.Of(models.Ahora()), Concepto: "Prueba", Operacion: new("999"), Estado: models.MovimientoVigente}
	if err := model.Create(ctx, &usada); err != nil {
		t.Fatal(err)
	}
	cobro := func(medio any, operacion string) map[string]any {
		return map[string]any{"pagos": []map[string]any{
			{"metodo": "efectivo", "monto": "20"},
			{"metodo": "yape", "monto": "20", "operacion": operacion, "medio_cobro_id": medio},
			{"metodo": "plin", "monto": "10"},
		}}
	}
	// Con dos Yape, el cajero dice a cuál entró.
	web.PostJSON(ruta+"/cobro", cobro(nil, "123456")).AssertInvalidMessage("pagos.1.medio_cobro_id", "Elige a cuál Yape entró.")
	web.PostJSON(ruta+"/cobro", cobro(999999, "123456")).AssertInvalid("pagos.1.medio_cobro_id")
	api.PutJSON("/api/medios-cobro/"+itoa(segundo.ID), map[string]any{"sucursal_id": sucursal.ID, "metodo": "yape", "nombre": "Yape 912", "cuenta_id": ahorros.ID, "activo": false}).
		AssertOK()
	// Desactivado el segundo, queda uno solo y se usa sin elegir.
	web.PostJSON(ruta+"/cobro", cobro(nil, "999")).
		AssertInvalidMessage("pagos.1.operacion", "Ese número de operación ya está registrado en esta cuenta.")
	web.PostJSON(ruta+"/cobro", cobro(nil, "123 456")).AssertRedirect("/caja")

	pago, err := model.Query[models.Pago]().WhereEq("pedido_id", pedido.ID).WhereEq("metodo", "yape").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	primero, err := model.Query[models.MedioCobro]().WhereEq("nombre", "Yape 987").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("pagos", db.Values{"id": pago.ID, "operacion": "123456", "medio_cobro_id": primero.ID})
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{
		"cuenta_id": bcp.ID, "tipo": "ingreso", "origen": "venta", "monto": "20.00", "operacion": "123456", "pago_id": pago.ID,
	})
	client.AssertDatabaseCount("cuenta_movimientos", 2)
	api.GetJSON("/api/bancos").AssertJSONPath("data.1.nombre", "BCP soles").AssertJSONPath("data.1.saldo", "21.00")
	api.Get("/bancos").AssertOK()
}

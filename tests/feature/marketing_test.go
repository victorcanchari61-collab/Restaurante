package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPromocionesCuponYPuntosAlCobrar(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"promocion.list", "promocion.create", "promocion.edit", "promocion.delete",
		"cupon.list", "cupon.create", "cupon.edit", "cupon.delete", "puntos.list", "puntos.config", "puntos.movimiento",
		"pedido.list", "pedido.create", "pedido.cuenta", "caja.list", "caja.abrir", "pedido.cobrar")
	sucursal := client.Create(factories.Sucursal)
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	lomo := crearProducto(t, client, fondos.ID, "Lomo saltado")
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	api := client.ActingAs(&admin)
	hoy := (int(models.Ahora().Weekday())+6)%7 + 1

	// Promociones: a cada plato le toca la mejor de las vigentes.
	api.PostJSON("/api/promociones", map[string]any{"nombre": "", "porcentaje": 0, "alcance": "categoria"}).
		AssertInvalid("nombre", "porcentaje", "categoria_id", "sucursal_id")
	api.PostJSON("/api/promociones", map[string]any{"nombre": "Fondos al 20%", "porcentaje": "20", "alcance": "categoria",
		"categoria_id": fondos.ID, "sucursal_id": sucursal.ID, "activo": true}).AssertCreated()
	api.PostJSON("/api/promociones", map[string]any{"nombre": "Todo al 10%", "porcentaje": "10", "alcance": "todo", "activo": true}).AssertCreated()
	api.PostJSON("/api/promociones", map[string]any{"nombre": "Otro día", "porcentaje": "90", "alcance": "todo",
		"dias": []int{hoy%7 + 1}, "activo": true}).AssertCreated().AssertJSONPath("data.dias", itoa(int64(hoy%7+1)))
	api.PostJSON("/api/promociones", map[string]any{"nombre": "Apagada", "porcentaje": "50", "alcance": "producto",
		"producto_id": lomo.ID, "sucursal_id": sucursal.ID, "activo": false}).AssertCreated()

	// Cupón de un solo uso, para cuentas desde S/ 10.
	api.PostJSON("/api/cupones", map[string]any{"codigo": "mal codigo", "tipo": "porcentaje", "valor": "150"}).
		AssertInvalid("codigo", "valor")
	api.PostJSON("/api/cupones", map[string]any{"codigo": " bienvenida ", "tipo": "monto", "valor": "5", "minimo": "10",
		"usos_max": 1, "activo": true, "sucursales": []int64{sucursal.ID}}).AssertCreated().AssertJSONPath("data.codigo", "BIENVENIDA")
	// Un cupón de otra sucursal no vale en esta.
	ajena := client.Create(factories.Sucursal)
	api.PostJSON("/api/cupones", map[string]any{"codigo": "SOLOOTRA", "tipo": "monto", "valor": "5", "activo": true,
		"sucursales": []int64{ajena.ID}}).AssertCreated()

	// Puntos: 1 por cada S/ 10, cada punto vale S/ 0.50, se canjea desde 2.
	api.PutJSON("/api/puntos/programa", map[string]any{"activo": true, "soles_por_punto": "10", "valor_punto": "0.5", "minimo_canje": 2}).
		AssertOK()
	cliente := models.Cliente{TipoDoc: "dni", Nombre: "Ana Torres", Activo: true}
	if err := model.Create(client.Context(), &cliente); err != nil {
		t.Fatal(err)
	}
	ajuste := "/api/clientes/" + itoa(cliente.ID) + "/puntos"
	api.PostJSON(ajuste, map[string]any{"puntos": -5, "nota": "Error"}).AssertInvalidMessage("puntos", "Ana Torres solo tiene 0 puntos.")
	api.PostJSON(ajuste, map[string]any{"puntos": 10, "nota": "Regalo de bienvenida"}).AssertOK().AssertJSONPath("data.puntos", 10)

	// 2 lomos = S/ 50. Promoción 20% (10), cupón (5), 4 puntos (2): se paga S/ 33.
	ruta := cuentaPorCobrar(t, client, admin, mesa, lomo.ID)
	api.GetJSON("/api"+ruta+"/descuentos?cupon=bienvenida&cliente_id="+itoa(cliente.ID)).AssertOK().
		AssertJSONPath("data.promocion", "10.00").
		AssertJSONPath("data.promociones.0.nombre", "Fondos al 20%").
		AssertJSONPath("data.cupon_descuento", "5.00").
		AssertJSONPath("data.cliente.puntos", 10)
	api.GetJSON("/api"+ruta+"/descuentos?cupon=NOEXISTE").AssertOK().
		AssertJSONPath("data.cupon_error", "Ese cupón no existe o está desactivado.")
	api.GetJSON("/api"+ruta+"/descuentos?cupon=solootra").AssertOK().
		AssertJSONPath("data.cupon_error", "Ese cupón no vale en esta sucursal.")

	caja := api.From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"}).AssertRedirect("/caja")
	pago := func(monto string) []map[string]any { return []map[string]any{{"metodo": "efectivo", "monto": monto}} }
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": pago("40"), "puntos": 4}).
		AssertInvalidMessage("puntos", "Elige al cliente que canjea sus puntos.")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": pago("40"), "puntos": 1, "cliente_id": cliente.ID}).
		AssertInvalidMessage("puntos", "Se canjea desde 2 puntos.")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": pago("40"), "cupon": "x1y2z3"}).
		AssertInvalidMessage("cupon", "Ese cupón no existe o está desactivado.")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": pago("40"), "cupon": "SOLOOTRA"}).
		AssertInvalidMessage("cupon", "Ese cupón no vale en esta sucursal.")
	cobro := map[string]any{"pagos": pago("40"), "cupon": "BIENVENIDA", "puntos": 4, "cliente_id": cliente.ID}
	caja.PostJSON(ruta+"/cobro", cobro).AssertInvalidMessage("pagos", "Los pagos suman S/ 40.00 y la cuenta es S/ 33.00.")
	cobro["pagos"] = pago("33")
	caja.PostJSON(ruta+"/cobro", cobro).AssertRedirect("/caja")

	client.AssertDatabaseHas("pedidos", db.Values{"mesa_id": mesa.ID, "estado": models.PedidoPagado, "descuento": "17.00",
		"promocion_descuento": "10.00", "cupon_descuento": "5.00", "puntos_canjeados": 4, "puntos_ganados": 3, "cliente_id": cliente.ID})
	client.AssertDatabaseHas("cupones", db.Values{"codigo": "BIENVENIDA", "usos": 1})
	// 10 - 4 canjeados + 3 ganados (S/ 33 en platos).
	client.AssertDatabaseHas("clientes", db.Values{"id": cliente.ID, "puntos": 9})

	// El cupón ya no sirve y, usado, no se borra.
	otra := cuentaPorCobrar(t, client, admin, mesa, lomo.ID)
	caja.PostJSON(otra+"/cobro", map[string]any{"pagos": pago("40"), "cupon": "bienvenida"}).
		AssertInvalidMessage("cupon", "Ese cupón ya se usó todas las veces que permitía.")
	bienvenida, _ := model.Query[models.Cupon]().WhereEq("codigo", "BIENVENIDA").First(client.Context())
	api.DeleteJSON("/api/cupones/" + itoa(bienvenida.ID)).AssertInvalid("cupon")

	api.GetJSON("/api/puntos").AssertOK().AssertJSONCount("data.clientes", 1).AssertJSONCount("data.movimientos", 3)
	api.Get("/promociones").AssertOK().AssertInertia("Promociones/Index")
	api.Get("/cupones").AssertOK().AssertInertia("Cupones/Index")
	api.Get("/puntos").AssertOK().AssertInertia("Puntos/Index")
}

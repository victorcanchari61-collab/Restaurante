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

func TestSalonPrivadoSeReservaEnteroSinCrucesNiExcesoDeAforo(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "mesa.list", "area.create", "area.edit",
		"reserva.list", "reserva.create", "reserva.edit", "reserva.estado")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	ctx := client.Context()
	areasRuta := "/api/sucursales/" + itoa(sucursal.ID) + "/areas"

	// "Piso 2" agrupa sus salones privados; un salón pide su aforo.
	api.PostJSON(areasRuta, map[string]any{"nombre": "Piso 2", "orden": 2, "activo": true}).AssertCreated()
	piso, err := model.Query[models.Area]().WhereEq("nombre", "Piso 2").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(areasRuta, map[string]any{"nombre": "Privado 1", "activo": true, "privado": true, "padre_id": piso.ID}).
		AssertInvalid("capacidad")
	api.PostJSON(areasRuta, map[string]any{
		"nombre": "Privado 1", "activo": true, "privado": true, "capacidad": 20, "alquiler": "300", "consumo_minimo": "1000",
		"padre_id": piso.ID,
	}).AssertCreated().AssertJSONPath("data.privado", true).AssertJSONPath("data.capacidad", 20)
	salon, err := model.Query[models.Area]().WhereEq("nombre", "Privado 1").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(areasRuta, map[string]any{"nombre": "Rincón", "activo": true, "padre_id": salon.ID}).
		AssertInvalidMessage("padre_id", "Esa área ya está dentro de otra; elige la de arriba.")
	api.PutJSON("/api/areas/"+itoa(piso.ID), map[string]any{"nombre": "Piso 2", "activo": true, "padre_id": salon.ID}).
		AssertInvalid("padre_id")
	api.PostJSON("/api/sucursales/"+itoa(client.Create(factories.Sucursal).ID)+"/areas",
		map[string]any{"nombre": "Ajena", "activo": true, "padre_id": piso.ID}).
		AssertInvalidMessage("padre_id", "Esa área no es de esta sucursal.")
	mesa := crearMesa(t, client, salon.ID, "P1")

	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reservas"
	manana := date.Of(models.Ahora()).AddDays(1).String()
	reserva := map[string]any{"nombre": "Empresa SAC", "personas": 25, "fecha": manana, "hora": "20:00", "area_id": salon.ID}
	api.PostJSON(ruta, reserva).AssertInvalidMessage("hora_fin", "Indica hasta qué hora es la reserva del salón.")
	reserva["hora_fin"] = "23:30"
	api.PostJSON(ruta, reserva).AssertInvalidMessage("personas", "El salón Privado 1 recibe hasta 20 personas.")
	reserva["personas"] = 18
	reserva["area_id"] = piso.ID
	api.PostJSON(ruta, reserva).AssertInvalidMessage("area_id", "Esa área no es un salón privado.")
	reserva["area_id"], reserva["mesa_id"] = salon.ID, mesa.ID
	api.PostJSON(ruta, reserva).AssertInvalidMessage("area_id", "Una reserva es de una mesa o de un salón, no de los dos.")
	delete(reserva, "mesa_id")
	api.PostJSON(ruta, reserva).AssertCreated().
		AssertJSONPath("data.area_id", float64(salon.ID)).AssertJSONPath("data.hora_fin", "23:30")

	// El salón no se cruza consigo mismo ni con reservas de sus mesas; pasada la medianoche, sigue.
	cruce := map[string]any{"nombre": "Ana", "personas": 10, "fecha": manana, "hora": "22:00", "hora_fin": "01:00", "area_id": salon.ID}
	api.PostJSON(ruta, cruce).
		AssertInvalidMessage("area_id", "El salón Privado 1 ya está reservado de 20:00 a 23:30 (Empresa SAC).")
	cruce["hora"] = "23:30"
	api.PostJSON(ruta, cruce).AssertCreated()
	api.PostJSON(ruta, map[string]any{"nombre": "Luis", "personas": 2, "fecha": manana, "hora": "19:00", "mesa_id": mesa.ID}).
		AssertInvalidMessage("mesa_id", "Esa mesa está en el salón Privado 1, reservado de 20:00 a 23:30 (Empresa SAC).")
	api.PostJSON(ruta, map[string]any{"nombre": "Luis", "personas": 2, "fecha": manana, "hora": "17:00", "mesa_id": mesa.ID}).
		AssertCreated().AssertJSONPath("data.hora_fin", "19:00")
	api.PostJSON(ruta, map[string]any{"nombre": "Rosa", "personas": 5, "fecha": manana, "hora": "18:00", "hora_fin": "19:30", "area_id": salon.ID}).
		AssertInvalidMessage("area_id", "La mesa P1 de ese salón ya está reservada de 17:00 a 19:00 (Luis).")

	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/salones?fecha="+manana).AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.padre.nombre", "Piso 2").AssertJSONCount("data.0.reservas", 3)
	api.GetJSON(ruta+"?fecha="+manana).AssertOK().AssertJSONPath("data.1.area.nombre", "Privado 1")

	// Hoy: al confirmar, las mesas del salón quedan reservadas; al llegar, se liberan para atenderlos.
	api.PostJSON(ruta, map[string]any{"nombre": "Boda", "personas": 15, "fecha": date.Of(models.Ahora()).String(),
		"hora": "23:59", "hora_fin": "03:00", "area_id": salon.ID}).AssertCreated()
	boda, err := model.Query[models.Reserva]().WhereEq("nombre", "Boda").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	estado := "/api/reservas/" + itoa(boda.ID) + "/estado"
	api.PutJSON(estado, map[string]any{"estado": "confirmada"}).AssertOK()
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": models.MesaReservada})
	api.PutJSON(estado, map[string]any{"estado": "sentada"}).AssertOK()
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": models.MesaLibre})
}

func TestCategoriasDeReservaFiltranYResumen(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "reserva.list", "reserva.create", "reserva.estado",
		"reservacategoria.create", "reservacategoria.edit", "reservacategoria.delete")
	recepcion := userWithRole(t, client, "Recepción", "reserva.list")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	ctx := client.Context()
	categorias := "/api/sucursales/" + itoa(sucursal.ID) + "/reserva-categorias"

	// Vienen las de siempre; se agregan otras sin repetir nombre.
	api.GetJSON(categorias).AssertOK().AssertJSONCount("data.categorias", 5)
	api.PostJSON("/api/reserva-categorias", map[string]any{"nombre": "Graduación", "color": "#123456", "activo": true}).
		AssertCreated()
	api.PostJSON("/api/reserva-categorias", map[string]any{"nombre": "Graduación", "color": "azul", "activo": true}).
		AssertInvalid("nombre", "color")
	client.ActingAs(&recepcion).PostJSON("/api/reserva-categorias", map[string]any{"nombre": "VIP", "activo": true}).AssertForbidden()

	cumple, err := model.Query[models.ReservaCategoria]().WhereEq("nombre", "Cumpleaños").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	corporativo, err := model.Query[models.ReservaCategoria]().WhereEq("nombre", "Corporativo").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reservas"
	manana := date.Of(models.Ahora()).AddDays(1).String()
	for i, c := range []models.ReservaCategoria{cumple, cumple, corporativo} {
		api.PostJSON(ruta, map[string]any{"nombre": "Cliente " + itoa(int64(i)), "personas": 4 + i, "fecha": manana,
			"hora": "20:00", "categoria_id": c.ID}).AssertCreated()
	}
	api.PostJSON(ruta, map[string]any{"nombre": "Sin", "personas": 2, "fecha": manana, "hora": "13:00", "categoria_id": 999999}).
		AssertInvalidMessage("categoria_id", "Esa categoría no existe.")
	primero, err := model.Query[models.Reserva]().WhereEq("nombre", "Cliente 0").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PutJSON("/api/reservas/"+itoa(primero.ID)+"/estado", map[string]any{"estado": "cancelada"}).AssertOK()

	api.GetJSON(ruta+"?fecha="+manana+"&categoria_id="+itoa(cumple.ID)).AssertOK().
		AssertJSONCount("data", 2).AssertJSONPath("data.0.categoria.nombre", "Cumpleaños")
	// En el mes: la cancelada no cuenta. Por nombre: Aniversario, Corporativo, Cumpleaños…
	periodo := "?desde=" + manana + "&hasta=" + manana
	api.GetJSON(categorias+periodo).AssertOK().
		AssertJSONPath("data.categorias.2.nombre", "Cumpleaños").
		AssertJSONPath("data.categorias.2.reservas", 1).AssertJSONPath("data.categorias.2.personas", 5).
		AssertJSONPath("data.categorias.1.reservas", 1).AssertJSONPath("data.sin_categoria.reservas", 0)

	api.DeleteJSON("/api/reserva-categorias/" + itoa(corporativo.ID)).AssertNoContent()
	client.AssertDatabaseHas("reservas", db.Values{"nombre": "Cliente 2", "categoria_id": nil})
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/reservas?fecha=" + manana).AssertOK().AssertInertia("Reservas/Index")
}

func TestAdelantoDeReservaSeAplicaAlCobrar(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "reserva.list", "reserva.create", "reserva.estado", "reserva.delete",
		"pedido.list", "pedido.create", "pedido.cobrar", "caja.list", "caja.abrir", "caja.cerrar")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	api := client.ActingAs(&admin)
	web := client.ActingAs(&admin).From("/caja")
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reservas"

	reserva := map[string]any{"nombre": "Ana", "personas": 2, "fecha": date.Of(models.Ahora()).String(), "hora": "23:59",
		"mesa_id": mesa.ID, "adelanto": "20"}
	api.PostJSON(ruta, reserva).AssertInvalidMessage("adelanto_metodo", "Indica cómo pagó el adelanto.")
	reserva["adelanto_metodo"] = "efectivo"
	api.PostJSON(ruta, reserva).
		AssertInvalidMessage("adelanto_metodo", "No hay caja abierta en esta sucursal: ábrela o recibe el adelanto por Yape, Plin…")
	client.AssertDatabaseCount("reservas", 0)

	web.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")
	caja, err := model.Query[models.Caja]().WhereEq("sucursal_id", sucursal.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(ruta, reserva).AssertCreated().AssertJSONPath("data.adelanto_estado", "pendiente")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "ingreso", "monto": "20.00"})
	ana, err := model.Query[models.Reserva]().WhereEq("nombre", "Ana").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/reservas/" + itoa(ana.ID)).AssertInvalid("adelanto")
	api.PutJSON("/api/reservas/"+itoa(ana.ID)+"/estado", map[string]any{"estado": "sentada"}).AssertOK()

	// El mozo atiende la mesa: dos lomos de S/ 25.
	web.PostJSON("/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertRedirectContains("/pedidos/")
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pedidoRuta := "/pedidos/" + itoa(pedido.ID)
	web.PostJSON(pedidoRuta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 2}}})
	api.GetJSON(pedidoRuta+"/descuentos").AssertOK().AssertJSONPath("data.adelanto.reserva_id", float64(ana.ID))

	// Se cobra lo que falta: 50 - 20 de adelanto.
	web.PostJSON(pedidoRuta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "efectivo", "monto": "50"}}}).
		AssertInvalid("pagos")
	web.PostJSON(pedidoRuta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "efectivo", "monto": "30"}}}).
		AssertRedirect("/caja")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "estado": models.PedidoPagado, "total": "50.00"})
	client.AssertDatabaseHas("pagos", db.Values{"pedido_id": pedido.ID, "metodo": models.PagoAdelantoReserva, "monto": "20.00"})
	client.AssertDatabaseHas("pagos", db.Values{"pedido_id": pedido.ID, "metodo": "efectivo", "monto": "30.00"})
	client.AssertDatabaseHas("reservas", db.Values{"id": ana.ID, "adelanto_estado": "aplicado", "pedido_id": pedido.ID})

	// En el cajón: 100 de fondo + 20 del adelanto + 30 del cobro; el adelanto no se cuenta dos veces.
	turno, err := model.Query[models.Pago]().WhereEq("caja_id", caja.ID).Get(ctx)
	if err != nil || len(turno) != 2 {
		t.Fatalf("pagos del turno: %v %v", len(turno), err)
	}
	web.PostJSON("/cajas/"+itoa(caja.ID)+"/cierre", map[string]any{"monto_contado": "150"}).AssertRedirect("/caja")
	cerrada, err := model.Query[models.Caja]().WhereEq("id", caja.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if cerrada.MontoEsperado == nil || cerrada.MontoEsperado.Cmp(numeric.MustParse("150")) != 0 {
		t.Fatalf("esperado %v, quería 150", cerrada.MontoEsperado)
	}
}

func TestReservaCanceladaConAdelantoSeDevuelveOSeRetiene(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "reserva.list", "reserva.create", "reserva.edit", "reserva.estado",
		"caja.abrir")
	sucursal := client.Create(factories.Sucursal)
	ctx := client.Context()
	bcp := models.Cuenta{Nombre: "BCP", Tipo: "banco", Activo: true}
	if err := model.Create(ctx, &bcp); err != nil {
		t.Fatal(err)
	}
	yape := models.MedioCobro{SucursalID: sucursal.ID, Metodo: "yape", Nombre: "Yape 987", CuentaID: bcp.ID, Activo: true}
	if err := model.Create(ctx, &yape); err != nil {
		t.Fatal(err)
	}
	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reservas"
	manana := date.Of(models.Ahora()).AddDays(1).String()

	// Por Yape, el adelanto entra a la cuenta de su medio.
	api.PostJSON(ruta, map[string]any{"nombre": "Ana", "personas": 2, "fecha": manana, "hora": "20:00",
		"adelanto": "50", "adelanto_metodo": "yape", "adelanto_operacion": "111 222"}).AssertCreated().
		AssertJSONPath("data.adelanto_medio_cobro_id", float64(yape.ID))
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"cuenta_id": bcp.ID, "tipo": "ingreso", "origen": "reserva",
		"monto": "50.00", "operacion": "111222"})
	ana, err := model.Query[models.Reserva]().WhereEq("nombre", "Ana").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	estado := "/api/reservas/" + itoa(ana.ID) + "/estado"
	api.PutJSON(estado, map[string]any{"estado": "cancelada"}).
		AssertInvalidMessage("adelanto", "Indica si el adelanto se devuelve o se retiene.")
	api.PutJSON(estado, map[string]any{"estado": "cancelada", "adelanto": "devolver"}).AssertOK().
		AssertJSONPath("data.adelanto_estado", "devuelto")
	client.AssertDatabaseHas("cuenta_movimientos", db.Values{"cuenta_id": bcp.ID, "tipo": "egreso", "origen": "reserva", "monto": "50.00"})

	// Registrado al editar y en efectivo, entra a la caja; si no viene, el local lo retiene.
	api.PostJSON(ruta, map[string]any{"nombre": "Luis", "personas": 2, "fecha": manana, "hora": "21:00"}).AssertCreated()
	luis, err := model.Query[models.Reserva]().WhereEq("nombre", "Luis").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"})
	editar := map[string]any{"nombre": "Luis", "personas": 3, "fecha": manana, "hora": "21:00", "adelanto": "30", "adelanto_metodo": "efectivo"}
	api.PutJSON("/api/reservas/"+itoa(luis.ID), editar).AssertOK().AssertJSONPath("data.adelanto_estado", "pendiente")
	editar["adelanto"] = "99"
	api.PutJSON("/api/reservas/"+itoa(luis.ID), editar).AssertOK()
	client.AssertDatabaseHas("reservas", db.Values{"id": luis.ID, "adelanto": "30.00", "personas": 3})
	client.AssertDatabaseCount("caja_movimientos", 1)
	api.PutJSON("/api/reservas/"+itoa(luis.ID)+"/estado", map[string]any{"estado": "no_vino", "adelanto": "retener"}).AssertOK().
		AssertJSONPath("data.adelanto_estado", "retenido")
	client.AssertDatabaseCount("caja_movimientos", 1)
}

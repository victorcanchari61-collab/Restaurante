package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestCompraAlContadoEntraAlStockYSaleDeLaCaja(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"proveedor.list", "proveedor.create", "proveedor.delete", "compra.list", "compra.create", "compra.pagar", "compra.anular")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	ctx := client.Context()

	api.PostJSON("/api/proveedores", map[string]any{"tipo_doc": "ruc", "num_doc": "123", "razon_social": "X", "rubro": "carnes"}).
		AssertInvalid("num_doc")
	api.PostJSON("/api/proveedores", map[string]any{
		"tipo_doc": "ruc", "num_doc": "20123456789", "razon_social": "Carnes del Sur SAC", "rubro": "carnes",
		"dias_credito": 15, "activo": true, "sucursales": []int64{sucursal.ID},
	}).AssertCreated()
	api.PostJSON("/api/proveedores", map[string]any{"tipo_doc": "ruc", "num_doc": "20123456789", "razon_social": "Otra", "rubro": "carnes"}).
		AssertInvalid("num_doc")
	proveedor, err := model.Query[models.Proveedor]().WhereEq("num_doc", "20123456789").First(ctx)
	if err != nil {
		t.Fatal(err)
	}

	pollo := models.Insumo{Nombre: "Pollo", Categoria: "cocina", Unidad: "kg", Perecible: true, Activo: true}
	if err := model.Create(ctx, &pollo); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Insumos, sucursal.ID, pollo.ID)
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta, MontoInicial: numeric.FromInt(200)}
	if err := model.Create(ctx, &caja); err != nil {
		t.Fatal(err)
	}

	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/compras"
	manana := date.Of(models.Ahora()).AddDays(5).String()
	compra := map[string]any{
		"proveedor_id": proveedor.ID, "tipo_doc": "factura", "numero": "f001-77", "condicion": "contado",
		"metodo": "efectivo", "desde_caja": true,
		"items": []map[string]any{
			{"insumo_id": pollo.ID, "cantidad": "10", "costo": "9.5", "vence_en": manana},
			{"descripcion": "Licuadora", "unidad": "und", "cantidad": "1", "costo": "250"},
		},
	}
	api.PostJSON(ruta, map[string]any{"tipo_doc": "factura", "condicion": "credito", "items": []map[string]any{}}).
		AssertInvalid("proveedor_id", "numero", "items")
	api.PostJSON(ruta, map[string]any{
		"tipo_doc": "ninguno", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"insumo_id": pollo.ID, "cantidad": "1", "costo": "9"}},
	}).AssertInvalidMessage("items.0.vence_en", "Es perecible: indica su vencimiento.")

	api.PostJSON(ruta, compra).AssertCreated().
		AssertJSONPath("data.total", "345.00").
		AssertJSONPath("data.pagado", "345.00").
		AssertJSONPath("data.numero", "F001-77")
	api.PostJSON(ruta, compra).AssertInvalidMessage("numero", "Ese comprobante de este proveedor ya está registrado.")

	registrada, err := model.Query[models.Compra]().WhereEq("numero", "F001-77").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": pollo.ID, "sucursal_id": sucursal.ID, "cantidad": "10.000"})
	client.AssertDatabaseHas("insumos", db.Values{"id": pollo.ID, "costo": "9.5000"})
	client.AssertDatabaseHas("activos", db.Values{"sucursal_id": sucursal.ID, "nombre": "Licuadora", "estado": "bueno"})
	client.AssertDatabaseHas("caja_movimientos", db.Values{
		"caja_id": caja.ID, "tipo": "egreso", "monto": "345.00", "concepto": "Pago compra #" + itoa(registrada.ID) + " · Carnes del Sur SAC",
	})
	api.PostJSON("/api/compras/"+itoa(registrada.ID)+"/pagos", map[string]any{"metodo": "efectivo", "monto": "1"}).
		AssertInvalid("monto")
	api.DeleteJSON("/api/proveedores/" + itoa(proveedor.ID)).AssertInvalid("proveedor")

	// Anulada: el pollo sale, la licuadora se da de baja y el efectivo vuelve a la caja abierta.
	anular := "/api/compras/" + itoa(registrada.ID) + "/anulacion"
	api.PostJSON(anular, map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(anular, map[string]any{"motivo": "Registrada dos veces"}).AssertOK().AssertJSONPath("data.estado", "anulada")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": pollo.ID, "sucursal_id": sucursal.ID, "cantidad": "0.000"})
	client.AssertDatabaseHas("activos", db.Values{"nombre": "Licuadora", "estado": "baja"})
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "ingreso", "monto": "345.00"})
	api.PostJSON(anular, map[string]any{"motivo": "Otra vez"}).AssertInvalid("motivo")

	// Al contado en partes: S/ 5 en efectivo de la caja y el resto con tarjeta, sin pasar por la caja.
	partida := map[string]any{
		"tipo_doc": "ninguno", "condicion": "contado", "items": []map[string]any{{"descripcion": "Ollas", "unidad": "und", "cantidad": "2", "costo": "10"}},
		"pagos": []map[string]any{{"metodo": "efectivo", "monto": "5", "desde_caja": true}, {"metodo": "tarjeta", "monto": "10"}},
	}
	api.PostJSON(ruta, partida).AssertInvalidMessage("pagos", "Los pagos suman S/ 15.00 y el total es S/ 20.00.")
	partida["pagos"].([]map[string]any)[1]["monto"] = "15"
	api.PostJSON(ruta, partida).AssertCreated().AssertJSONPath("data.pagado", "20.00")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "5.00"})
	client.AssertDatabaseHas("compra_pagos", db.Values{"metodo": "tarjeta", "monto": "15.00", "caja_movimiento_id": nil})
	api.PostJSON(ruta, map[string]any{
		"tipo_doc": "ninguno", "condicion": "credito", "proveedor_id": proveedor.ID,
		"items": []map[string]any{{"descripcion": "Vasos", "unidad": "und", "cantidad": "1", "costo": "5"}},
		"pagos": []map[string]any{{"metodo": "efectivo", "monto": "5"}},
	}).AssertInvalidMessage("pagos", "Solo el pago al contado se divide en partes.")

	api.Get("/compras").AssertRedirectContains("/compras")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/compras").AssertOK().AssertInertia("Compras/Index")
	api.Get("/proveedores").AssertOK().AssertInertia("Proveedores/Index")
}

func TestCompraAlCreditoQuedaComoDeudaHastaPagarla(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "compra.list", "compra.create", "compra.pagar")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	ctx := client.Context()

	proveedor := models.Proveedor{TipoDoc: "otro", RazonSocial: "Distribuidora Lima", Rubro: "bebidas", DiasCredito: 30, Activo: true}
	if err := model.Create(ctx, &proveedor); err != nil {
		t.Fatal(err)
	}
	gaseosa := models.Insumo{Nombre: "Gaseosa 500 ml", Categoria: "bebidas", Unidad: "und", Activo: true}
	if err := model.Create(ctx, &gaseosa); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Proveedores, sucursal.ID, proveedor.ID)
	asignar(t, client, catalogo.Insumos, sucursal.ID, gaseosa.ID)

	hoy := date.Of(models.Ahora())
	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/compras", map[string]any{
		"proveedor_id": proveedor.ID, "tipo_doc": "boleta", "condicion": "credito", "desde_caja": true,
		"items": []map[string]any{{"insumo_id": gaseosa.ID, "cantidad": "48", "costo": "2.5"}},
	}).AssertInvalid("desde_caja")
	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/compras", map[string]any{
		"proveedor_id": proveedor.ID, "tipo_doc": "boleta", "condicion": "credito",
		"items": []map[string]any{{"insumo_id": gaseosa.ID, "cantidad": "48", "costo": "2.5"}},
	}).AssertCreated().
		AssertJSONPath("data.total", "120.00").
		AssertJSONPath("data.pagado", "0.00").
		AssertJSONPath("data.vence_en", hoy.AddDays(30).String())

	compra, err := model.Query[models.Compra]().WhereEq("proveedor_id", proveedor.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pagos := "/api/compras/" + itoa(compra.ID) + "/pagos"
	api.PostJSON(pagos, map[string]any{"metodo": "yape", "monto": "121"}).AssertInvalid("monto")
	api.PostJSON(pagos, map[string]any{"metodo": "yape", "monto": "50", "desde_caja": true}).AssertInvalid("desde_caja")
	api.PostJSON(pagos, map[string]any{"metodo": "efectivo", "monto": "50", "desde_caja": true}).
		AssertInvalidMessage("desde_caja", "No hay caja abierta en esta sucursal.")
	api.PostJSON(pagos, map[string]any{"metodo": "yape", "monto": "50"}).AssertCreated()
	api.PostJSON(pagos, map[string]any{"metodo": "transferencia", "monto": "70"}).AssertCreated()
	api.GetJSON("/api/compras/"+itoa(compra.ID)).AssertOK().
		AssertJSONPath("data.pagado", "120.00").
		AssertJSONCount("data.pagos", 2)
}

func TestClientesSeRegistranYNoSeBorranConPedidos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "cliente.list", "cliente.create", "cliente.edit", "cliente.delete")
	api := client.ActingAs(&admin)

	api.PostJSON("/api/clientes", map[string]any{"tipo_doc": "dni", "num_doc": "123", "nombre": "Ana"}).AssertInvalid("num_doc")
	api.PostJSON("/api/clientes", map[string]any{"tipo_doc": "ruc", "nombre": "Sin RUC"}).AssertInvalid("num_doc")
	api.PostJSON("/api/clientes", map[string]any{
		"tipo_doc": "dni", "num_doc": "45678912", "nombre": "Ana Torres", "telefono": "987654321", "activo": true,
	}).AssertCreated()
	api.PostJSON("/api/clientes", map[string]any{"tipo_doc": "dni", "num_doc": "45678912", "nombre": "Otra"}).
		AssertInvalidMessage("num_doc", "Ya hay un cliente con ese documento.")
	api.PostJSON("/api/clientes", map[string]any{"tipo_doc": "otro", "nombre": "Vecino del 3", "activo": true}).AssertCreated()

	ana, err := model.Query[models.Cliente]().WhereEq("num_doc", "45678912").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PutJSON("/api/clientes/"+itoa(ana.ID), map[string]any{
		"tipo_doc": "dni", "num_doc": "45678912", "nombre": "Ana Torres", "direccion": "Av. Larco 345", "activo": true,
	}).AssertOK().AssertJSONPath("data.direccion", "Av. Larco 345")
	api.GetJSON("/api/clientes").AssertOK().AssertJSONCount("data", 2)

	sucursal := client.Create(factories.Sucursal)
	pedido := models.Pedido{SucursalID: sucursal.ID, UserID: admin.ID, Tipo: models.PedidoParaLlevar, Estado: models.PedidoAbierto, Personas: 1, ClienteID: &ana.ID}
	if err := model.Create(client.Context(), &pedido); err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/clientes/" + itoa(ana.ID)).AssertInvalid("cliente")
	api.Get("/clientes").AssertOK().AssertInertia("Clientes/Index")
}

func TestGastoDesdeLaCajaYSuAnulacion(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "gasto.list", "gasto.create", "gasto.anular")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/gastos"

	api.PostJSON(ruta, map[string]any{"categoria": "casino", "concepto": "", "monto": "0", "metodo": "cheque"}).
		AssertInvalid("categoria", "concepto", "metodo")
	luz := map[string]any{"categoria": "servicios", "concepto": "Recibo de luz", "monto": "180.50", "metodo": "efectivo", "desde_caja": true}
	api.PostJSON(ruta, luz).AssertInvalidMessage("desde_caja", "No hay caja abierta en esta sucursal.")

	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(client.Context(), &caja); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(ruta, luz).AssertCreated().AssertJSONPath("data.monto", "180.50")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "180.50", "concepto": "Gasto: Recibo de luz"})
	api.PostJSON(ruta, map[string]any{"categoria": "alquiler", "concepto": "Alquiler", "monto": "2500", "metodo": "transferencia"}).
		AssertCreated()
	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 2)

	gasto, err := model.Query[models.Gasto]().WhereEq("concepto", "Recibo de luz").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	anular := "/api/gastos/" + itoa(gasto.ID) + "/anulacion"
	api.PostJSON(anular, map[string]any{"motivo": "Duplicado"}).AssertOK().AssertJSONPath("data.estado", "anulado")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "ingreso", "monto": "180.50"})
	api.PostJSON(anular, map[string]any{"motivo": "Otra vez"}).AssertInvalid("motivo")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/gastos").AssertOK().AssertInertia("Gastos/Index")
}

package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosTraslado = []string{
	"traslado.list", "traslado.create", "traslado.recibir", "traslado.anular", "stock.list", "stock.movimiento",
}

// entradaConLote ingresa stock con su costo, vencimiento y código de lote.
func entradaConLote(t *testing.T, api *laraveltest.Client, sucursalID int64, insumo models.Insumo, cantidad, costo, vence, codigo string) models.InsumoLote {
	t.Helper()
	api.PostJSON("/api/sucursales/"+itoa(sucursalID)+"/inventario-movimientos", map[string]any{
		"insumo_id": insumo.ID, "tipo": "entrada", "cantidad": cantidad, "costo": costo, "vence_en": vence, "codigo": codigo,
	}).AssertCreated()
	lote, err := model.Query[models.InsumoLote]().
		WhereEq("sucursal_id", sucursalID).WhereEq("insumo_id", insumo.ID).OrderByDesc("id").First(api.Context())
	if err != nil {
		t.Fatal(err)
	}

	return lote
}

func ultimoTraslado(t *testing.T, client *laraveltest.Client) models.Traslado {
	t.Helper()
	traslado, err := model.Query[models.Traslado]().OrderByDesc("id").With("items").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return traslado
}

func TestTrasladoSaleDelOrigenAlCostoDeSusLotesYEntraAlDestino(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, centro.ID, arroz.ID)
	api := client.ActingAs(&admin)
	entradaConLote(t, api, centro.ID, arroz, "10", "4", "2999-01-10", "L1")
	l2 := entradaConLote(t, api, centro.ID, arroz, "5", "6", "2999-01-05", "L2")
	ruta := "/api/sucursales/" + itoa(centro.ID) + "/traslados"
	item := func(cantidad string) []map[string]any {
		return []map[string]any{{"insumo_id": arroz.ID, "cantidad": cantidad}}
	}

	api.PostJSON(ruta, map[string]any{"destino_id": centro.ID, "items": item("1")}).AssertInvalid("destino_id")
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "items": []map[string]any{}}).AssertInvalid("items")
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "items": item("0")}).AssertInvalid("items.0.cantidad")
	tomate := insumoConCosto(t, client, "Tomate", "kg", "3")
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "items": []map[string]any{{"insumo_id": tomate.ID, "cantidad": "1"}}}).
		AssertInvalidMessage("items.0.insumo_id", catalogo.Insumos.NoAsignado())

	// Sin stock suficiente no se envía ni queda un borrador a medias.
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "enviar": true, "items": item("20")}).
		AssertInvalidMessage("items.0.cantidad", "Solo hay 15 kg de Arroz.")
	client.AssertDatabaseCount("traslados", 0)

	// El borrador no toca el stock ni lo ve el destino.
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "nota": "Para el finde", "items": item("8")}).
		AssertCreated().
		AssertJSONPath("data.estado", models.TrasladoBorrador).
		AssertJSONPath("data.destino.nombre", norte.Nombre).
		AssertJSONPath("data.items.0.insumo.nombre", "Arroz")
	traslado := ultimoTraslado(t, client)
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": centro.ID, "cantidad": "15.000"})
	enNorte := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	asignarSucursal(t, client, &enNorte, norte.ID)
	deNorte := client.ActingAs(&enNorte)
	enTraslado := "/api/traslados/" + itoa(traslado.ID)
	deNorte.GetJSON(enTraslado).AssertNotFound()
	deNorte.GetJSON("/api/sucursales/"+itoa(norte.ID)+"/traslados").AssertOK().AssertJSONCount("data", 0)

	// Al enviar sale primero lo que vence antes: 5 kg a S/ 6 y 3 kg a S/ 4 → S/ 42, S/ 5.25 el kg.
	api.PostJSON(enTraslado+"/envio", nil).AssertOK().
		AssertJSONPath("data.estado", models.TrasladoEnviado).
		AssertJSONPath("data.total", "42.00").
		AssertJSONPath("data.items.0.costo", "5.2500").
		AssertJSONPath("data.items.0.vence_en", "2999-01-05")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": centro.ID, "cantidad": "7.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{"id": l2.ID, "cantidad": "0.000"})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"sucursal_id": centro.ID, "insumo_id": arroz.ID, "tipo": models.MovTraslado, "cantidad": "-8.000", "saldo": "7.000",
		"motivo": "Traslado #" + itoa(traslado.ID) + " a " + norte.Nombre,
	})
	api.PostJSON(enTraslado+"/envio", nil).AssertInvalid("traslado")

	// El destino lo ve, pero no lo envía ni lo anula; el origen no lo recibe.
	deNorte.GetJSON("/api/sucursales/"+itoa(norte.ID)+"/traslados").AssertOK().AssertJSONCount("data", 1)
	deNorte.PostJSON(enTraslado+"/anulacion", map[string]any{"motivo": "No"}).
		AssertInvalidMessage("traslado", "Esto lo hace la sucursal de origen.")
	enCentro := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	asignarSucursal(t, client, &enCentro, centro.ID)
	client.ActingAs(&enCentro).PostJSON(enTraslado+"/recepcion", nil).
		AssertInvalidMessage("traslado", "La recepción la confirma la sucursal de destino.")

	// Llegan 7 de 8 kg: entra lo que llegó, al costo con que salió, y falta 1 kg (S/ 5.25).
	itemID := traslado.Items[0].ID
	deNorte.PostJSON(enTraslado+"/recepcion", map[string]any{"items": []map[string]any{{"id": itemID, "cantidad_recibida": "9"}}}).
		AssertInvalidMessage("items.0.cantidad_recibida", "No puede llegar más de lo enviado (8).")
	deNorte.PostJSON(enTraslado+"/recepcion", map[string]any{
		"nota": "Un saco roto", "items": []map[string]any{{"id": itemID, "cantidad_recibida": "7"}},
	}).AssertOK().
		AssertJSONPath("data.estado", models.TrasladoRecibido).
		AssertJSONPath("data.faltante", "5.25").
		AssertJSONPath("data.nota_recepcion", "Un saco roto").
		AssertJSONPath("data.items.0.cantidad_recibida", "7.000")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": norte.ID, "cantidad": "7.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": centro.ID, "cantidad": "7.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{
		"insumo_id": arroz.ID, "sucursal_id": norte.ID, "cantidad": "7.000", "costo": "5.2500", "vence_en": "2999-01-05",
	})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"sucursal_id": norte.ID, "tipo": models.MovTraslado, "cantidad": "7.000",
		"motivo": "Traslado #" + itoa(traslado.ID) + " de " + centro.Nombre,
	})
	client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": arroz.ID, "sucursal_id": norte.ID})

	deNorte.PostJSON(enTraslado+"/recepcion", nil).AssertInvalid("traslado")
	api.PostJSON(enTraslado+"/anulacion", map[string]any{"motivo": "Tarde"}).AssertInvalid("motivo")
}

func TestTrasladoAnuladoDevuelveElStockAlOrigen(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	aceite := insumoConCosto(t, client, "Aceite", "l", "10")
	asignar(t, client, catalogo.Insumos, centro.ID, aceite.ID)
	api := client.ActingAs(&admin)
	l1 := entradaConLote(t, api, centro.ID, aceite, "6", "9", "2999-02-01", "A1")
	l2 := entradaConLote(t, api, centro.ID, aceite, "4", "11", "2999-03-01", "A2")
	ruta := "/api/sucursales/" + itoa(centro.ID) + "/traslados"

	// Del lote elegido, aunque no sea el que vence antes; si no alcanza, 422.
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "enviar": true, "items": []map[string]any{
		{"insumo_id": aceite.ID, "lote_id": l2.ID, "cantidad": "5"},
	}}).AssertInvalidMessage("items.0.cantidad", "El lote elegido solo tiene 4 l.")
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "enviar": true, "items": []map[string]any{
		{"insumo_id": aceite.ID, "lote_id": l1.ID + 999999, "cantidad": "1"},
	}}).AssertInvalid("items.0.lote_id")
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "enviar": true, "items": []map[string]any{
		{"insumo_id": aceite.ID, "lote_id": l2.ID, "cantidad": "3"},
	}}).AssertCreated().
		AssertJSONPath("data.estado", models.TrasladoEnviado).
		AssertJSONPath("data.total", "33.00").
		AssertJSONPath("data.items.0.codigo", "A2")
	traslado := ultimoTraslado(t, client)
	client.AssertDatabaseHas("insumo_lotes", db.Values{"id": l1.ID, "cantidad": "6.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{"id": l2.ID, "cantidad": "1.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": aceite.ID, "sucursal_id": centro.ID, "cantidad": "7.000"})

	enTraslado := "/api/traslados/" + itoa(traslado.ID)
	api.PostJSON(enTraslado+"/anulacion", map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(enTraslado+"/anulacion", map[string]any{"motivo": "Se canceló el pedido"}).AssertOK().
		AssertJSONPath("data.estado", models.TrasladoAnulado).
		AssertJSONPath("data.motivo_anulacion", "Se canceló el pedido")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": aceite.ID, "sucursal_id": centro.ID, "cantidad": "10.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{
		"sucursal_id": centro.ID, "insumo_id": aceite.ID, "cantidad": "3.000", "costo": "11.0000", "codigo": "A2",
	})
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"sucursal_id": centro.ID, "tipo": models.MovTraslado, "cantidad": "3.000", "motivo": "Anulación del traslado #" + itoa(traslado.ID),
	})
	client.AssertDatabaseMissing("insumo_stocks", db.Values{"insumo_id": aceite.ID, "sucursal_id": norte.ID})
	api.PostJSON(enTraslado+"/recepcion", nil).AssertInvalid("traslado")

	// Un borrador se anula sin mover stock.
	api.PostJSON(ruta, map[string]any{"destino_id": norte.ID, "items": []map[string]any{{"insumo_id": aceite.ID, "cantidad": "2"}}}).
		AssertCreated()
	borrador := ultimoTraslado(t, client)
	api.PostJSON("/api/traslados/"+itoa(borrador.ID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": aceite.ID, "sucursal_id": centro.ID, "cantidad": "10.000"})
	api.PostJSON("/api/traslados/"+itoa(borrador.ID)+"/envio", nil).AssertInvalid("traslado")
}

func TestTrasladoAtiendeUnRequerimientoDeOtraSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	sur := client.Create(factories.Sucursal)
	arroz := insumoConCosto(t, client, "Arroz", "kg", "4")
	asignar(t, client, catalogo.Insumos, centro.ID, arroz.ID)
	api := client.ActingAs(&admin)
	entradaConLote(t, api, centro.ID, arroz, "10", "4", "2999-01-10", "L1")
	pedido := crear(t, client, &models.Requerimiento{
		SucursalID: norte.ID, UserID: admin.ID, Estado: models.RequerimientoAprobado, Prioridad: models.PrioridadNormal,
	})
	itemPedido := crear(t, client, &models.RequerimientoItem{
		RequerimientoID: pedido.ID, InsumoID: &arroz.ID, Descripcion: "Arroz", Unidad: "kg",
		Cantidad: numeric.MustParse("3"), Costo: numeric.MustParse("4"),
	})
	ruta := "/api/sucursales/" + itoa(centro.ID) + "/traslados"
	items := []map[string]any{{"insumo_id": arroz.ID, "cantidad": "3"}}

	api.PostJSON(ruta, map[string]any{"requerimiento_id": pedido.ID, "destino_id": sur.ID, "items": items}).
		AssertInvalid("destino_id")

	// El destino es la sucursal del requerimiento; al enviar queda atendido.
	api.PostJSON(ruta, map[string]any{"requerimiento_id": pedido.ID, "enviar": true, "items": items}).AssertCreated().
		AssertJSONPath("data.destino_id", norte.ID)
	traslado := ultimoTraslado(t, client)
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAtendido, "atendido_por": admin.ID})
	client.AssertDatabaseHas("traslado_items", db.Values{"traslado_id": traslado.ID, "requerimiento_item_id": itemPedido.ID})

	// Ya atendido, otro traslado no lo atiende.
	api.PostJSON(ruta, map[string]any{"requerimiento_id": pedido.ID, "items": items}).AssertInvalid("requerimiento_id")

	// Anulado el envío, vuelve a estar aprobado; otro traslado lo atiende y al recibirse anota lo que llegó.
	api.PostJSON("/api/traslados/"+itoa(traslado.ID)+"/anulacion", map[string]any{"motivo": "Otro camión"}).AssertOK()
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAprobado, "atendido_por": nil})
	api.PostJSON(ruta, map[string]any{"requerimiento_id": pedido.ID, "enviar": true, "items": items}).AssertCreated()
	otro := ultimoTraslado(t, client)
	api.PostJSON("/api/traslados/"+itoa(otro.ID)+"/recepcion", map[string]any{
		"items": []map[string]any{{"id": otro.Items[0].ID, "cantidad_recibida": "2.5"}},
	}).AssertOK().AssertJSONPath("data.faltante", "2.00")
	client.AssertDatabaseHas("requerimiento_items", db.Values{"id": itemPedido.ID, "cantidad_recibida": "2.500"})
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAtendido})
}

func TestTrasladosPidenSesionYPermiso(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/traslados"
	client.GetJSON(ruta).AssertUnauthorized()

	cajero := userWithRole(t, client, models.RoleAdmin, "stock.list")
	client.ActingAs(&cajero).GetJSON(ruta).AssertForbidden()
	client.ActingAs(&cajero).PostJSON(ruta, map[string]any{}).AssertForbidden()

	admin := userWithRole(t, client, models.RoleAdmin, permisosTraslado...)
	client.ActingAs(&admin).Get("/sucursales/" + itoa(sucursal.ID) + "/traslados").
		AssertOK().AssertInertia("Traslados/Index")
}

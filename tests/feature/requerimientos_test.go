package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestRequerimientoSeRevisaApruebaYAtiende(t *testing.T) {
	client := tests.New(t)
	cocinero := userWithRole(t, client, models.RoleCocinero, "requerimiento.list", "requerimiento.create")
	administrador := userWithRole(t, client, models.RoleCajero, "requerimiento.list", "requerimiento.revisar")
	gerente := userWithRole(t, client, models.RoleAdmin,
		"requerimiento.list", "requerimiento.aprobar", "requerimiento.atender", "insumo.create", "stock.list")
	sucursal := client.Create(factories.Sucursal)

	api := client.ActingAs(&gerente)
	api.PostJSON("/api/insumos", map[string]any{
		"nombre": "Pollo", "categoria": "cocina", "unidad": "kg", "costo": "12", "perecible": true, "activo": true,
		"sucursales": []int64{sucursal.ID},
	}).AssertCreated()
	pollo, err := model.Query[models.Insumo]().WhereEq("nombre", "Pollo").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// Cocina pide 20 kg de pollo y una licuadora (un bien, sin insumo).
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/requerimientos"
	cocina := client.ActingAs(&cocinero)
	cocina.PostJSON(ruta, map[string]any{"items": []map[string]any{}}).AssertInvalid("items")
	cocina.PostJSON(ruta, map[string]any{"items": []map[string]any{{"cantidad": "1"}}}).AssertInvalid("items.0.descripcion")
	cocina.PostJSON(ruta, map[string]any{
		"prioridad": "urgente",
		"items": []map[string]any{
			{"insumo_id": pollo.ID, "cantidad": "20"},
			{"descripcion": "Licuadora industrial", "unidad": "und", "cantidad": "1", "costo": "350"},
		},
	}).AssertCreated().AssertJSONPath("data.estado", "pendiente").AssertJSONPath("data.total", "590.00")
	requerimiento, err := model.Query[models.Requerimiento]().WhereEq("sucursal_id", sucursal.ID).With("items").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	decision := "/api/requerimientos/" + itoa(requerimiento.ID) + "/decision"
	atencion := "/api/requerimientos/" + itoa(requerimiento.ID) + "/atencion"

	// Quien pide no puede revisar.
	cocina.PostJSON(decision, map[string]any{"aprobar": true}).AssertForbidden()

	// El administrador baja el pollo a 15 kg; como pide un bien, sube a gerencia.
	admin := client.ActingAs(&administrador)
	admin.PostJSON(decision, map[string]any{"aprobar": false}).AssertInvalid("motivo")
	admin.PostJSON(decision, map[string]any{
		"aprobar": true,
		"items":   []map[string]any{{"id": requerimiento.Items[0].ID, "cantidad": "15"}},
	}).AssertOK().AssertJSONPath("data.estado", "por_aprobar").AssertJSONPath("data.total", "530.00")
	admin.PostJSON(decision, map[string]any{"aprobar": true}).AssertForbidden()

	api.PostJSON(atencion, map[string]any{"items": []map[string]any{{"id": requerimiento.Items[0].ID, "cantidad": "15"}}}).
		AssertInvalidMessage("requerimiento", "Solo se atiende un requerimiento aprobado.")
	api.PostJSON(decision, map[string]any{"aprobar": true}).AssertOK().AssertJSONPath("data.estado", "aprobado")
	api.PostJSON(decision, map[string]any{"aprobar": true}).AssertInvalidMessage("requerimiento", "Este requerimiento ya fue resuelto.")

	// Llegan 14 kg; el pollo es perecible y pide su vencimiento.
	vence := date.Of(models.Ahora()).AddDays(2).String()
	api.PostJSON(atencion, map[string]any{"items": []map[string]any{{"id": requerimiento.Items[0].ID, "cantidad": "14"}}}).
		AssertInvalid("items.0.vence_en")
	api.PostJSON(atencion, map[string]any{"items": []map[string]any{
		{"id": requerimiento.Items[0].ID, "cantidad": "14", "vence_en": vence, "codigo": "L-1", "costo": "11.5"},
		{"id": requerimiento.Items[1].ID, "cantidad": "1"},
	}}).AssertOK().AssertJSONPath("data.estado", "atendido")

	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": pollo.ID, "sucursal_id": sucursal.ID, "cantidad": "14.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{"insumo_id": pollo.ID, "codigo": "L-1", "cantidad": "14.000", "vence_en": vence})
	client.AssertDatabaseHas("insumos", db.Values{"id": pollo.ID, "costo": "11.5000"})
	client.AssertDatabaseHas("requerimiento_items", db.Values{"id": requerimiento.Items[1].ID, "cantidad_recibida": "1.000"})

	// Vence en 2 días: el lote sale en el aviso de Stock.
	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/lotes").AssertOK().AssertJSONCount("data", 1)
}

func TestRequerimientoBaratoLoApruebaLaSucursal(t *testing.T) {
	client := tests.New(t)
	administrador := userWithRole(t, client, models.RoleCajero,
		"requerimiento.list", "requerimiento.create", "requerimiento.revisar")
	sucursal := client.Create(factories.Sucursal)
	insumo := models.Insumo{Nombre: "Arroz", Categoria: "cocina", Unidad: "kg", Activo: true}
	if err := model.Create(client.Context(), &insumo); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Insumos, sucursal.ID, insumo.ID)

	admin := client.ActingAs(&administrador)
	admin.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/requerimientos", map[string]any{
		"items": []map[string]any{{"insumo_id": insumo.ID, "cantidad": "10"}},
	}).AssertCreated()
	requerimiento, err := model.Query[models.Requerimiento]().WhereEq("sucursal_id", sucursal.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	admin.PostJSON("/api/requerimientos/"+itoa(requerimiento.ID)+"/decision", map[string]any{"aprobar": true}).
		AssertOK().AssertJSONPath("data.estado", "aprobado")

	// Rechazar uno nuevo deja el motivo.
	admin.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/requerimientos", map[string]any{
		"items": []map[string]any{{"insumo_id": insumo.ID, "cantidad": "5"}},
	}).AssertCreated()
	segundo, err := model.Query[models.Requerimiento]().WhereEq("sucursal_id", sucursal.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	admin.PostJSON("/api/requerimientos/"+itoa(segundo.ID)+"/decision", map[string]any{"aprobar": false, "motivo": "Hay stock"}).
		AssertOK().AssertJSONPath("data.estado", "rechazado").AssertJSONPath("data.motivo_rechazo", "Hay stock")

	admin.Get("/requerimientos").AssertRedirectContains("/requerimientos")
	admin.Get("/sucursales/" + itoa(sucursal.ID) + "/requerimientos").AssertOK().AssertInertia("Requerimientos/Index")
}

func TestLotesSeGastanPorVencimientoYSeDanDeBaja(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "stock.list", "stock.movimiento")
	sucursal := client.Create(factories.Sucursal)
	leche := models.Insumo{Nombre: "Leche", Categoria: "cocina", Unidad: "l", Perecible: true, Activo: true}
	if err := model.Create(client.Context(), &leche); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Insumos, sucursal.ID, leche.ID)

	api := client.ActingAs(&admin)
	movimientos := "/api/sucursales/" + itoa(sucursal.ID) + "/inventario-movimientos"
	hoy := date.Of(models.Ahora())
	api.PostJSON(movimientos, map[string]any{"insumo_id": leche.ID, "tipo": "entrada", "cantidad": "5"}).
		AssertInvalid("vence_en")
	api.PostJSON(movimientos, map[string]any{"insumo_id": leche.ID, "tipo": "entrada", "cantidad": "5", "vence_en": hoy.AddDays(-1).String()}).
		AssertInvalidMessage("vence_en", "Esa fecha ya pasó: no ingreses mercadería vencida.")
	api.PostJSON(movimientos, map[string]any{"insumo_id": leche.ID, "tipo": "entrada", "cantidad": "5", "vence_en": hoy.AddDays(10).String(), "codigo": "TARDE"}).
		AssertCreated()
	api.PostJSON(movimientos, map[string]any{"insumo_id": leche.ID, "tipo": "entrada", "cantidad": "3", "vence_en": hoy.AddDays(1).String(), "codigo": "PRONTO"}).
		AssertCreated()

	// Salen 4 l: primero los 3 del lote que vence mañana y luego 1 del otro.
	api.PostJSON(movimientos, map[string]any{"insumo_id": leche.ID, "tipo": "salida", "cantidad": "4", "motivo": "Postres"}).
		AssertCreated().AssertJSONPath("data.saldo", "4.000")
	client.AssertDatabaseHas("insumo_lotes", db.Values{"codigo": "PRONTO", "cantidad": "0.000"})
	client.AssertDatabaseHas("insumo_lotes", db.Values{"codigo": "TARDE", "cantidad": "4.000"})

	tarde, err := model.Query[models.InsumoLote]().WhereEq("codigo", "TARDE").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	baja := "/api/lotes/" + itoa(tarde.ID) + "/baja"
	api.PostJSON(baja, map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(baja, map[string]any{"motivo": "Se cortó"}).AssertCreated().
		AssertJSONPath("data.tipo", "merma").AssertJSONPath("data.cantidad", "-4.000").AssertJSONPath("data.saldo", "0.000")
	api.PostJSON(baja, map[string]any{"motivo": "Otra vez"}).AssertInvalidMessage("motivo", "Este lote ya no tiene nada.")
	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/lotes").AssertOK().AssertJSONCount("data", 0)
}

package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosChecklists = []string{
	"checklist.list", "checklist.create", "checklist.edit", "checklist.delete", "auditoria.list", "auditoria.registrar",
}

func checklistLlamado(t *testing.T, client *laraveltest.Client, nombre string) models.Checklist {
	t.Helper()
	c, err := model.Query[models.Checklist]().WhereEq("nombre", nombre).
		WithQuery("items", func(q *model.Builder[models.ChecklistItem]) *model.Builder[models.ChecklistItem] {
			return q.OrderBy("orden")
		}).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestPlantillasDeChecklist(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosChecklists...)
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/checklists", map[string]any{"nombre": "", "tipo": "x", "items": []any{}}).
		AssertInvalid("nombre", "tipo", "frecuencia", "items")
	api.PostJSON("/api/checklists", map[string]any{
		"nombre": "Frío", "tipo": "inocuidad", "frecuencia": "diario", "sucursales": []int64{centro.ID},
		"items": []map[string]any{
			{"texto": "¿Limpio?", "tipo": "si_no"},
			{"texto": "Cámara", "tipo": "numero", "minimo": "8", "maximo": "2"},
			{"texto": "", "tipo": "foto"},
		},
	}).AssertInvalid("items.2.texto", "items.2.tipo")
	api.PostJSON("/api/checklists", map[string]any{
		"nombre": "Frío", "tipo": "inocuidad", "frecuencia": "diario", "sucursales": []int64{centro.ID},
		"items": []map[string]any{{"texto": "¿Limpio?", "tipo": "si_no"}, {"texto": "Cámara", "tipo": "numero", "minimo": "8", "maximo": "2"}},
	}).AssertInvalidMessage("items.1.maximo", "El máximo debe ser mayor o igual que el mínimo.")

	// Solo los números guardan rango y unidad.
	api.PostJSON("/api/checklists", map[string]any{
		"nombre": "Apertura", "tipo": "apertura", "frecuencia": "diario", "activo": true, "sucursales": []int64{centro.ID},
		"items": []map[string]any{
			{"texto": "¿Pisos limpios?", "tipo": "si_no", "requerido": true, "minimo": "1"},
			{"texto": "Temperatura de cámara", "tipo": "numero", "minimo": "0", "maximo": "5", "unidad": "°C", "requerido": true},
		},
	}).AssertCreated().
		AssertJSONCount("data.items", 2).
		AssertJSONPath("data.items.0.minimo", nil).
		AssertJSONPath("data.items.1.maximo", "5.00").
		AssertJSONPath("data.items.1.unidad", "°C").
		AssertJSONPath("data.sucursales.0.id", centro.ID)

	api.GetJSON("/api/checklists").AssertOK().AssertJSONCount("data", 1)
	api.GetJSON("/api/checklists?sucursal="+itoa(norte.ID)).AssertOK().AssertJSONCount("data", 0)

	apertura := checklistLlamado(t, client, "Apertura")
	api.PutJSON("/api/checklists/"+itoa(apertura.ID), map[string]any{
		"nombre": "Apertura", "tipo": "apertura", "frecuencia": "semanal", "activo": true,
		"items": []map[string]any{{"texto": "¿Luces encendidas?", "tipo": "si_no", "requerido": true}},
	}).AssertOK().AssertJSONCount("data.items", 1).AssertJSONCount("data.sucursales", 1)

	api.DeleteJSON("/api/checklists/" + itoa(apertura.ID)).AssertNoContent()
	api.Get("/checklists").AssertOK()
}

func TestLlenarChecklistCalificaYMarcaFueraDeRango(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosChecklists...)
	centro, norte := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/checklists", map[string]any{
		"nombre": "Apertura", "tipo": "apertura", "frecuencia": "diario", "activo": true, "sucursales": []int64{centro.ID},
		"items": []map[string]any{
			{"texto": "¿Pisos limpios?", "tipo": "si_no", "requerido": true},
			{"texto": "Temperatura de cámara", "tipo": "numero", "minimo": "0", "maximo": "5", "unidad": "°C", "requerido": true},
			{"texto": "Comentario", "tipo": "texto", "requerido": false},
			{"texto": "¿Uniforme completo?", "tipo": "si_no", "requerido": true},
		},
	}).AssertCreated()
	api.PostJSON("/api/checklists", map[string]any{
		"nombre": "Otro", "tipo": "otro", "frecuencia": "libre", "activo": true, "sucursales": []int64{centro.ID},
		"items": []map[string]any{{"texto": "¿Algo?", "tipo": "si_no"}},
	}).AssertCreated()
	apertura, otro := checklistLlamado(t, client, "Apertura"), checklistLlamado(t, client, "Otro")
	it := apertura.Items
	base := "/api/sucursales/" + itoa(centro.ID)

	api.GetJSON(base+"/checklists-hoy").AssertOK().AssertJSONCount("data", 2).
		AssertJSONPath("data.0.nombre", "Apertura").AssertJSONPath("data.0.pendiente", true).
		AssertJSONPath("data.1.pendiente", false)

	api.PostJSON("/api/sucursales/"+itoa(norte.ID)+"/auditorias", map[string]any{"checklist_id": apertura.ID}).
		AssertInvalidMessage("checklist_id", "Ese checklist no está asignado a esta sucursal.")
	api.PostJSON(base+"/auditorias", map[string]any{
		"checklist_id": apertura.ID,
		"respuestas": []map[string]any{
			{"item_id": it[0].ID, "si": nil},
			{"item_id": it[1].ID, "numero": "4"},
			{"item_id": otro.Items[0].ID, "si": true},
		},
	}).AssertInvalid("respuestas.0.si", "respuestas.2.item_id", "respuestas")
	api.PostJSON(base+"/auditorias", map[string]any{
		"checklist_id": apertura.ID, "fecha": date.Of(models.Ahora()).AddDays(1),
		"respuestas": []map[string]any{{"item_id": it[0].ID, "si": true}, {"item_id": it[1].ID, "numero": "4"}, {"item_id": it[3].ID, "si": true}},
	}).AssertInvalidMessage("fecha", "La fecha no puede ser futura.")

	// Pisos sí, cámara a 7.5 °C (fuera de rango), sin comentario y uniforme no: cumple 1 de 3.
	api.PostJSON(base+"/auditorias", map[string]any{
		"checklist_id": apertura.ID, "observacion": "Se llamó al técnico",
		"respuestas": []map[string]any{
			{"item_id": it[0].ID, "si": true},
			{"item_id": it[1].ID, "numero": "7.5"},
			{"item_id": it[3].ID, "si": false},
		},
	}).AssertCreated().
		AssertJSONPath("data.evaluados", 3).
		AssertJSONPath("data.cumplidos", 1).
		AssertJSONPath("data.fuera_de_rango", 1).
		AssertJSONPath("data.puntaje", "33.33").
		AssertJSONPath("data.user_id", admin.ID).
		AssertJSONCount("data.respuestas", 4).
		AssertJSONPath("data.respuestas.1.cumple", false).
		AssertJSONPath("data.respuestas.2.cumple", nil)

	api.PostJSON(base+"/auditorias", map[string]any{
		"checklist_id": apertura.ID,
		"respuestas": []map[string]any{
			{"item_id": it[0].ID, "si": true}, {"item_id": it[1].ID, "numero": "3"},
			{"item_id": it[2].ID, "respuesta": "Todo bien"}, {"item_id": it[3].ID, "si": true},
		},
	}).AssertCreated().AssertJSONPath("data.puntaje", "100.00").AssertJSONPath("data.fuera_de_rango", 0)

	api.GetJSON(base+"/checklists-hoy").AssertOK().AssertJSONPath("data.0.pendiente", false).
		AssertJSONPath("data.0.ultimo.puntaje", "100.00")
	api.GetJSON(base+"/auditorias").AssertOK().AssertJSONCount("data", 2)
	api.GetJSON(base+"/auditorias?incumplidos=1").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.puntaje", "33.33")
	api.GetJSON(base+"/auditorias?checklist_id="+itoa(otro.ID)).AssertOK().AssertJSONCount("data", 0)

	registro, err := model.Query[models.ChecklistRegistro]().WhereEq("fuera_de_rango", 1).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	// La plantilla cambia, pero lo llenado guarda su copia de cada ítem.
	api.PutJSON("/api/checklists/"+itoa(apertura.ID), map[string]any{
		"nombre": "Apertura", "tipo": "apertura", "frecuencia": "diario", "activo": true,
		"items": []map[string]any{{"texto": "¿Luces encendidas?", "tipo": "si_no", "requerido": true}},
	}).AssertOK()
	api.GetJSON("/api/auditorias/"+itoa(registro.ID)).AssertOK().
		AssertJSONCount("data.respuestas", 4).
		AssertJSONPath("data.respuestas.1.texto", "Temperatura de cámara").
		AssertJSONPath("data.respuestas.1.numero", "7.50").
		AssertJSONPath("data.respuestas.1.maximo", "5.00").
		AssertJSONPath("data.observacion", "Se llamó al técnico")
	api.DeleteJSON("/api/checklists/"+itoa(apertura.ID)).
		AssertInvalidMessage("checklist", "Este checklist ya se llenó; desactívalo en vez de eliminarlo.")

	// Desde otra sucursal fija no se ve.
	ajeno := userWithRole(t, client, models.RoleMesero, "auditoria.list")
	ajeno.SucursalID = &norte.ID
	if err := model.Save(client.Context(), &ajeno); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&ajeno).GetJSON("/api/auditorias/" + itoa(registro.ID)).AssertNotFound()

	api.Get("/sucursales/" + itoa(centro.ID) + "/auditorias").AssertOK()
	api.GetJSON("/auditorias/"+itoa(registro.ID)).AssertOK().AssertJSONPath("data.id", registro.ID)
}

func TestPuntajeSinItemsEvaluables(t *testing.T) {
	var registro models.ChecklistRegistro
	texto := "ok"
	registro.Calificar([]models.ChecklistRespuesta{{Tipo: models.ItemTexto, Respuesta: &texto}, {Tipo: models.ItemNumero}})
	if registro.Evaluados != 0 || registro.Puntaje.String() != "100.00" {
		t.Fatalf("evaluados %d, puntaje %s", registro.Evaluados, registro.Puntaje)
	}
}

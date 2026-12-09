package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestActivoSeRegistraCambiaSeTrasladaYSeDaDeBaja(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"activo.list", "activo.create", "activo.edit", "activo.delete", "activo.trasladar", "activo.baja")
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	salon := crearArea(t, client, centro.ID, "Salón")
	terraza := crearArea(t, client, norte.ID, "Terraza")
	api := client.ActingAs(&admin)

	ruta := "/api/sucursales/" + itoa(centro.ID) + "/activos"
	api.PostJSON(ruta, map[string]any{"nombre": "TV", "categoria": "joyas", "cantidad": 0, "estado": "baja"}).
		AssertInvalid("categoria", "cantidad", "estado")
	api.PostJSON(ruta, map[string]any{
		"nombre": "TV", "categoria": "electronica", "cantidad": 1, "estado": "bueno", "area_id": terraza.ID,
	}).AssertInvalidMessage("area_id", "Esa área no es de esta sucursal.")

	api.PostJSON(ruta, map[string]any{
		"nombre": "Televisor 55", "categoria": "electronica", "marca": "LG", "cantidad": 1, "estado": "bueno",
		"area_id": salon.ID, "costo": "1800",
	}).AssertCreated()
	api.PostJSON(ruta, map[string]any{"nombre": "Vasos", "categoria": "menaje", "cantidad": 48, "estado": "bueno", "codigo": "vas-01"}).
		AssertCreated().AssertJSONPath("data.codigo", "VAS-01")
	api.PostJSON(ruta, map[string]any{"nombre": "Copas", "categoria": "menaje", "cantidad": 10, "estado": "bueno", "codigo": "VAS-01"}).
		AssertInvalid("codigo")

	tv, err := model.Query[models.Activo]().WhereEq("nombre", "Televisor 55").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("AF-%05d", tv.ID); tv.Codigo != want {
		t.Fatalf("código = %q, want %q", tv.Codigo, want)
	}
	activo := "/api/activos/" + itoa(tv.ID)

	// Se malogra: queda en su hoja de vida.
	api.PutJSON(activo, map[string]any{
		"nombre": "Televisor 55", "categoria": "electronica", "marca": "LG", "cantidad": 1, "estado": "malogrado",
		"area_id": salon.ID, "costo": "1800",
	}).AssertOK().AssertJSONPath("data.estado", "malogrado")
	client.AssertDatabaseHas("activo_movimientos", db.Values{"activo_id": tv.ID, "tipo": "cambio", "detalle": "Estado: bueno → malogrado"})

	// Con historia ya no se borra; se traslada a la otra sede.
	api.DeleteJSON(activo).AssertInvalid("activo")
	api.PostJSON(activo+"/traslado", map[string]any{"sucursal_id": centro.ID, "area_id": salon.ID}).
		AssertInvalidMessage("area_id", "El bien ya está ahí.")
	api.PostJSON(activo+"/traslado", map[string]any{"sucursal_id": norte.ID, "area_id": salon.ID}).
		AssertInvalidMessage("area_id", "Esa área no es de la sucursal elegida.")
	api.PostJSON(activo+"/traslado", map[string]any{"sucursal_id": norte.ID, "area_id": terraza.ID, "motivo": "Partido"}).
		AssertOK().AssertJSONPath("data.sucursal_id", norte.ID)
	client.AssertDatabaseHas("activo_movimientos", db.Values{
		"activo_id": tv.ID, "tipo": "traslado", "detalle": centro.Nombre + " · Salón → " + norte.Nombre + " · Terraza (Partido)",
	})

	api.PostJSON(activo+"/baja", map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(activo+"/baja", map[string]any{"motivo": "Pantalla rota"}).AssertOK().AssertJSONPath("data.estado", "baja")
	api.PostJSON(activo+"/baja", map[string]any{"motivo": "Otra vez"}).AssertInvalid("motivo")
	api.GetJSON(activo).AssertOK().AssertJSONCount("data.movimientos", 4)

	// Lo registrado por error y sin historia sí se borra.
	vasos, err := model.Query[models.Activo]().WhereEq("codigo", "VAS-01").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/activos/" + itoa(vasos.ID)).AssertNoContent()

	api.Get("/activos").AssertRedirectContains("/activos")
	api.Get("/sucursales/" + itoa(centro.ID) + "/activos").AssertOK().AssertInertia("Activos/Index")
}

func TestBienCompradoPorRequerimientoEntraAActivos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"requerimiento.create", "requerimiento.revisar", "requerimiento.aprobar", "requerimiento.atender", "activo.list")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/requerimientos", map[string]any{
		"items": []map[string]any{{"descripcion": "Licuadora industrial", "unidad": "und", "cantidad": "2", "costo": "350"}},
	}).AssertCreated()
	requerimiento, err := model.Query[models.Requerimiento]().WhereEq("sucursal_id", sucursal.ID).With("items").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/api/requerimientos/" + itoa(requerimiento.ID)
	api.PostJSON(ruta+"/decision", map[string]any{"aprobar": true}).AssertOK().AssertJSONPath("data.estado", "aprobado")
	api.PostJSON(ruta+"/atencion", map[string]any{"items": []map[string]any{
		{"id": requerimiento.Items[0].ID, "cantidad": "2", "costo": "320"},
	}}).AssertOK()

	api.GetJSON("/api/sucursales/"+itoa(sucursal.ID)+"/activos").AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.nombre", "Licuadora industrial").
		AssertJSONPath("data.0.cantidad", 2).
		AssertJSONPath("data.0.costo", "320.00").
		AssertJSONPath("data.0.requerimiento_item_id", requerimiento.Items[0].ID)
	client.AssertDatabaseHas("compras", db.Values{
		"requerimiento_id": requerimiento.ID, "sucursal_id": sucursal.ID, "total": "640.00", "pagado": "640.00", "tipo_doc": "ninguno",
	})
}

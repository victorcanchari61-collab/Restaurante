package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func validEstacion() map[string]any {
	return map[string]any{"nombre": "Parrilla", "activo": true}
}

func TestHorarioDelRolLimitaElPermiso(t *testing.T) {
	client := tests.New(t)
	estaciones := "/api/sucursales/" + itoa(client.Create(factories.Sucursal).ID) + "/estaciones"
	admin := userWithRole(t, client, models.RoleAdmin, "acceso.edit")
	cocinero := userWithRole(t, client, models.RoleCocinero, "estacion.list")
	role := rolLlamado(t, client, models.RoleCocinero)
	api := client.ActingAs(&admin)

	api.PutJSON("/api/roles/"+itoa(role.ID)+"/horarios", map[string]any{
		"horarios": []map[string]any{{"permiso": "mesa.edit", "hasta": "10:00"}},
	}).AssertUnprocessable().AssertInvalid("horarios")

	// Un horario que ya terminó hoy (de 00:00 a 00:01 no cubre ahora salvo ese minuto).
	ahora := models.Ahora().Format("15:04")
	desde, hasta := "00:00", "00:01"
	if ahora < "00:01" {
		desde, hasta = "12:00", "12:01"
	}
	api.PutJSON("/api/roles/"+itoa(role.ID)+"/horarios", map[string]any{
		"horarios": []map[string]any{{"permiso": "estacion.list", "desde": desde, "hasta": hasta}},
	}).AssertOK().AssertJSONPath("data.0.permiso", "estacion.list")

	client.ActingAs(&cocinero).GetJSON(estaciones).
		AssertForbidden().
		AssertJSONPath("permiso", "estacion.list")

	api.PutJSON("/api/roles/"+itoa(role.ID)+"/horarios", map[string]any{"horarios": []any{}}).AssertOK()
	client.ActingAs(&cocinero).GetJSON(estaciones).AssertOK()
}

func TestPermisoDeUnaVezSeGastaSoloSiLaOperacionSaleBien(t *testing.T) {
	client := tests.New(t)
	estaciones := "/api/sucursales/" + itoa(client.Create(factories.Sucursal).ID) + "/estaciones"
	admin := userWithRole(t, client, models.RoleAdmin, "acceso.edit", "estacion.create")
	mesero := userWithRole(t, client, models.RoleMesero)

	client.ActingAs(&mesero).PostJSON(estaciones, validEstacion()).
		AssertForbidden().
		AssertJSONPath("permiso", "estacion.create")

	client.ActingAs(&admin).PostJSON("/api/usuarios/"+itoa(mesero.ID)+"/permisos", map[string]any{
		"permisos": []string{"estacion.create"}, "alcance": "una_vez", "motivo": "Falta la barra",
	}).AssertCreated()

	// Falla la validación: el permiso no se gasta.
	client.ActingAs(&mesero).PostJSON(estaciones, map[string]any{}).AssertUnprocessable()
	client.AssertDatabaseHas("permisos_usuario", db.Values{"user_id": mesero.ID, "usos": 0})

	client.ActingAs(&mesero).PostJSON(estaciones, validEstacion()).AssertCreated()
	client.AssertDatabaseHas("permisos_usuario", db.Values{"user_id": mesero.ID, "usos": 1})

	client.ActingAs(&mesero).PostJSON(estaciones, validEstacion()).AssertForbidden()
}

func TestPermisoTemporalYRevocado(t *testing.T) {
	client := tests.New(t)
	estaciones := "/api/sucursales/" + itoa(client.Create(factories.Sucursal).ID) + "/estaciones"
	admin := userWithRole(t, client, models.RoleAdmin, "acceso.edit", "estacion.list")
	mesero := userWithRole(t, client, models.RoleMesero)
	api := client.ActingAs(&admin)
	url := "/api/usuarios/" + itoa(mesero.ID) + "/permisos"

	api.PostJSON(url, map[string]any{
		"permisos": []string{"estacion.list"}, "alcance": "temporal", "expira_en": time.Now().Add(-time.Hour),
	}).AssertUnprocessable().AssertInvalid("expira_en")
	api.PostJSON(url, map[string]any{"permisos": []string{"sucursal.delete"}, "alcance": "permanente"}).
		AssertUnprocessable().AssertInvalid("permisos")

	api.PostJSON(url, map[string]any{
		"permisos": []string{"estacion.list"}, "alcance": "temporal", "expira_en": time.Now().Add(time.Hour),
	}).AssertCreated()
	client.ActingAs(&mesero).GetJSON(estaciones).AssertOK()

	dado, err := model.Query[models.PermisoUsuario]().WhereEq("user_id", mesero.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/permisos-usuario/"+itoa(dado.ID)).AssertOK().AssertJSONPath("data.revocado", true)
	client.ActingAs(&mesero).GetJSON(estaciones).AssertForbidden()
}

func TestSolicitudDePermisoSeApruebaOSeRechaza(t *testing.T) {
	client := tests.New(t)
	estaciones := "/api/sucursales/" + itoa(client.Create(factories.Sucursal).ID) + "/estaciones"
	admin := userWithRole(t, client, models.RoleAdmin, "acceso.list", "acceso.edit", "estacion.list")
	mesero := userWithRole(t, client, models.RoleMesero)
	pide := client.ActingAs(&mesero)

	pide.GetJSON("/api/solicitudes-permiso/create").AssertOK().AssertJSONPath("catalogo.0.clave", "pedido")
	pide.PostJSON("/api/solicitudes-permiso", map[string]any{"permiso": "mesa.volar"}).AssertUnprocessable()

	pide.PostJSON("/api/solicitudes-permiso", map[string]any{"permiso": "estacion.list", "motivo": "Ver la parrilla"}).
		AssertCreated()
	// Pedirlo dos veces devuelve la misma solicitud abierta.
	pide.PostJSON("/api/solicitudes-permiso", map[string]any{"permiso": "estacion.list"}).AssertCreated()
	client.AssertDatabaseCount("solicitudes_permiso", 1)

	solicitud, err := model.Query[models.SolicitudPermiso]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&admin).GetJSON("/api/accesos").AssertOK().AssertJSONPath("solicitudes.0.permiso", "estacion.list")
	client.ActingAs(&admin).PostJSON("/api/solicitudes-permiso/"+itoa(solicitud.ID)+"/respuesta", map[string]any{
		"aprobada": true, "alcance": "permanente", "respuesta": "Listo",
	}).AssertOK().AssertJSONPath("data.estado", "aprobada")
	client.AssertDatabaseHas("permisos_usuario", db.Values{"user_id": mesero.ID, "permiso": "estacion.list", "motivo": "Ver la parrilla"})
	pide.GetJSON(estaciones).AssertOK()

	client.ActingAs(&admin).PostJSON("/api/solicitudes-permiso/"+itoa(solicitud.ID)+"/respuesta", map[string]any{
		"aprobada": false,
	}).AssertUnprocessable().AssertInvalid("solicitud")

	otra := models.SolicitudPermiso{UserID: mesero.ID, Permiso: "mesa.delete", Estado: models.SolicitudPendiente}
	if err := model.Create(client.Context(), &otra); err != nil {
		t.Fatal(err)
	}
	client.ActingAs(&admin).PostJSON("/api/solicitudes-permiso/"+itoa(otra.ID)+"/respuesta", map[string]any{
		"aprobada": false, "respuesta": "Pídeselo al encargado",
	}).AssertOK().AssertJSONPath("data.estado", "rechazada")
}

func TestPermisoNegadoEnFormularioVuelveConAvisoParaPedirlo(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)
	sucursal := client.Create(factories.Sucursal)

	client.ActingAs(&mesero).
		WithHeader("Referer", "/dashboard").
		Delete("/sucursales/" + itoa(sucursal.ID)).
		AssertRedirect("/dashboard").
		AssertSessionPresent("inertia.flash_data.permiso_negado")
}

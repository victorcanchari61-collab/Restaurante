package feature_test

import (
	"testing"

	"go.laravel.com/broadcasttest"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/envivo"
	"app/models"
	"app/tests"
)

func TestUnCambioSeAvisaALasPantallasAbiertas(t *testing.T) {
	client := tests.New(t)
	avisos := broadcasttest.New(client)
	admin := userWithRole(t, client, models.RoleAdmin, "gasto.list", "gasto.create")
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	gastos := "/api/sucursales/" + itoa(sucursal.ID) + "/gastos"

	api.GetJSON(gastos).AssertOK()
	api.PostJSON(gastos, map[string]any{"categoria": "servicios"}).AssertInvalid("concepto")
	if n := len(avisos.Named(envivo.Evento)); n != 0 {
		t.Fatalf("se avisaron %d cambios sin que nada cambiara", n)
	}

	api.PostJSON(gastos, map[string]any{"categoria": "servicios", "concepto": "Gas", "monto": "20", "metodo": "efectivo"}).
		AssertCreated()
	enviados := avisos.Named(envivo.Evento)
	if len(enviados) != 1 {
		t.Fatalf("se avisaron %d cambios, se esperaba 1", len(enviados))
	}
	aviso := enviados[0].Payload()
	if aviso["modulo"] != "gastos" || aviso["sucursal_id"] != float64(sucursal.ID) {
		t.Errorf("el aviso fue %v", aviso)
	}
}

func TestElAvisoDiceQueModuloCambio(t *testing.T) {
	cambio, ok := envivo.CambioDe("/pedidos/{pedido}/items", "")
	if !ok || cambio.Modulo != "pedidos" || cambio.SucursalID != nil {
		t.Errorf("pedidos: %+v %v", cambio, ok)
	}
	if _, ok := envivo.CambioDe("/logout", ""); ok {
		t.Error("cerrar sesión no debe avisar")
	}
}

func TestLaAppSeSuscribeALosAvisosConSuToken(t *testing.T) {
	// Firmar la suscripción solo lo hace una conexión Reverb; no hace falta que el servidor esté prendido.
	client := tests.New(t, laraveltest.Env(map[string]string{
		"BROADCAST_CONNECTION": "reverb",
		"REVERB_APP_ID":        "prueba",
		"REVERB_APP_KEY":       "clave",
		"REVERB_APP_SECRET":    "secreto",
	}))
	user := client.Create(factories.User)
	canal := map[string]any{"socket_id": "1234.5678", "channel_name": "private-" + envivo.Canal}

	client.PostJSON("/api/broadcasting/auth", canal).AssertUnauthorized()

	token := apiLogin(t, client, user.Email)
	client.WithToken(token).GetJSON("/api/envivo").
		AssertOK().
		AssertJSONPath("data.activo", true).
		AssertJSONPath("data.clave", "clave").
		AssertJSONPath("data.canal", "private-cambios").
		AssertJSONPath("data.evento", envivo.Evento)
	client.WithToken(token).PostJSON("/api/broadcasting/auth", canal).
		AssertOK().
		AssertJSONPathWhere("auth", func(firma string) bool { return firma != "" })
	client.WithToken(token).
		PostJSON("/api/broadcasting/auth", map[string]any{"socket_id": "1234.5678", "channel_name": "private-otro"}).
		AssertForbidden()
}

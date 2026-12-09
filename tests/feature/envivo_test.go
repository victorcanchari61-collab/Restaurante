package feature_test

import (
	"testing"

	"go.laravel.com/broadcasttest"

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

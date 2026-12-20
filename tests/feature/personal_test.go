package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestEmpleadoMarcaAsistenciaYCobraConAdelantos(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"empleado.list", "empleado.create", "empleado.edit", "empleado.delete",
		"asistencia.list", "asistencia.marcar", "planilla.list", "planilla.pagar", "planilla.anular", "gasto.anular")
	mozo := userWithRole(t, client, models.RoleMesero)
	sucursal := client.Create(factories.Sucursal)
	api := client.ActingAs(&admin)
	base := "/api/sucursales/" + itoa(sucursal.ID)

	api.PostJSON(base+"/empleados", map[string]any{"tipo_doc": "dni", "num_doc": "1", "nombre": "", "cargo": "piloto"}).
		AssertInvalid("num_doc", "nombre", "cargo", "periodo_pago")
	api.PostJSON(base+"/empleados", map[string]any{
		"tipo_doc": "dni", "num_doc": "45678912", "nombre": "Luis Rojas", "cargo": "mozo",
		"sueldo": "1200", "periodo_pago": "quincenal", "user_id": mozo.ID, "activo": true,
	}).AssertCreated().AssertJSONPath("data.sueldo", "1200.00")
	luis, err := model.Query[models.Empleado]().WhereEq("num_doc", "45678912").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON(base+"/empleados", map[string]any{
		"tipo_doc": "otro", "nombre": "Otro", "cargo": "mozo", "sueldo": "0", "periodo_pago": "diario", "user_id": mozo.ID,
	}).AssertInvalidMessage("user_id", "Ese usuario ya es de otro empleado.")

	// Asistencia: la registra a mano quien tiene permiso; la primera marca es la entrada y la segunda,
	// la salida. Nadie se marca solo.
	client.ActingAs(&mozo).PostJSON("/api/mi-asistencia", nil).AssertNotFound()
	client.ActingAs(&mozo).PostJSON(base+"/asistencia", map[string]any{"empleado_id": luis.ID}).AssertForbidden()
	api.PostJSON(base+"/asistencia", map[string]any{"empleado_id": luis.ID}).AssertCreated().AssertJSONPath("data.salida", nil)
	api.PostJSON(base+"/asistencia", map[string]any{"empleado_id": luis.ID}).AssertCreated()
	api.PostJSON(base+"/asistencia", map[string]any{"empleado_id": luis.ID}).
		AssertInvalidMessage("empleado_id", "Luis Rojas ya marcó entrada y salida hoy.")
	marca, err := model.Query[models.Asistencia]().WhereEq("empleado_id", luis.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PutJSON("/api/asistencias/"+itoa(marca.ID), map[string]any{"entrada": "18:00", "salida": "09:00"}).AssertInvalid("salida")
	api.PutJSON("/api/asistencias/"+itoa(marca.ID), map[string]any{"entrada": "09:00", "salida": "18:00"}).
		AssertOK().AssertJSONPath("data.salida", "18:00")
	api.GetJSON(base+"/asistencia").AssertOK().AssertJSONCount("data", 1)

	// Un adelanto desde la caja y, al pagar la quincena, se descuenta.
	caja := models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta}
	if err := model.Create(client.Context(), &caja); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(base+"/planilla", map[string]any{
		"empleado_id": luis.ID, "tipo": "adelanto", "monto": "200", "metodo": "efectivo", "desde_caja": true,
	}).AssertCreated().AssertJSONPath("data.total", "200.00")
	client.AssertDatabaseHas("caja_movimientos", db.Values{"caja_id": caja.ID, "tipo": "egreso", "monto": "200.00"})

	api.PostJSON(base+"/planilla", map[string]any{"empleado_id": luis.ID, "tipo": "sueldo", "monto": "600", "metodo": "transferencia"}).
		AssertInvalid("desde", "hasta")
	api.PostJSON(base+"/planilla", map[string]any{
		"empleado_id": luis.ID, "tipo": "sueldo", "monto": "150", "desde": "2026-12-01", "hasta": "2026-12-15", "metodo": "transferencia",
	}).AssertInvalidMessage("monto", "Los adelantos pendientes (S/ 200.00) superan lo que se paga.")
	api.PostJSON(base+"/planilla", map[string]any{
		"empleado_id": luis.ID, "tipo": "sueldo", "monto": "600", "bonos": "50", "descuentos": "20",
		"desde": "2026-12-01", "hasta": "2026-12-15", "metodo": "transferencia",
	}).AssertCreated().AssertJSONPath("data.adelantos", "200.00").AssertJSONPath("data.total", "430.00")
	client.AssertDatabaseHas("gastos", db.Values{"categoria": "sueldos", "monto": "430.00", "concepto": "Sueldo 01/12–15/12 · Luis Rojas"})

	adelanto, err := model.Query[models.EmpleadoPago]().WhereEq("tipo", "adelanto").First(client.Context())
	if err != nil || adelanto.DescontadoEn == nil {
		t.Fatalf("adelanto: %+v %v", adelanto, err)
	}
	api.PostJSON("/api/planilla/"+itoa(adelanto.ID)+"/anulacion", map[string]any{"motivo": "x"}).AssertInvalid("motivo")
	api.PostJSON("/api/gastos/"+itoa(*adelanto.GastoID)+"/anulacion", map[string]any{"motivo": "x"}).
		AssertInvalidMessage("motivo", "Este gasto es un pago al personal: anúlalo desde Pagos al personal.")

	// Anular el sueldo devuelve el adelanto a pendiente y anula su gasto.
	sueldo := *adelanto.DescontadoEn
	api.PostJSON("/api/planilla/"+itoa(sueldo)+"/anulacion", map[string]any{"motivo": "Monto mal"}).
		AssertOK().AssertJSONPath("data.estado", "anulado")
	client.AssertDatabaseHas("empleado_pagos", db.Values{"id": adelanto.ID, "descontado_en": nil})
	client.AssertDatabaseHas("gastos", db.Values{"concepto": "Sueldo 01/12–15/12 · Luis Rojas", "estado": "anulado"})
	api.GetJSON(base+"/planilla").AssertOK().AssertJSONCount("data", 2)

	api.DeleteJSON("/api/empleados/" + itoa(luis.ID)).AssertInvalid("empleado")
	for _, pagina := range []string{"empleados", "asistencia", "planilla"} {
		api.Get("/sucursales/" + itoa(sucursal.ID) + "/" + pagina).AssertOK()
	}
}

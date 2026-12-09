package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestReservaDeMesaSinCrucesYSuDia(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "reserva.list", "reserva.create", "reserva.edit", "reserva.delete", "reserva.estado")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "5")
	otra := crearMesa(t, client, crearArea(t, client, client.Create(factories.Sucursal).ID, "Terraza").ID, "1")
	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/reservas"
	hoy := date.Of(models.Ahora())
	manana := hoy.AddDays(1).String()

	api.PostJSON(ruta, map[string]any{"nombre": "", "personas": 0, "fecha": manana, "hora": "25:00"}).
		AssertInvalid("nombre", "personas", "hora")
	api.PostJSON(ruta, map[string]any{"nombre": "Ana", "personas": 2, "fecha": hoy.AddDays(-1).String(), "hora": "20:00"}).
		AssertInvalidMessage("fecha", "Esa fecha ya pasó.")
	api.PostJSON(ruta, map[string]any{"nombre": "Ana", "personas": 2, "fecha": manana, "hora": "20:00", "mesa_id": otra.ID}).
		AssertInvalidMessage("mesa_id", "Esa mesa no es de esta sucursal.")

	api.PostJSON(ruta, map[string]any{
		"nombre": "Ana Torres", "telefono": "987654321", "personas": 4, "fecha": manana, "hora": "20:00", "mesa_id": mesa.ID,
	}).AssertCreated().AssertJSONPath("data.estado", "pendiente")
	client.AssertDatabaseHas("clientes", db.Values{"telefono": "987654321", "nombre": "Ana Torres"})

	// La misma mesa no se cruza dentro de las dos horas de otra reserva.
	cruce := map[string]any{"nombre": "Luis", "personas": 2, "fecha": manana, "hora": "21:30", "mesa_id": mesa.ID}
	api.PostJSON(ruta, cruce).AssertInvalidMessage("mesa_id", "Esa mesa ya está reservada a las 20:00 (Ana Torres).")
	cruce["hora"] = "22:00"
	api.PostJSON(ruta, cruce).AssertCreated()
	api.GetJSON(ruta+"?fecha="+manana).AssertOK().AssertJSONCount("data", 2).AssertJSONPath("data.0.nombre", "Ana Torres")
	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 0)

	// Confirmada hoy, la mesa se marca reservada; al llegar el cliente, se libera para atenderlo.
	api.PostJSON(ruta, map[string]any{"nombre": "Rosa", "personas": 2, "fecha": hoy.String(), "hora": "23:59", "mesa_id": mesa.ID}).AssertCreated()
	rosa, err := model.Query[models.Reserva]().WhereEq("nombre", "Rosa").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	estado := "/api/reservas/" + itoa(rosa.ID) + "/estado"
	api.PutJSON(estado, map[string]any{"estado": "confirmada"}).AssertOK()
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": models.MesaReservada})
	api.PutJSON(estado, map[string]any{"estado": "sentada"}).AssertOK()
	client.AssertDatabaseHas("mesas", db.Values{"id": mesa.ID, "estado": models.MesaLibre})
	api.PutJSON(estado, map[string]any{"estado": "cancelada"}).AssertInvalidMessage("estado", "Esta reserva ya se cerró.")
	api.PutJSON("/api/reservas/"+itoa(rosa.ID), map[string]any{"nombre": "Rosa", "personas": 3, "fecha": hoy.String(), "hora": "23:59"}).
		AssertInvalid("nombre")

	api.DeleteJSON("/api/reservas/" + itoa(rosa.ID)).AssertNoContent()
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/reservas?fecha=" + manana).AssertOK().AssertInertia("Reservas/Index")
}

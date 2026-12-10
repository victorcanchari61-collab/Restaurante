package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDeliveryConZonaRepartidorYEnvioEnLaCuenta(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"zona.list", "zona.create", "zona.edit", "zona.delete", "reparto.list", "reparto.estado",
		"pedido.list", "pedido.create", "pedido.cuenta", "caja.list", "caja.abrir", "pedido.cobrar", "comprobante.list")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	api := client.ActingAs(&admin)
	s := "/api/sucursales/" + itoa(sucursal.ID)

	// Zonas con su tarifa; el nombre no se repite en la sucursal.
	api.PostJSON(s+"/zonas", map[string]any{"nombre": "", "tarifa": "-1"}).AssertInvalid("nombre", "tarifa")
	api.PostJSON(s+"/zonas", map[string]any{"nombre": "Miraflores", "tarifa": "5", "minutos": 25, "activo": true}).AssertCreated()
	api.PostJSON(s+"/zonas", map[string]any{"nombre": "Miraflores", "tarifa": "6", "activo": true}).
		AssertInvalidMessage("nombre", "Ya hay una zona con ese nombre en esta sucursal.")
	api.PostJSON(s+"/zonas", map[string]any{"nombre": "Surco", "tarifa": "8", "activo": true}).AssertCreated()
	api.PostJSON("/api/sucursales/"+itoa(otra.ID)+"/zonas", map[string]any{"nombre": "Lejos", "tarifa": "3", "activo": true}).AssertCreated()
	api.GetJSON(s+"/zonas").AssertOK().AssertJSONCount("data", 2)
	zona := func(nombre string) models.Zona {
		z, err := model.Query[models.Zona]().WhereEq("nombre", nombre).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return z
	}
	miraflores, surco, lejos := zona("Miraflores"), zona("Surco"), zona("Lejos")

	// El pedido delivery toma la tarifa de su zona.
	pedido := map[string]any{"tipo": "delivery", "cliente_nombre": "Ana", "telefono": "987654321", "direccion": "Av. Larco 345", "zona_id": lejos.ID}
	api.PostJSON(s+"/llevar", pedido).AssertInvalidMessage("zona_id", "Esa zona no es de esta sucursal o está desactivada.")
	pedido["zona_id"] = miraflores.ID
	api.PostJSON(s+"/llevar", pedido).AssertCreated().
		AssertJSONPath("data.envio", "5.00").AssertJSONPath("data.reparto", models.RepartoPreparando)
	p, err := model.Query[models.Pedido]().WhereEq("telefono", "987654321").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	ruta := "/pedidos/" + itoa(p.ID)
	api.From(ruta).PostJSON(ruta+"/envios", map[string]any{"items": []map[string]any{{"producto_id": lomo.ID, "cantidad": 1}}}).AssertRedirect(ruta)

	// Sale con un repartidor de la sucursal.
	repartidor := models.Empleado{SucursalID: sucursal.ID, TipoDoc: "dni", Nombre: "Pedro Moto", Cargo: models.CargoRepartidor,
		Ingreso: date.Of(models.Ahora()), Sueldo: numeric.FromInt(1200), PeriodoPago: "mensual", Activo: true}
	ajeno := models.Empleado{SucursalID: otra.ID, TipoDoc: "dni", Nombre: "Juan", Cargo: models.CargoRepartidor,
		Ingreso: date.Of(models.Ahora()), Sueldo: numeric.FromInt(1200), PeriodoPago: "mensual", Activo: true}
	for _, e := range []*models.Empleado{&repartidor, &ajeno} {
		if err := model.Create(client.Context(), e); err != nil {
			t.Fatal(err)
		}
	}
	reparto := "/api" + ruta + "/reparto"
	api.PutJSON(reparto, map[string]any{"estado": "en_camino", "zona_id": miraflores.ID}).
		AssertInvalidMessage("repartidor_id", "Elige quién lleva el pedido.")
	api.PutJSON(reparto, map[string]any{"estado": "en_camino", "repartidor_id": ajeno.ID, "zona_id": miraflores.ID}).
		AssertInvalidMessage("repartidor_id", "Ese repartidor no trabaja en esta sucursal.")
	// Cambiar de zona antes de cobrar cambia el envío.
	api.PutJSON(reparto, map[string]any{"estado": "en_camino", "repartidor_id": repartidor.ID, "zona_id": surco.ID}).AssertOK().
		AssertJSONPath("data.envio", "8.00").AssertJSONPath("data.reparto", models.RepartoEnCamino)
	api.GetJSON(s+"/delivery").AssertOK().AssertJSONCount("data", 1).AssertJSONCount("repartidores", 1).
		AssertJSONPath("data.0.repartidor.nombre", "Pedro Moto")

	// La cuenta incluye el envío.
	api.From(ruta).PostJSON(ruta+"/cuenta", nil).AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/llevar")
	caja := api.From("/caja")
	caja.PostJSON("/sucursales/"+itoa(sucursal.ID)+"/caja", map[string]any{"monto_inicial": "0"}).AssertRedirect("/caja")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "efectivo", "monto": "25"}}}).
		AssertInvalidMessage("pagos", "Los pagos suman S/ 25.00 y la cuenta es S/ 33.00.")
	caja.PostJSON(ruta+"/cobro", map[string]any{"pagos": []map[string]any{{"metodo": "efectivo", "monto": "33"}}}).AssertRedirect("/caja")

	api.PutJSON(reparto, map[string]any{"estado": "entregado", "repartidor_id": repartidor.ID, "zona_id": miraflores.ID}).
		AssertInvalidMessage("zona_id", "La cuenta ya se cobró: no se puede cambiar la zona.")
	api.PutJSON(reparto, map[string]any{"estado": "entregado", "repartidor_id": repartidor.ID, "zona_id": surco.ID}).AssertOK()
	client.AssertDatabaseHas("pedidos", db.Values{"id": p.ID, "reparto": models.RepartoEntregado, "repartidor_id": repartidor.ID, "envio": "8.00"})
	listo, _ := model.Query[models.Pedido]().WhereEq("id", p.ID).First(client.Context())
	if listo.SalioEn == nil || listo.EntregadoEn == nil {
		t.Fatal("faltan las horas de salida y entrega")
	}

	// Una zona con pedidos no se borra.
	api.DeleteJSON("/api/zonas/" + itoa(surco.ID)).AssertInvalid("zona")
	api.DeleteJSON("/api/zonas/" + itoa(miraflores.ID)).AssertNoContent()

	api.Get("/delivery").AssertRedirect("/sucursales/" + itoa(sucursal.ID) + "/delivery")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/delivery").AssertOK().AssertInertia("Delivery/Index")
	api.Get("/sucursales/" + itoa(sucursal.ID) + "/zonas").AssertOK().AssertInertia("Zonas/Index")
}

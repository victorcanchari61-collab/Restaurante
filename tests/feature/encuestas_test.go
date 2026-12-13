package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/alertas"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// pedidoCobrado crea un pedido ya pagado en esa caja, abierto por el mozo y cobrado por quien abrió la caja.
func pedidoCobrado(t *testing.T, client *laraveltest.Client, caja models.Caja, mozoID int64, total string, cobrado time.Time) models.Pedido {
	t.Helper()
	pedido := crear(t, client, &models.Pedido{
		SucursalID: caja.SucursalID, UserID: mozoID, Tipo: models.PedidoEnMesa, Estado: models.PedidoPagado,
		Personas: 2, Rondas: 1, Total: numeric.MustParse(total), CajaID: &caja.ID, CobradoEn: &cobrado,
	})
	crear(t, client, &models.Pago{
		PedidoID: pedido.ID, CajaID: caja.ID, UserID: caja.UserID, Metodo: models.PagoEfectivo, Monto: numeric.MustParse(total),
	})

	return *pedido
}

func encuestaDe(client *laraveltest.Client, pedidoID int64) string {
	return "/encuesta/" + models.TokenEncuesta(client.Context(), pedidoID)
}

func TestClienteCalificaSuVisita(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")
	mozo.Name = "Lucía Ramos"
	if err := model.Save(client.Context(), &mozo); err != nil {
		t.Fatal(err)
	}
	cajero := userWithRole(t, client, "Cajero", "caja.list")
	caja := *crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: cajero.ID, Estado: models.CajaAbierta})
	pedido := pedidoCobrado(t, client, caja, mozo.ID, "80", client.Now())
	url := encuestaDe(client, pedido.ID)

	client.Get(url).AssertOK().AssertInertia("Encuesta/Show").
		AssertProp("estado", "abierta").AssertProp("mozo", "Lucía").AssertProp("sucursal.nombre", sucursal.Nombre)

	// Un token que no firmamos, o el de otro pedido con la firma cambiada, no abre.
	client.Get("/encuesta/NOEXISTE").AssertNotFound()
	_, firma, _ := strings.Cut(models.TokenEncuesta(client.Context(), pedido.ID), "-")
	client.Get("/encuesta/zz-" + firma).AssertNotFound()
	client.PostJSON("/encuesta/zz-"+firma, map[string]any{"puntaje": 5}).AssertNotFound()

	client.PostJSON(url, map[string]any{}).AssertInvalidMessage("puntaje", "Elige de 1 a 5 estrellas.")
	client.PostJSON(url, map[string]any{"puntaje": 6}).AssertInvalid("puntaje")
	client.PostJSON(url, map[string]any{"puntaje": 4, "rapidez": 9}).AssertInvalid("rapidez")
	client.AssertDatabaseCount("encuestas", 0)

	client.PostJSON(url, map[string]any{
		"puntaje": 4, "comida": 5, "atencion": 3, "comentario": "  El lomo, buenazo  ", "nombre": "", "contacto": "999888777",
	}).AssertRedirect(url)
	client.AssertDatabaseHas("encuestas", db.Values{
		"pedido_id": pedido.ID, "sucursal_id": sucursal.ID, "puntaje": 4, "comida": 5, "atencion": 3,
		"comentario": "El lomo, buenazo", "contacto": "999888777",
	})
	client.AssertDatabaseHas("encuestas", db.Values{"pedido_id": pedido.ID, "nombre": nil, "rapidez": nil})

	// Una sola respuesta por pedido.
	client.PostJSON(url, map[string]any{"puntaje": 1}).
		AssertInvalidMessage("puntaje", "Esta visita ya fue calificada. ¡Gracias!")
	client.AssertDatabaseCount("encuestas", 1)
	client.Get(url).AssertOK().AssertProp("estado", "respondida").AssertProp("puntaje", 4)
}

func TestEncuestaSoloDespuesDelCobroYPorUnTiempo(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")
	caja := *crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: mozo.ID, Estado: models.CajaAbierta})

	abierto := crear(t, client, &models.Pedido{SucursalID: sucursal.ID, UserID: mozo.ID, Tipo: models.PedidoEnMesa,
		Estado: models.PedidoPorCobrar, Personas: 1, Rondas: 1, Total: numeric.MustParse("30")})
	client.Get(encuestaDe(client, abierto.ID)).AssertOK().AssertProp("estado", "por_cobrar")
	client.PostJSON(encuestaDe(client, abierto.ID), map[string]any{"puntaje": 5}).
		AssertInvalidMessage("puntaje", "La encuesta se abre cuando se cobra la cuenta.")

	anulado := crear(t, client, &models.Pedido{SucursalID: sucursal.ID, UserID: mozo.ID, Tipo: models.PedidoEnMesa,
		Estado: models.PedidoAnulado, Personas: 1, Rondas: 1, Total: numeric.MustParse("30")})
	client.Get(encuestaDe(client, anulado.ID)).AssertNotFound()

	cobrado := pedidoCobrado(t, client, caja, mozo.ID, "30", client.Now())
	client.Travel((models.DiasEncuesta + 1) * 24 * time.Hour)
	client.Get(encuestaDe(client, cobrado.ID)).AssertOK().AssertProp("estado", "vencida")
	client.PostJSON(encuestaDe(client, cobrado.ID), map[string]any{"puntaje": 5}).
		AssertInvalidMessage("puntaje", "Esta encuesta ya venció.")
	client.AssertDatabaseCount("encuestas", 0)
}

func TestResumenDeEncuestasDeLaSucursal(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	admin := userWithRole(t, client, models.RoleAdmin, "encuesta.list", "pedido.list")
	ana := userWithRole(t, client, models.RoleMesero)
	beto := userWithRole(t, client, models.RoleMesero)
	for u, nombre := range map[*models.User]string{&ana: "Ana", &beto: "Beto", &admin: "Carla"} {
		u.Name = nombre
		if err := model.Save(client.Context(), u); err != nil {
			t.Fatal(err)
		}
	}
	caja := *crear(t, client, &models.Caja{SucursalID: sucursal.ID, UserID: admin.ID, Estado: models.CajaAbierta})
	ahora := client.Now()
	p1 := pedidoCobrado(t, client, caja, ana.ID, "50", ahora)
	p2 := pedidoCobrado(t, client, caja, ana.ID, "70", ahora)
	p3 := pedidoCobrado(t, client, caja, beto.ID, "40", ahora)
	pedidoCobrado(t, client, caja, beto.ID, "20", ahora)

	client.PostJSON(encuestaDe(client, p1.ID), map[string]any{"puntaje": 5, "comida": 5, "atencion": 4, "comentario": "Rico"}).AssertRedirect(encuestaDe(client, p1.ID))
	client.PostJSON(encuestaDe(client, p2.ID), map[string]any{"puntaje": 4, "atencion": 2}).AssertRedirect(encuestaDe(client, p2.ID))
	client.PostJSON(encuestaDe(client, p3.ID), map[string]any{"puntaje": 1, "comentario": "Llegó frío"}).AssertRedirect(encuestaDe(client, p3.ID))

	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/encuestas"
	api.GetJSON(ruta).AssertOK().
		AssertJSONCount("data", 3).
		AssertJSONPath("data.0.puntaje", 1).
		AssertJSONPath("data.0.mozo", "Beto").
		AssertJSONPath("data.0.cajero", "Carla").
		AssertJSONPath("resumen.respuestas", 3).
		AssertJSONPath("resumen.cobrados", 4).
		AssertJSONPath("resumen.tasa", "75.00").
		AssertJSONPath("resumen.promedio", "3.33").
		AssertJSONPath("resumen.satisfechos", "66.67").
		AssertJSONPath("resumen.bajas", 1).
		AssertJSONPath("resumen.aspectos.0.clave", "comida").
		AssertJSONPath("resumen.aspectos.0.promedio", "5.00").
		AssertJSONPath("resumen.aspectos.1.promedio", "3.00").
		AssertJSONPath("resumen.aspectos.1.respuestas", 2).
		AssertJSONPath("resumen.aspectos.2.promedio", nil).
		AssertJSONPath("resumen.mozos.0.nombre", "Beto").
		AssertJSONPath("resumen.mozos.0.bajas", 1).
		AssertJSONPath("resumen.mozos.1.nombre", "Ana").
		AssertJSONPath("resumen.mozos.1.promedio", "4.50")

	// Los filtros recortan la lista, no el resumen.
	api.GetJSON(ruta+"?puntaje=bajas").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("resumen.respuestas", 3)
	api.GetJSON(ruta+"?puntaje=4").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.pedido_id", p2.ID)
	api.GetJSON(ruta+"?comentario=si").AssertOK().AssertJSONCount("data", 2)
	ayer := ahora.In(models.Lima).AddDate(0, 0, -1).Format("2006-01-02")
	api.GetJSON(ruta+"?desde="+ayer+"&hasta="+ayer).AssertOK().AssertJSONCount("data", 0).
		AssertJSONPath("resumen.respuestas", 0).AssertJSONPath("resumen.promedio", nil)

	client.ActingAs(&admin).Get("/sucursales/"+itoa(sucursal.ID)+"/encuestas").AssertOK().
		AssertInertia("Encuestas/Index").AssertProp("resumen.respuestas", 3)

	// La caja (y la app) consiguen el enlace del QR de un pedido.
	token := models.TokenEncuesta(client.Context(), p1.ID)
	enlace := api.GetJSON("/api/pedidos/"+itoa(p1.ID)+"/encuesta").AssertOK().
		AssertJSONPath("data.token", token).JSON[struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}]()
	if !strings.HasSuffix(enlace.Data.URL, "/encuesta/"+token) {
		t.Errorf("url = %q", enlace.Data.URL)
	}

	// Una mala calificación avisa a quien ve las encuestas.
	a := alertasDe(t, client, admin)[alertas.EncuestasBajas+"@"+itoa(sucursal.ID)]
	if a.Cantidad != 1 || !strings.HasPrefix(a.Link, "/sucursales/"+itoa(sucursal.ID)+"/encuestas?puntaje=bajas") {
		t.Errorf("alerta = %+v", a)
	}
}

func TestEncuestasPidenPermiso(t *testing.T) {
	client := tests.New(t)
	sucursal := client.Create(factories.Sucursal)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list")

	client.ActingAs(&mozo).GetJSON("/api/sucursales/" + itoa(sucursal.ID) + "/encuestas").AssertForbidden()
	client.ActingAs(&mozo).Get("/encuestas").AssertForbidden()
	if _, ok := alertasDe(t, client, mozo)[alertas.EncuestasBajas+"@"+itoa(sucursal.ID)]; ok {
		t.Error("quien no ve encuestas no debe ver la alerta")
	}
}

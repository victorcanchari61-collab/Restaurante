package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

var permisosOrden = []string{
	"ordencompra.list", "ordencompra.create", "ordencompra.edit", "ordencompra.delete", "ordencompra.aprobar",
	"ordencompra.recibir", "ordencompra.anular", "compra.list", "compra.anular", "porpagar.list",
}

func proveedorDeOrden(t *testing.T, client *laraveltest.Client, razon string) models.Proveedor {
	t.Helper()
	ruc := "20100200300"
	return *crear(t, client, &models.Proveedor{
		TipoDoc: "ruc", NumDoc: &ruc, RazonSocial: razon, Rubro: "abarrotes", DiasCredito: 15, Activo: true,
	})
}

func requerimientoAprobado(t *testing.T, client *laraveltest.Client, sucursalID, userID int64, items ...models.RequerimientoItem) models.Requerimiento {
	t.Helper()
	req := crear(t, client, &models.Requerimiento{
		SucursalID: sucursalID, UserID: userID, Estado: models.RequerimientoAprobado, Prioridad: models.PrioridadNormal,
	})
	for i := range items {
		items[i].RequerimientoID = req.ID
		crear(t, client, &items[i])
	}

	return *req
}

func pide(insumo models.Insumo, cantidad, costo string) models.RequerimientoItem {
	return models.RequerimientoItem{
		InsumoID: &insumo.ID, Descripcion: insumo.Nombre, Unidad: insumo.Unidad,
		Cantidad: numeric.MustParse(cantidad), Costo: numeric.MustParse(costo),
	}
}

type respuestaOrden struct {
	Data models.OrdenCompra `json:"data"`
}

func ordenCompra(t *testing.T, client *laraveltest.Client, id int64) models.OrdenCompra {
	t.Helper()
	orden, err := model.Query[models.OrdenCompra]().WhereEq("id", id).With("items.destinos").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return orden
}

// destinoDe es el destino del insumo para la sucursal en la orden.
func destinoDe(t *testing.T, orden models.OrdenCompra, insumoID, sucursalID int64) models.OrdenCompraDestino {
	t.Helper()
	for _, item := range orden.Items {
		for _, d := range item.Destinos {
			if item.InsumoID == insumoID && d.SucursalID == sucursalID {
				return d
			}
		}
	}
	t.Fatalf("la orden no lleva el insumo %d a la sucursal %d", insumoID, sucursalID)

	return models.OrdenCompraDestino{}
}

func TestOrdenCompraConsolidaRequerimientosYSeRecibePorSucursal(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosOrden...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	proveedor := proveedorDeOrden(t, client, "Distribuidora Andina SAC")
	arroz := insumoConCosto(t, client, "Arroz", "kg", "3.8")
	pollo := *crear(t, client, &models.Insumo{
		Nombre: "Pollo", Categoria: "cocina", Unidad: "kg", Perecible: true, Costo: numeric.MustParse("9"), Activo: true,
	})
	enNorte := requerimientoAprobado(t, client, norte.ID, admin.ID, pide(arroz, "10", "4"), pide(pollo, "5", "9"))
	aprobado := numeric.MustParse("5")
	itemCentro := pide(arroz, "6", "4")
	itemCentro.CantidadAprobada = &aprobado
	enCentro := requerimientoAprobado(t, client, centro.ID, admin.ID, itemCentro)
	pendiente := crear(t, client, &models.Requerimiento{
		SucursalID: centro.ID, UserID: admin.ID, Estado: models.RequerimientoPendiente, Prioridad: models.PrioridadNormal,
	})
	api := client.ActingAs(&admin)

	api.PostJSON("/api/ordenes-compra", map[string]any{"proveedor_id": proveedor.ID, "condicion": "credito"}).
		AssertInvalid("items")
	api.PostJSON("/api/ordenes-compra", map[string]any{
		"proveedor_id": proveedor.ID, "condicion": "credito", "requerimientos": []int64{enNorte.ID, pendiente.ID},
	}).AssertInvalidMessage("requerimientos", "El requerimiento #"+itoa(pendiente.ID)+" no está aprobado.")

	// Sin ítems, la orden junta lo que piden: el arroz con lo de cada sucursal y el pollo solo para norte.
	res := api.PostJSON("/api/ordenes-compra", map[string]any{
		"proveedor_id": proveedor.ID, "condicion": "credito", "entrega_en": date.Of(models.Ahora()).AddDays(3).String(),
		"requerimientos": []int64{enNorte.ID, enCentro.ID},
	}).AssertCreated().
		AssertJSONPath("data.estado", models.OrdenBorrador).
		AssertJSONPath("data.total", "105.00").
		AssertJSONPath("data.items.0.descripcion", "Arroz").
		AssertJSONPath("data.items.0.cantidad", "15.000").
		AssertJSONPath("data.items.1.cantidad", "5.000").
		AssertJSONCount("data.requerimientos", 2)
	orden := ordenCompra(t, client, res.JSON[respuestaOrden]().Data.ID)
	if d := destinoDe(t, orden, arroz.ID, centro.ID); d.Cantidad.String() != "5.000" {
		t.Fatalf("al centro van %s kg de arroz", d.Cantidad)
	}
	client.AssertDatabaseHas("requerimientos", db.Values{"id": enNorte.ID, "estado": models.RequerimientoAtendido, "atendido_por": admin.ID})
	client.AssertDatabaseHas("requerimientos", db.Values{"id": enCentro.ID, "estado": models.RequerimientoAtendido})

	// Ya atendidos, otra orden no los consolida.
	api.PostJSON("/api/ordenes-compra", map[string]any{
		"proveedor_id": proveedor.ID, "condicion": "credito", "requerimientos": []int64{enNorte.ID},
	}).AssertInvalid("requerimientos")

	enOrden := "/api/ordenes-compra/" + itoa(orden.ID)
	recepcion := func(sucursalID int64, numero string, items ...map[string]any) map[string]any {
		return map[string]any{
			"sucursal_id": sucursalID, "tipo_doc": "factura", "numero": numero, "condicion": "credito", "items": items,
		}
	}
	arrozNorte := destinoDe(t, orden, arroz.ID, norte.ID)
	polloNorte := destinoDe(t, orden, pollo.ID, norte.ID)
	arrozCentro := destinoDe(t, orden, arroz.ID, centro.ID)
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-1", map[string]any{"destino_id": arrozNorte.ID, "cantidad": "1"})).
		AssertInvalid("orden")

	// El borrador se edita: el arroz sube a S/ 4.50.
	api.PutJSON(enOrden, map[string]any{
		"proveedor_id": proveedor.ID, "condicion": "credito", "items": []map[string]any{
			{"insumo_id": arroz.ID, "costo": "4.5", "destinos": []map[string]any{
				{"sucursal_id": norte.ID, "cantidad": "10"}, {"sucursal_id": centro.ID, "cantidad": "5"},
			}},
			{"insumo_id": pollo.ID, "destinos": []map[string]any{{"sucursal_id": norte.ID, "cantidad": "5"}}},
		},
	}).AssertOK().AssertJSONPath("data.total", "112.50")
	orden = ordenCompra(t, client, orden.ID)
	arrozNorte = destinoDe(t, orden, arroz.ID, norte.ID)
	polloNorte = destinoDe(t, orden, pollo.ID, norte.ID)
	arrozCentro = destinoDe(t, orden, arroz.ID, centro.ID)

	// Aprobarla pide su permiso; aprobada ya no se edita.
	sinAprobar := userWithRole(t, client, models.RoleMesero, "ordencompra.list", "ordencompra.edit")
	client.ActingAs(&sinAprobar).PostJSON(enOrden+"/aprobacion", nil).AssertForbidden()
	api.PostJSON(enOrden+"/envio", nil).AssertInvalid("orden")
	api.PostJSON(enOrden+"/aprobacion", nil).AssertOK().AssertJSONPath("data.estado", models.OrdenAprobada).
		AssertJSONPath("data.aprobado_por", admin.ID)
	api.PutJSON(enOrden, map[string]any{"proveedor_id": proveedor.ID, "condicion": "credito", "items": []map[string]any{
		{"insumo_id": arroz.ID, "destinos": []map[string]any{{"sucursal_id": norte.ID, "cantidad": "1"}}},
	}}).AssertInvalid("orden")
	api.PostJSON(enOrden+"/envio", nil).AssertOK().AssertJSONPath("data.estado", models.OrdenEnviada)
	api.Get(enOrden+"/pdf").AssertOK().AssertHeader("Content-Type", "application/pdf")

	// Llega parte a norte: el arroz y el pollo (perecible, con vencimiento) entran a su stock.
	vence := date.Of(models.Ahora()).AddDays(4).String()
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-10",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "6"},
		map[string]any{"destino_id": polloNorte.ID, "cantidad": "5"},
	)).AssertInvalidMessage("items.1.vence_en", "Es perecible: indica su vencimiento.")
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-10",
		map[string]any{"destino_id": arrozCentro.ID, "cantidad": "1"},
	)).AssertInvalidMessage("items.0.destino_id", "Este ítem no va a esta sucursal.")
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-10",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "6"},
		map[string]any{"destino_id": polloNorte.ID, "cantidad": "5", "vence_en": vence, "codigo": "P-1"},
	)).AssertCreated().
		AssertJSONPath("data.estado", models.OrdenParcial).
		AssertJSONCount("data.recepciones", 1).
		AssertJSONPath("data.recepciones.0.compra.total", "72.00")
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": norte.ID, "cantidad": "6.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": pollo.ID, "sucursal_id": norte.ID, "cantidad": "5.000"})
	client.AssertDatabaseMissing("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": centro.ID})
	client.AssertDatabaseHas("insumo_lotes", db.Values{"insumo_id": pollo.ID, "sucursal_id": norte.ID, "codigo": "P-1", "vence_en": vence})
	client.AssertDatabaseHas("orden_compra_destinos", db.Values{"id": arrozNorte.ID, "recibida": "6.000"})
	client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": arroz.ID, "sucursal_id": norte.ID})
	client.AssertDatabaseHas("proveedor_sucursal", db.Values{"proveedor_id": proveedor.ID, "sucursal_id": norte.ID})

	// La factura queda como compra de norte, a crédito: va a cuentas por pagar.
	compra, err := model.Query[models.Compra]().WhereEq("numero", "F001-10").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if compra.SucursalID != norte.ID || compra.Condicion != models.CompraCredito || *compra.ProveedorID != proveedor.ID {
		t.Fatalf("la compra de la recepción quedó mal: %+v", compra)
	}
	client.AssertDatabaseHas("inventario_movimientos", db.Values{
		"sucursal_id": norte.ID, "insumo_id": arroz.ID, "cantidad": "6.000",
		"motivo": "Compra #" + itoa(compra.ID) + " · OC #" + itoa(orden.ID),
	})
	api.GetJSON("/api/cuentas-por-pagar").AssertOK().AssertJSONCount("data", 1).
		AssertJSONPath("data.0.id", compra.ID).AssertJSONPath("data.0.total", "72.00")
	itemsNorte, err := model.Query[models.RequerimientoItem]().WhereEq("requerimiento_id", enNorte.ID).OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if itemsNorte[0].CantidadRecibida == nil || itemsNorte[0].CantidadRecibida.String() != "6.000" {
		t.Fatalf("el requerimiento de norte no anotó lo recibido: %v", itemsNorte[0].CantidadRecibida)
	}

	// No llega más de lo que falta, ni se repite la factura; con parte recibida no se anula.
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-11",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "5"},
	)).AssertInvalidMessage("items.0.cantidad", "Solo falta recibir 4 kg.")
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-10",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "1"},
	)).AssertInvalid("numero")
	api.PostJSON(enOrden+"/anulacion", map[string]any{"motivo": "Ya no"}).AssertInvalid("motivo")

	// Lo del centro llega al contado: entra a su stock y no queda deuda.
	api.PostJSON(enOrden+"/recepciones", map[string]any{
		"sucursal_id": centro.ID, "tipo_doc": "guia", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"destino_id": arrozCentro.ID, "cantidad": "5", "costo": "4.4"}},
	}).AssertCreated().AssertJSONPath("data.estado", models.OrdenParcial)
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": centro.ID, "cantidad": "5.000"})
	api.GetJSON("/api/cuentas-por-pagar").AssertJSONCount("data", 1)

	// Con lo último de norte queda recibida.
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-12",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "4"},
	)).AssertCreated().AssertJSONPath("data.estado", models.OrdenRecibida)
	api.PostJSON(enOrden+"/recepciones", recepcion(norte.ID, "F001-13",
		map[string]any{"destino_id": arrozNorte.ID, "cantidad": "1"},
	)).AssertInvalid("orden")

	// Anular la compra de una recepción la descuenta: la orden vuelve a parcial y el stock sale.
	api.PostJSON("/api/compras/"+itoa(compra.ID)+"/anulacion", map[string]any{"motivo": "Factura mal emitida"}).AssertOK()
	client.AssertDatabaseHas("ordenes_compra", db.Values{"id": orden.ID, "estado": models.OrdenParcial})
	client.AssertDatabaseHas("orden_compra_destinos", db.Values{"id": arrozNorte.ID, "recibida": "4.000"})
	client.AssertDatabaseHas("orden_compra_destinos", db.Values{"id": polloNorte.ID, "recibida": "0.000"})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": arroz.ID, "sucursal_id": norte.ID, "cantidad": "4.000"})
	api.GetJSON(enOrden).AssertOK().AssertJSONPath("data.estado", models.OrdenParcial)
}

func TestOrdenCompraSeAnulaMientrasNoLlegueNada(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, permisosOrden...)
	centro := client.Create(factories.Sucursal)
	norte := client.Create(factories.Sucursal)
	proveedor := proveedorDeOrden(t, client, "Abarrotes Lima SAC")
	azucar := insumoConCosto(t, client, "Azúcar", "kg", "3")
	pedido := requerimientoAprobado(t, client, norte.ID, admin.ID, pide(azucar, "8", "3"))
	api := client.ActingAs(&admin)
	nueva := func(requerimientos ...int64) models.OrdenCompra {
		t.Helper()
		res := api.PostJSON("/api/ordenes-compra", map[string]any{
			"proveedor_id": proveedor.ID, "condicion": "contado", "requerimientos": requerimientos,
			"items": []map[string]any{{"insumo_id": azucar.ID, "destinos": []map[string]any{{"sucursal_id": norte.ID, "cantidad": "8"}}}},
		}).AssertCreated()
		return ordenCompra(t, client, res.JSON[respuestaOrden]().Data.ID)
	}

	// Quien tiene una sucursal fija no compra para otra ni gestiona órdenes que van a otras.
	deCentro := userWithRole(t, client, models.RoleAdmin, permisosOrden...)
	asignarSucursal(t, client, &deCentro, centro.ID)
	client.ActingAs(&deCentro).PostJSON("/api/ordenes-compra", map[string]any{
		"proveedor_id": proveedor.ID, "condicion": "contado",
		"items": []map[string]any{{"insumo_id": azucar.ID, "destinos": []map[string]any{{"sucursal_id": norte.ID, "cantidad": "1"}}}},
	}).AssertInvalidMessage("items.0.destinos.0.sucursal_id", "No compras para esa sucursal.")

	// Un borrador se borra y suelta su requerimiento.
	borrador := nueva(pedido.ID)
	client.ActingAs(&deCentro).GetJSON("/api/ordenes-compra/" + itoa(borrador.ID)).AssertNotFound()
	client.ActingAs(&deCentro).GetJSON("/api/ordenes-compra").AssertOK().AssertJSONCount("data", 0)
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAtendido})
	api.DeleteJSON("/api/ordenes-compra/" + itoa(borrador.ID)).AssertNoContent()
	client.AssertDatabaseMissing("ordenes_compra", db.Values{"id": borrador.ID})
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAprobado, "atendido_por": nil})

	// Una orden enviada se anula y suelta su requerimiento; anulada ya no se recibe.
	orden := nueva(pedido.ID)
	enOrden := "/api/ordenes-compra/" + itoa(orden.ID)
	api.PostJSON(enOrden+"/aprobacion", nil).AssertOK()
	api.DeleteJSON(enOrden).AssertInvalid("orden")
	api.PostJSON(enOrden+"/envio", nil).AssertOK()
	api.PostJSON(enOrden+"/anulacion", map[string]any{}).AssertInvalid("motivo")
	api.PostJSON(enOrden+"/anulacion", map[string]any{"motivo": "El proveedor no tiene stock"}).AssertOK().
		AssertJSONPath("data.estado", models.OrdenAnulada).
		AssertJSONPath("data.motivo_anulacion", "El proveedor no tiene stock")
	client.AssertDatabaseHas("requerimientos", db.Values{"id": pedido.ID, "estado": models.RequerimientoAprobado})
	destino := destinoDe(t, orden, azucar.ID, norte.ID)
	api.PostJSON(enOrden+"/recepciones", map[string]any{
		"sucursal_id": norte.ID, "tipo_doc": "ninguno", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"destino_id": destino.ID, "cantidad": "8"}},
	}).AssertInvalid("orden")
	api.PostJSON(enOrden+"/anulacion", map[string]any{"motivo": "Otra vez"}).AssertInvalid("motivo")

	// Si llegó algo, primero se anula su compra; entonces la orden vuelve a enviada y se anula.
	otra := nueva()
	enOtra := "/api/ordenes-compra/" + itoa(otra.ID)
	api.PostJSON(enOtra+"/aprobacion", nil).AssertOK()
	api.PostJSON(enOtra+"/envio", nil).AssertOK()
	api.PostJSON(enOtra+"/recepciones", map[string]any{
		"sucursal_id": norte.ID, "tipo_doc": "ninguno", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"destino_id": destinoDe(t, otra, azucar.ID, norte.ID).ID, "cantidad": "3"}},
	}).AssertCreated()
	api.PostJSON(enOtra+"/anulacion", map[string]any{"motivo": "No"}).
		AssertInvalidMessage("motivo", "Ya llegó mercadería de esta orden: anula primero las compras de sus recepciones.")
	recepcion, err := model.Query[models.OrdenCompraRecepcion]().WhereEq("orden_compra_id", otra.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/compras/"+itoa(recepcion.CompraID)+"/anulacion", map[string]any{"motivo": "Error"}).AssertOK()
	client.AssertDatabaseHas("ordenes_compra", db.Values{"id": otra.ID, "estado": models.OrdenEnviada})
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": azucar.ID, "sucursal_id": norte.ID, "cantidad": "0.000"})
	api.PostJSON(enOtra+"/anulacion", map[string]any{"motivo": "No"}).AssertOK()
}

func TestOrdenesCompraPidenSesionYPermiso(t *testing.T) {
	client := tests.New(t)
	client.GetJSON("/api/ordenes-compra").AssertUnauthorized()

	cajero := userWithRole(t, client, models.RoleAdmin, "compra.list")
	client.ActingAs(&cajero).GetJSON("/api/ordenes-compra").AssertForbidden()
	client.ActingAs(&cajero).PostJSON("/api/ordenes-compra", map[string]any{}).AssertForbidden()

	admin := userWithRole(t, client, models.RoleAdmin, permisosOrden...)
	client.ActingAs(&admin).Get("/ordenes-compra").AssertOK().AssertInertia("OrdenesCompra/Index")
}

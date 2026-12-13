package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// cartaConModificadores arma una sucursal con un lomo saltado (S/ 25) que lleva término (obligatorio,
// elige 1) y adicionales (hasta 2, queso +S/ 3 que gasta 0.05 kg de queso), y una gaseosa.
type cartaConModificadores struct {
	sucursal  models.Sucursal
	mesa      models.Mesa
	lomo      models.Producto
	gaseosa   models.Producto
	termino   models.ModificadorGrupo
	adicional models.ModificadorGrupo
	queso     models.Insumo
	opcion    map[string]int64
}

func nuevaCartaConModificadores(t *testing.T, client *laraveltest.Client) cartaConModificadores {
	t.Helper()
	ctx := client.Context()
	sucursal := client.Create(factories.Sucursal)
	c := cartaConModificadores{
		sucursal: sucursal,
		mesa:     recargarMesa(t, client, crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "4").ID),
		lomo:     crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado"),
		gaseosa:  crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Bebidas").ID, "Inca Kola"),
		opcion:   map[string]int64{},
	}

	c.queso = models.Insumo{Nombre: "Queso", Categoria: "cocina", Unidad: "kg", Activo: true}
	if err := model.Create(ctx, &c.queso); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Insumos, sucursal.ID, c.queso.ID)

	c.termino = crearGrupo(t, client, sucursal.ID, "Término", 1, 1, true, c.opcion, "3/4", "0", "Bien cocido", "0")
	c.adicional = crearGrupo(t, client, sucursal.ID, "Adicionales", 0, 2, false, c.opcion, "Queso", "3", "Huevo", "2", "Palta", "4")
	if _, err := db.Table("modificador_opciones").WhereEq("id", c.opcion["Queso"]).
		Update(ctx, db.Values{"insumo_id": c.queso.ID, "cantidad": "0.050"}); err != nil {
		t.Fatal(err)
	}
	if err := model.Attach(ctx, &c.lomo, "modificadores", c.termino.ID, c.adicional.ID); err != nil {
		t.Fatal(err)
	}

	return c
}

func crearGrupo(t *testing.T, client *laraveltest.Client, sucursalID int64, nombre string, minimo, maximo int, obligatorio bool, ids map[string]int64, opciones ...string) models.ModificadorGrupo {
	t.Helper()
	grupo := models.ModificadorGrupo{SucursalID: sucursalID, Nombre: nombre, Minimo: minimo, Maximo: maximo, Obligatorio: obligatorio}
	if err := model.Create(client.Context(), &grupo); err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(opciones); i += 2 {
		o := models.ModificadorOpcion{ModificadorGrupoID: grupo.ID, Nombre: opciones[i], Precio: numeric.MustParse(opciones[i+1]), Activo: true}
		if err := model.Create(client.Context(), &o); err != nil {
			t.Fatal(err)
		}
		ids[o.Nombre] = o.ID
	}

	return grupo
}

func buscar[T any](t *testing.T, client *laraveltest.Client, campo string, valor any) T {
	t.Helper()
	encontrado, err := model.Query[T]().WhereEq(campo, valor).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return encontrado
}

func abrirMesa(t *testing.T, client *laraveltest.Client, user models.User, mesa models.Mesa) models.Pedido {
	t.Helper()
	client.ActingAs(&user).PostJSON("/api/mesas/"+itoa(mesa.ID)+"/pedidos", map[string]any{"personas": 2}).AssertCreated()
	pedido, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).OrderByDesc("id").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return pedido
}

func TestGruposDeModificadoresSeGestionanYSeAsignan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"modificador.list", "modificador.create", "modificador.edit", "modificador.delete", "producto.list", "producto.edit")
	sucursal := client.Create(factories.Sucursal)
	otra := client.Create(factories.Sucursal)
	lomo := crearProducto(t, client, crearCategoria(t, client, sucursal.ID, "Fondos").ID, "Lomo saltado")
	queso := models.Insumo{Nombre: "Queso", Categoria: "cocina", Unidad: "kg", Activo: true}
	if err := model.Create(client.Context(), &queso); err != nil {
		t.Fatal(err)
	}
	ajena := crearGrupo(t, client, otra.ID, "Salsas", 0, 1, false, map[string]int64{}, "Ají", "0")
	api := client.ActingAs(&admin)
	ruta := "/api/sucursales/" + itoa(sucursal.ID) + "/modificadores"

	api.PostJSON(ruta, map[string]any{"nombre": "Adicionales", "minimo": 3, "maximo": 2, "opciones": []any{}}).
		AssertInvalidMessage("opciones", "Agrega al menos una opción.")
	api.PostJSON(ruta, map[string]any{"nombre": "Adicionales", "maximo": 2, "opciones": []map[string]any{
		{"nombre": "queso", "precio": "-1", "activo": true},
	}}).AssertInvalid("opciones.0.precio")
	api.PostJSON(ruta, map[string]any{"nombre": "Adicionales", "minimo": 3, "maximo": 2, "opciones": []map[string]any{
		{"nombre": "Queso", "precio": "3", "activo": true},
	}}).AssertInvalidMessage("minimo", "El mínimo no puede pasar del máximo.")
	api.PostJSON(ruta, map[string]any{"nombre": "Adicionales", "minimo": 0, "maximo": 2, "opciones": []map[string]any{
		{"nombre": "Queso", "precio": "3", "activo": true, "insumo_id": queso.ID, "cantidad": "0.05"},
		{"nombre": "queso", "precio": "1", "activo": true},
	}}).
		AssertInvalidMessage("opciones.0.insumo_id", "Ese insumo no está asignado a esta sucursal.").
		AssertInvalidMessage("opciones.1.nombre", "Esta opción ya está en el grupo.")

	asignar(t, client, catalogo.Insumos, sucursal.ID, queso.ID)
	api.PostJSON(ruta, map[string]any{"nombre": "Adicionales", "minimo": 0, "maximo": 2, "opciones": []map[string]any{
		{"nombre": "Queso", "precio": "3", "activo": true, "insumo_id": queso.ID, "cantidad": "0.05"},
		{"nombre": "Huevo", "precio": "2", "activo": true},
	}}).AssertCreated().AssertJSONPath("data.opciones.0.cantidad", "0.050").AssertJSONCount("data.opciones", 2)
	grupoID := buscar[models.ModificadorGrupo](t, client, "nombre", "Adicionales").ID
	quesoID := buscar[models.ModificadorOpcion](t, client, "nombre", "Queso").ID

	// Se edita una opción, se agrega otra y la que no viene se borra.
	api.PutJSON("/api/modificadores/"+itoa(grupoID), map[string]any{"nombre": "Adicionales", "minimo": 0, "maximo": 3, "opciones": []map[string]any{
		{"id": quesoID, "nombre": "Queso andino", "precio": "3.5", "activo": true},
		{"nombre": "Palta", "precio": "4", "activo": true},
		{"id": 99999, "nombre": "Tocino", "precio": "4", "activo": true},
	}}).AssertInvalidMessage("opciones.2.id", "Esa opción no es de este grupo.")
	api.PutJSON("/api/modificadores/"+itoa(grupoID), map[string]any{"nombre": "Adicionales", "minimo": 0, "maximo": 3, "opciones": []map[string]any{
		{"id": quesoID, "nombre": "Queso andino", "precio": "3.5", "activo": true},
		{"nombre": "Palta", "precio": "4", "activo": true},
	}}).AssertOK().AssertJSONCount("data.opciones", 2).AssertJSONPath("data.opciones.0.id", quesoID)
	client.AssertDatabaseHas("modificador_opciones", db.Values{"id": quesoID, "nombre": "Queso andino", "precio": "3.50", "insumo_id": nil})
	client.AssertDatabaseMissing("modificador_opciones", db.Values{"nombre": "Huevo"})

	// Se asigna al producto: solo grupos de la carta de su sucursal.
	producto := map[string]any{"categoria_id": lomo.CategoriaID, "nombre": "Lomo saltado", "precio": "25", "activo": true}
	producto["modificadores"] = []int64{ajena.ID}
	api.PutJSON("/api/productos/"+itoa(lomo.ID), producto).
		AssertInvalidMessage("modificadores.0", "Elige grupos de modificadores de esta sucursal.")
	producto["modificadores"] = []int64{grupoID}
	api.PutJSON("/api/productos/"+itoa(lomo.ID), producto).AssertOK().AssertJSONPath("data.modificadores.0.nombre", "Adicionales")
	delete(producto, "modificadores")
	api.PutJSON("/api/productos/"+itoa(lomo.ID), producto).AssertOK().AssertJSONCount("data.modificadores", 1)
	client.AssertDatabaseHas("modificador_grupo_producto", db.Values{"producto_id": lomo.ID, "modificador_grupo_id": grupoID})

	api.GetJSON(ruta).AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.productos_count", 1)
	api.GetJSON("/api/modificadores/" + itoa(ajena.ID)).AssertOK()
	client.ActingAs(&admin).Get("/sucursales/"+itoa(sucursal.ID)+"/productos").AssertOK().
		AssertInertia("Productos/Index").AssertProp("modificadores.0.nombre", "Adicionales")

	api.DeleteJSON("/api/modificadores/" + itoa(grupoID)).AssertNoContent()
	client.AssertDatabaseMissing("modificador_grupo_producto", db.Values{"producto_id": lomo.ID})

	mesero := userWithRole(t, client, models.RoleMesero, "producto.list")
	client.ActingAs(&mesero).PostJSON(ruta, map[string]any{"nombre": "Salsas"}).AssertForbidden()
}

func TestPedidoConModificadoresCobraLosExtrasYLosMuestraEnCocina(t *testing.T) {
	client := tests.New(t)
	c := nuevaCartaConModificadores(t, client)
	mozo := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create", "pedido.cuenta", "cocina.list",
		"caja.list", "caja.abrir", "pedido.cobrar")
	pedido := abrirMesa(t, client, mozo, c.mesa)
	api := client.ActingAs(&mozo)
	envio := "/api/pedidos/" + itoa(pedido.ID) + "/envios"
	lomo := func(opciones ...int64) map[string]any {
		return map[string]any{"producto_id": c.lomo.ID, "cantidad": 2, "opciones": opciones}
	}

	api.PostJSON(envio, map[string]any{"items": []any{lomo()}}).
		AssertInvalidMessage("items.0.opciones", "Elige Término.")
	api.PostJSON(envio, map[string]any{"items": []any{lomo(c.opcion["3/4"], c.opcion["Bien cocido"])}}).
		AssertInvalidMessage("items.0.opciones", "Elige como máximo 1 en Término.")
	api.PostJSON(envio, map[string]any{"items": []any{lomo(c.opcion["3/4"], c.opcion["Queso"], c.opcion["Huevo"], c.opcion["Palta"])}}).
		AssertInvalidMessage("items.0.opciones", "Elige como máximo 2 en Adicionales.")
	api.PostJSON(envio, map[string]any{"items": []any{
		lomo(c.opcion["3/4"], 99999),
		map[string]any{"producto_id": c.gaseosa.ID, "cantidad": 1, "opciones": []int64{c.opcion["Queso"]}},
	}}).
		AssertInvalidMessage("items.0.opciones", "Alguna opción elegida no es de este plato o ya no está disponible.").
		AssertInvalidMessage("items.1.opciones", "Alguna opción elegida no es de este plato o ya no está disponible.")
	api.PostJSON(envio, map[string]any{"items": []any{map[string]any{
		"producto_id": c.gaseosa.ID, "cantidad": 1, "componentes": []int64{1},
	}}}).AssertInvalidMessage("items.0.componentes", "Este plato no es un combo.")
	client.AssertDatabaseCount("pedido_items", 0)

	// El precio sale de la carta, no del cliente: 25 + 3 (queso) + 2 (huevo).
	api.PostJSON(envio, map[string]any{"items": []any{
		map[string]any{"producto_id": c.lomo.ID, "cantidad": 2, "precio": "1", "opciones": []int64{c.opcion["Huevo"], c.opcion["3/4"], c.opcion["Queso"]}},
		map[string]any{"producto_id": c.gaseosa.ID, "cantidad": 1},
	}}).AssertCreated().
		AssertJSONPath("data.items.0.precio", "30.00").
		AssertJSONPath("data.items.0.opciones.0.grupo", "Término").
		AssertJSONPath("data.items.0.opciones.0.nombre", "3/4").
		AssertJSONPath("data.items.0.opciones.1.nombre", "Queso").
		AssertJSONPath("data.items.0.opciones.1.precio", "3.00").
		AssertJSONPath("data.items.1.opciones", nil)
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "total": "85.00"})

	// El queso extra sale del stock: 2 porciones de 0.05 kg.
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": c.queso.ID, "sucursal_id": c.sucursal.ID, "cantidad": "-0.100"})

	// La cocina ve lo elegido.
	api.GetJSON("/api/sucursales/"+itoa(c.sucursal.ID)+"/cocina").AssertOK().
		AssertJSONPath("data.0.nombre", "Lomo saltado").
		AssertJSONPath("data.0.opciones.0.nombre", "3/4").
		AssertJSONPath("data.0.opciones.2.nombre", "Huevo")
	client.ActingAs(&mozo).Get("/sucursales/" + itoa(c.sucursal.ID) + "/cocina").AssertOK().AssertSee("3/4")

	// El comprobante lleva lo elegido en la descripción y cuadra el total y el IGV.
	serie := models.Serie{SucursalID: c.sucursal.ID, Tipo: models.TipoNotaVenta, Serie: "NV01"}
	if err := model.Create(client.Context(), &serie); err != nil {
		t.Fatal(err)
	}
	api.PostJSON("/api/pedidos/"+itoa(pedido.ID)+"/cuenta", nil).AssertOK()
	caja := client.ActingAs(&mozo).From("/caja")
	caja.PostJSON("/sucursales/"+itoa(c.sucursal.ID)+"/caja", map[string]any{"monto_inicial": "100"}).AssertRedirect("/caja")
	caja.PostJSON("/pedidos/"+itoa(pedido.ID)+"/cobro", map[string]any{
		"pagos":       []map[string]any{{"metodo": "efectivo", "monto": "85"}},
		"comprobante": map[string]any{"tipo": models.TipoNotaVenta},
	}).AssertRedirect("/caja")
	comprobante := comprobanteDe(t, client, models.TipoNotaVenta, "NV01")
	if comprobante.Total.String() != "85.00" || comprobante.OpGravadas.Add(comprobante.IGV).String() != "85.00" {
		t.Fatalf("totales del comprobante: %s + %s = %s", comprobante.OpGravadas, comprobante.IGV, comprobante.Total)
	}
	client.AssertDatabaseHas("comprobante_lineas", db.Values{
		"comprobante_id": comprobante.ID, "descripcion": "Lomo saltado (3/4, +Queso, +Huevo)", "total": "60.00",
	})
	client.AssertDatabaseHas("comprobante_lineas", db.Values{"comprobante_id": comprobante.ID, "descripcion": "Inca Kola"})
}

func TestComboEligeUnPlatoPorGrupoYDescuentaSusRecetas(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.list", "producto.create", "producto.edit", "producto.delete",
		"pedido.list", "pedido.create")
	sucursal := client.Create(factories.Sucursal)
	mesa := crearMesa(t, client, crearArea(t, client, sucursal.ID, "Salón").ID, "1")
	entradas := crearCategoria(t, client, sucursal.ID, "Entradas")
	fondos := crearCategoria(t, client, sucursal.ID, "Fondos")
	causa := crearProducto(t, client, entradas.ID, "Causa")
	tequenos := crearProducto(t, client, entradas.ID, "Tequeños")
	lomo := crearProducto(t, client, fondos.ID, "Lomo saltado")
	refresco := crearProducto(t, client, fondos.ID, "Refresco")
	otra := crearProducto(t, client, crearCategoria(t, client, client.Create(factories.Sucursal).ID, "Fondos").ID, "Ceviche")
	papa := models.Insumo{Nombre: "Papa amarilla", Categoria: "cocina", Unidad: "kg", Activo: true}
	if err := model.Create(client.Context(), &papa); err != nil {
		t.Fatal(err)
	}
	asignar(t, client, catalogo.Insumos, sucursal.ID, papa.ID)
	api := client.ActingAs(&admin)
	api.PutJSON("/api/productos/"+itoa(causa.ID)+"/receta", map[string]any{"insumos": []map[string]any{{"insumo_id": papa.ID, "cantidad": "0.15"}}}).AssertOK()

	api.PutJSON("/api/productos/"+itoa(lomo.ID)+"/combo", map[string]any{"grupos": []any{}}).
		AssertInvalidMessage("grupos", "Este producto no es un combo: cámbialo a tipo combo primero.")

	// Menú del día: de lunes a viernes, de 12:00 a 16:00.
	api.PostJSON("/api/sucursales/"+itoa(sucursal.ID)+"/productos", map[string]any{
		"categoria_id": fondos.ID, "nombre": "Menú del día", "precio": "18", "activo": true, "tipo": "combo",
		"dias": []int{1, 2, 3, 4, 5}, "hora_desde": "12:00", "hora_hasta": "16:00",
	}).AssertCreated().AssertJSONPath("data.tipo", "combo").AssertJSONPath("data.dias", "1,2,3,4,5")
	menu := buscar[models.Producto](t, client, "nombre", "Menú del día").ID
	combo := "/api/productos/" + itoa(menu) + "/combo"

	api.PutJSON(combo, map[string]any{"grupos": []map[string]any{
		{"nombre": "Entrada", "platos": []map[string]any{{"producto_id": causa.ID}, {"producto_id": causa.ID}}},
		{"nombre": "Fondo", "platos": []map[string]any{{"producto_id": otra.ID}, {"producto_id": menu}}},
	}}).
		AssertInvalidMessage("grupos.0.platos.1.producto_id", "Este plato ya está en el grupo.").
		AssertInvalidMessage("grupos.1.platos.0.producto_id", "Elige un plato de la carta de esta sucursal.").
		AssertInvalidMessage("grupos.1.platos.1.producto_id", "Un combo no puede llevar otro combo.")
	api.PutJSON(combo, map[string]any{"grupos": []map[string]any{
		{"nombre": "Entrada", "platos": []map[string]any{{"producto_id": causa.ID}, {"producto_id": tequenos.ID, "extra": "2"}}},
		{"nombre": "Fondo", "platos": []map[string]any{{"producto_id": lomo.ID}}},
		{"nombre": "Bebida", "platos": []map[string]any{{"producto_id": refresco.ID}}},
	}}).AssertOK().AssertJSONCount("data.componentes", 4)
	causaID := buscar[models.ComboComponente](t, client, "producto_id", causa.ID).ID
	tequenosID := buscar[models.ComboComponente](t, client, "producto_id", tequenos.ID).ID

	// Volver a guardar conserva los ids de lo que sigue en el combo.
	api.PutJSON(combo, map[string]any{"grupos": []map[string]any{
		{"nombre": "Entrada", "platos": []map[string]any{{"producto_id": causa.ID}, {"producto_id": tequenos.ID, "extra": "2"}}},
		{"nombre": "Fondo", "platos": []map[string]any{{"producto_id": lomo.ID}}},
		{"nombre": "Bebida", "platos": []map[string]any{{"producto_id": refresco.ID}}},
	}}).AssertOK().AssertJSONPath("data.componentes.0.id", causaID)

	// Un plato dentro de un combo no se elimina ni se vuelve combo.
	api.DeleteJSON("/api/productos/"+itoa(lomo.ID)).
		AssertInvalidMessage("producto", "Este producto va dentro de un combo; quítalo del combo antes de eliminarlo.")
	api.PutJSON("/api/productos/"+itoa(lomo.ID), map[string]any{
		"categoria_id": fondos.ID, "nombre": "Lomo saltado", "precio": "25", "activo": true, "tipo": "combo",
	}).AssertInvalidMessage("tipo", "Este producto va dentro de un combo: no puede ser un combo.")

	// Fuera de su horario no sale en la carta ni se puede pedir.
	client.TravelTo(time.Date(2026, 12, 7, 20, 0, 0, 0, models.Lima))
	pedido := abrirMesa(t, client, admin, mesa)
	envio := "/api/pedidos/" + itoa(pedido.ID) + "/envios"
	menuDelDia := func(componentes ...int64) map[string]any {
		return map[string]any{"items": []any{map[string]any{"producto_id": menu, "cantidad": 2, "componentes": componentes}}}
	}
	client.ActingAs(&admin).Get("/pedidos/" + itoa(pedido.ID)).AssertOK().AssertDontSee("Menú del día")
	api.PostJSON(envio, menuDelDia(causaID)).
		AssertInvalidMessage("items.0.producto_id", "Menú del día no está disponible a esta hora.")

	// Lunes a mediodía.
	client.TravelTo(time.Date(2026, 12, 7, 13, 0, 0, 0, models.Lima))
	client.ActingAs(&admin).Get("/pedidos/"+itoa(pedido.ID)).AssertOK().AssertSee("Menú del día").
		AssertProp("carta.1.productos.1.componentes.0.producto.nombre", "Causa")
	api.PostJSON(envio, menuDelDia()).AssertInvalidMessage("items.0.componentes", "Elige 1 en Entrada.")
	api.PostJSON(envio, menuDelDia(causaID, tequenosID)).AssertInvalidMessage("items.0.componentes", "Elige 1 en Entrada.")

	// Los grupos de un solo plato se eligen solos; los tequeños suman S/ 2.
	api.PostJSON(envio, menuDelDia(tequenosID)).AssertCreated().
		AssertJSONPath("data.items.0.precio", "20.00").
		AssertJSONPath("data.items.0.opciones.0.grupo", "Entrada").
		AssertJSONPath("data.items.0.opciones.0.nombre", "Tequeños").
		AssertJSONPath("data.items.0.opciones.1.nombre", "Lomo saltado").
		AssertJSONPath("data.items.0.opciones.2.nombre", "Refresco")
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "total": "40.00"})
	client.AssertDatabaseCount("inventario_movimientos", 0)

	// Con causa se descuenta su receta: 2 menús, 0.15 kg de papa cada uno.
	api.PostJSON(envio, menuDelDia(causaID)).AssertCreated()
	client.AssertDatabaseHas("insumo_stocks", db.Values{"insumo_id": papa.ID, "sucursal_id": sucursal.ID, "cantidad": "-0.300"})
	client.AssertDatabaseHas("pedidos", db.Values{"id": pedido.ID, "total": "76.00"})

	// Si un plato elegible deja de venderse, ya no se puede elegir.
	if err := model.Update(client.Context(), &tequenos, db.Values{"activo": false}); err != nil {
		t.Fatal(err)
	}
	api.PostJSON(envio, menuDelDia(tequenosID)).
		AssertInvalidMessage("items.0.componentes", "Algún plato elegido no es parte de este combo o ya no está disponible.")
}

func TestCartaQRPideConModificadores(t *testing.T) {
	client := tests.New(t)
	c := nuevaCartaConModificadores(t, client)
	mesero := userWithRole(t, client, models.RoleMesero, "pedido.list", "pedido.create")
	carta := "/carta/" + *c.mesa.QrToken

	client.Get(carta).AssertOK().
		AssertProp("carta.1.productos.0.modificadores.0.nombre", "Término").
		AssertProp("carta.1.productos.0.modificadores.1.opciones.0.precio", "3.00")

	lomo := func(opciones ...int64) map[string]any {
		return map[string]any{"items": []any{map[string]any{"producto_id": c.lomo.ID, "cantidad": 1, "opciones": opciones}}}
	}
	client.PostJSON(carta+"/pedidos", lomo(c.opcion["Queso"])).AssertInvalidMessage("items.0.opciones", "Elige Término.")
	client.PostJSON(carta+"/pedidos", lomo(c.opcion["Bien cocido"], c.opcion["Palta"])).AssertRedirectContains("/mi-pedido/")
	solicitud := pedidoQR(t, client)
	if solicitud.Total.String() != "29.00" || len(solicitud.Items[0].Elecciones()) != 2 {
		t.Fatalf("pedido QR: %s %+v", solicitud.Total, solicitud.Items)
	}
	client.Get("/mi-pedido/"+solicitud.Codigo).AssertOK().AssertProp("pedido.items.0.opciones.1.nombre", "Palta")

	client.ActingAs(&mesero).PostJSON("/api/pedidos-qr/"+itoa(solicitud.ID)+"/confirmacion", nil).AssertCreated().
		AssertJSONPath("data.items.0.precio", "29.00").
		AssertJSONPath("data.items.0.opciones.0.nombre", "Bien cocido")
}

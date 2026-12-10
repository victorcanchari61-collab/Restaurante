package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/catalogo"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// asignar deja los registros del catálogo (insumos, proveedores o cupones) asignados a la sucursal.
func asignar(t *testing.T, client *laraveltest.Client, c catalogo.Catalogo, sucursalID int64, ids ...int64) {
	t.Helper()
	if err := c.Asignar(client.Context(), sucursalID, ids...); err != nil {
		t.Fatal(err)
	}
}

// asignarATodas los asigna a todas las sucursales que ya existen.
func asignarATodas(t *testing.T, client *laraveltest.Client, c catalogo.Catalogo, ids ...int64) {
	t.Helper()
	sucursales, err := db.Table("sucursales").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sucursales {
		asignar(t, client, c, s, ids...)
	}
}

func TestCatalogoSeAsignaASucursales(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin,
		"insumo.list", "insumo.create", "insumo.edit", "proveedor.list", "proveedor.create", "proveedor.edit",
		"cupon.list", "cupon.create", "cupon.edit")
	mar, pollo := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	web := client.ActingAs(&admin)

	// Insumos: se crea en la marisquería y luego se suma la pollería; editar sin sucursales no las cambia.
	web.From("/insumos").PostJSON("/insumos", map[string]any{"nombre": "Limón", "categoria": "cocina", "unidad": "kg",
		"activo": true, "sucursales": []int64{mar.ID}}).AssertRedirect("/insumos")
	limon, err := model.Query[models.Insumo]().WhereEq("nombre", "Limón").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": limon.ID, "sucursal_id": mar.ID})
	client.AssertDatabaseMissing("insumo_sucursal", db.Values{"insumo_id": limon.ID, "sucursal_id": pollo.ID})
	web.PutJSON("/api/insumos/"+itoa(limon.ID), map[string]any{"nombre": "Limón", "categoria": "cocina", "unidad": "kg",
		"activo": true, "sucursales": []int64{pollo.ID, mar.ID, 999999}}).AssertInvalid("sucursales.2")
	web.PutJSON("/api/insumos/"+itoa(limon.ID), map[string]any{"nombre": "Limón", "categoria": "cocina", "unidad": "kg",
		"activo": true, "sucursales": []int64{}}).AssertInvalidMessage("sucursales", "Asigna al menos una sucursal.")
	web.PutJSON("/api/insumos/"+itoa(limon.ID), map[string]any{"nombre": "Limón", "categoria": "cocina", "unidad": "kg",
		"activo": true, "sucursales": []int64{pollo.ID, mar.ID}}).AssertOK().AssertJSONCount("data.sucursales", 2)
	web.PutJSON("/api/insumos/"+itoa(limon.ID), map[string]any{"nombre": "Limón sutil", "categoria": "cocina", "unidad": "kg",
		"activo": true}).AssertOK().AssertJSONCount("data.sucursales", 2)
	papa := crear(t, client, &models.Insumo{Nombre: "Papa", Categoria: "cocina", Unidad: "kg", Activo: true})
	asignar(t, client, catalogo.Insumos, pollo.ID, papa.ID)

	web.GetJSON("/api/insumos").AssertOK().AssertJSONCount("data", 2)
	web.GetJSON("/api/insumos?sucursal="+itoa(mar.ID)).AssertOK().
		AssertJSONCount("data", 1).AssertJSONPath("data.0.nombre", "Limón sutil")
	web.Get("/insumos?sucursal="+itoa(pollo.ID)).AssertOK().AssertInertia("Insumos/Index").
		AssertProp("filtros.sucursal", pollo.ID).
		AssertProp("insumos.1.nombre", "Papa").
		AssertPropMissing("insumos.2")

	// Proveedores y cupones: igual, una sola ficha por RUC o código para toda la empresa.
	web.PostJSON("/api/proveedores", map[string]any{"tipo_doc": "ruc", "num_doc": "20123456789", "razon_social": "Mar SAC",
		"rubro": "otro", "activo": true, "sucursales": []int64{mar.ID}}).AssertCreated().
		AssertJSONPath("data.sucursales.0.id", mar.ID)
	web.PostJSON("/api/proveedores", map[string]any{"tipo_doc": "ruc", "num_doc": "20123456789", "razon_social": "Otro",
		"rubro": "otro", "activo": true, "sucursales": []int64{pollo.ID}}).AssertInvalid("num_doc")
	web.GetJSON("/api/proveedores?sucursal="+itoa(pollo.ID)).AssertOK().AssertJSONCount("data", 0)
	web.PostJSON("/api/cupones", map[string]any{"codigo": "POLLO10", "tipo": "porcentaje", "valor": "10", "activo": true}).
		AssertInvalidMessage("sucursales", "Asigna al menos una sucursal.")
	web.PostJSON("/api/cupones", map[string]any{"codigo": "POLLO10", "tipo": "porcentaje", "valor": "10", "activo": true,
		"sucursales": []int64{pollo.ID}}).AssertCreated()
	web.GetJSON("/api/cupones?sucursal="+itoa(mar.ID)).AssertOK().AssertJSONCount("data", 0)
	web.GetJSON("/api/cupones?sucursal="+itoa(pollo.ID)).AssertOK().AssertJSONPath("data.0.sucursales.0.id", pollo.ID)
	web.Get("/proveedores").AssertOK().AssertInertia("Proveedores/Index").AssertProp("sucursales.1.id", pollo.ID)
	web.Get("/cupones").AssertOK().AssertInertia("Cupones/Index").AssertProp("filtros.sucursal", 0)
}

func TestUsuarioDeUnaSucursalSoloTocaLaSuyaEnElCatalogo(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.RoleAdmin, "insumo.list", "insumo.create", "insumo.edit", "insumo.delete",
		"proveedor.list", "proveedor.edit", "cupon.list", "cupon.edit", "cupon.delete")
	mar, pollo := client.Create(factories.Sucursal), client.Create(factories.Sucursal)
	asignarSucursal(t, client, &user, mar.ID)
	ambas := crear(t, client, &models.Insumo{Nombre: "Limón", Categoria: "cocina", Unidad: "kg", Activo: true})
	asignar(t, client, catalogo.Insumos, mar.ID, ambas.ID)
	asignar(t, client, catalogo.Insumos, pollo.ID, ambas.ID)
	ajeno := crear(t, client, &models.Insumo{Nombre: "Pollo", Categoria: "cocina", Unidad: "kg", Activo: true})
	asignar(t, client, catalogo.Insumos, pollo.ID, ajeno.ID)
	api := client.ActingAs(&user)
	datos := func(nombre string, sucursales ...int64) map[string]any {
		return map[string]any{"nombre": nombre, "categoria": "cocina", "unidad": "kg", "activo": true, "sucursales": sucursales}
	}

	// Solo ve lo de su sucursal, aunque pida otra.
	api.GetJSON("/api/insumos").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.nombre", "Limón")
	api.GetJSON("/api/insumos?sucursal="+itoa(pollo.ID)).AssertOK().AssertJSONCount("data", 1)
	api.PutJSON("/api/insumos/"+itoa(ajeno.ID), datos("Pollo", mar.ID)).AssertNotFound()
	api.DeleteJSON("/api/insumos/" + itoa(ajeno.ID)).AssertNotFound()

	// Crea solo para su sucursal.
	api.PostJSON("/api/insumos", datos("Ají", pollo.ID)).AssertInvalidMessage("sucursales", "Solo puedes asignar tu sucursal.")
	api.PostJSON("/api/insumos", datos("Ají", mar.ID)).AssertCreated().AssertJSONCount("data.sucursales", 1)

	// Al editar, la pollería se conserva aunque no venga en la lista; no puede borrar lo que la pollería usa.
	api.PutJSON("/api/insumos/"+itoa(ambas.ID), datos("Limón sutil", mar.ID)).AssertOK().AssertJSONCount("data.sucursales", 2)
	api.DeleteJSON("/api/insumos/"+itoa(ambas.ID)).
		AssertInvalidMessage("insumo", "Otras sucursales lo usan: quita solo tu sucursal al editarlo.")
	// Quitarle su sucursal lo deja solo en la pollería, y deja de verlo.
	api.PutJSON("/api/insumos/"+itoa(ambas.ID), datos("Limón sutil")).AssertOK()
	client.AssertDatabaseMissing("insumo_sucursal", db.Values{"insumo_id": ambas.ID, "sucursal_id": mar.ID})
	client.AssertDatabaseHas("insumo_sucursal", db.Values{"insumo_id": ambas.ID, "sucursal_id": pollo.ID})
	api.GetJSON("/api/insumos").AssertOK().AssertJSONCount("data", 1).AssertJSONPath("data.0.nombre", "Ají")

	// Lo mismo con proveedores y cupones.
	proveedor := crear(t, client, &models.Proveedor{TipoDoc: "otro", RazonSocial: "Avícola", Rubro: "carnes", Activo: true})
	asignar(t, client, catalogo.Proveedores, pollo.ID, proveedor.ID)
	api.GetJSON("/api/proveedores").AssertOK().AssertJSONCount("data", 0)
	api.PutJSON("/api/proveedores/"+itoa(proveedor.ID), map[string]any{"tipo_doc": "otro", "razon_social": "Avícola",
		"rubro": "carnes", "activo": true, "sucursales": []int64{mar.ID}}).AssertNotFound()
	cupon := crear(t, client, &models.Cupon{Codigo: "DOS", Tipo: models.CuponMonto, Valor: numeric.FromInt(2), Activo: true})
	asignar(t, client, catalogo.Cupones, pollo.ID, cupon.ID)
	api.GetJSON("/api/cupones").AssertOK().AssertJSONCount("data", 0)
	api.DeleteJSON("/api/cupones/" + itoa(cupon.ID)).AssertNotFound()
	client.ActingAs(&user).Get("/insumos").AssertOK().AssertProp("sucursales.0.id", mar.ID).
		AssertProp("sucursal_activa", mar.ID).AssertPropMissing("sucursales.1")
}

func TestLaSucursalSoloUsaLoQueTieneAsignado(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "producto.edit", "compra.list", "compra.create", "gasto.create",
		"requerimiento.create", "stock.movimiento")
	c := nuevasCartas(t, client)
	limon := crear(t, client, &models.Insumo{Nombre: "Limón", Categoria: "cocina", Unidad: "kg", Activo: true})
	asignar(t, client, catalogo.Insumos, c.mar.ID, limon.ID)
	pollo := crear(t, client, &models.Insumo{Nombre: "Pollo", Categoria: "cocina", Unidad: "kg", Activo: true})
	asignar(t, client, catalogo.Insumos, c.pollo.ID, pollo.ID)
	avicola := crear(t, client, &models.Proveedor{TipoDoc: "otro", RazonSocial: "Avícola", Rubro: "carnes", Activo: true})
	asignar(t, client, catalogo.Proveedores, c.pollo.ID, avicola.ID)
	api := client.ActingAs(&admin)
	mar := "/api/sucursales/" + itoa(c.mar.ID)
	const insumoAjeno, proveedorAjeno = "Ese insumo no está asignado a esta sucursal.", "Ese proveedor no está asignado a esta sucursal."

	// La receta del ceviche (marisquería) no lleva el pollo de la pollería; sí el limón.
	receta := "/api/productos/" + itoa(c.ceviche.ID) + "/receta"
	api.PutJSON(receta, map[string]any{"insumos": []map[string]any{
		{"insumo_id": limon.ID, "cantidad": "0.1"}, {"insumo_id": pollo.ID, "cantidad": "0.2"},
	}}).AssertInvalidMessage("insumos.1.insumo_id", insumoAjeno).AssertValid("insumos.0.insumo_id")
	api.PutJSON(receta, map[string]any{"insumos": []map[string]any{{"insumo_id": limon.ID, "cantidad": "0.1"}}}).AssertOK()

	api.PostJSON(mar+"/compras", map[string]any{
		"proveedor_id": avicola.ID, "tipo_doc": "ninguno", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"insumo_id": pollo.ID, "cantidad": "1", "costo": "9"}},
	}).AssertInvalidMessage("proveedor_id", proveedorAjeno)
	api.PostJSON(mar+"/compras", map[string]any{
		"tipo_doc": "ninguno", "condicion": "contado", "metodo": "efectivo",
		"items": []map[string]any{{"insumo_id": pollo.ID, "cantidad": "1", "costo": "9"}},
	}).AssertInvalidMessage("items.0.insumo_id", insumoAjeno)
	api.PostJSON(mar+"/gastos", map[string]any{"categoria": "otro", "concepto": "Flete", "monto": "20", "metodo": "efectivo",
		"proveedor_id": avicola.ID}).AssertInvalidMessage("proveedor_id", proveedorAjeno)
	api.PostJSON(mar+"/requerimientos", map[string]any{"items": []map[string]any{{"insumo_id": pollo.ID, "cantidad": "2"}}}).
		AssertInvalidMessage("items.0.insumo_id", insumoAjeno)
	api.PostJSON(mar+"/inventario-movimientos", map[string]any{"insumo_id": pollo.ID, "tipo": "entrada", "cantidad": "2"}).
		AssertInvalidMessage("insumo_id", insumoAjeno)
	api.PostJSON(mar+"/inventario-movimientos", map[string]any{"insumo_id": limon.ID, "tipo": "entrada", "cantidad": "2"}).
		AssertCreated()

	// Los selectores de la compra solo ofrecen lo asignado.
	client.ActingAs(&admin).Get("/sucursales/"+itoa(c.mar.ID)+"/compras").AssertOK().
		AssertProp("insumos.0.nombre", "Limón").AssertPropMissing("insumos.1").AssertPropMissing("proveedores.0")
}

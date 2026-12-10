// Package gastos registra lo que una sucursal paga y no es mercadería: servicios, alquiler,
// sueldos, mantenimiento. Si se paga en efectivo de la caja, sale de ella.
package gastos

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type GastoForm struct {
	Categoria   string          `json:"categoria"`
	Concepto    string          `json:"concepto"`
	Monto       numeric.Decimal `json:"monto"`
	Fecha       *date.Date      `json:"fecha"`
	Metodo      string          `json:"metodo"`
	DesdeCaja   bool            `json:"desde_caja"`
	CuentaID    *int64          `json:"cuenta_id"`
	Operacion   *string         `json:"operacion"`
	ProveedorID *int64          `json:"proveedor_id"`
	TipoDoc     *string         `json:"tipo_doc"`
	Numero      *string         `json:"numero"`
	// Para pagarlo en partes (efectivo y transferencia); sin pagos, va todo con metodo.
	Pagos []bancos.Parte `json:"pagos"`
}

func (f *GastoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Categoria, reglas.Requerido, reglas.Opcion(models.CategoriasGasto...)).Label("categoría"),
		rule.Field(&f.Concepto, reglas.Requerido, reglas.MaxTexto(150)).Label("concepto"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Metodo, rule.When(len(f.Pagos) == 0, reglas.Requerido), reglas.Opcion(models.MetodosPago...)).
			Label("método de pago"),
		rule.Field(&f.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.ProveedorID, model.Exists[models.Proveedor]().Message("Ese proveedor no existe.")).
			Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TipoDoc, reglas.Opcion(models.DocsCompra...)).Label("comprobante"),
		rule.Field(&f.Numero, reglas.MaxTexto(30)).Label("número"),
	)
}

// DelUsuario trae el gasto de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Gasto, *web.Response) {
	gasto, err := model.FromRoute[models.Gasto](r, "gasto")
	if err != nil {
		return gasto, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(gasto.SucursalID) {
		return gasto, web.Abort(http.StatusNotFound)
	}

	return gasto, nil
}

// Crear lo comparten la web y la API.
func Crear(r *web.Request) (models.Gasto, *web.Response) {
	var gasto models.Gasto
	if err := auth.Authorize(r, models.Can("gasto.create")); err != nil {
		return gasto, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return gasto, fail
	}

	form, err := r.Validate[GastoForm]()
	if err != nil {
		return gasto, web.Fail(err)
	}
	if form.Monto.Sign() <= 0 {
		return gasto, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return gasto, web.Invalid("fecha", "La fecha no puede ser futura.")
	}
	if fail := catalogo.Proveedores.Revisar(r, sucursal.ID, form.ProveedorID, "proveedor_id"); fail != nil {
		return gasto, fail
	}
	partes, fail := bancos.Partes(r, form.Pagos, bancos.Parte{
		Metodo: form.Metodo, DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: form.Operacion,
	})
	if fail != nil {
		return gasto, fail
	}

	userID := models.CurrentUser(r).ID
	gasto = models.Gasto{
		SucursalID:  sucursal.ID,
		UserID:      &userID,
		ProveedorID: form.ProveedorID,
		Categoria:   form.Categoria,
		Concepto:    strings.TrimSpace(form.Concepto),
		Monto:       form.Monto.Round(2),
		Fecha:       fecha,
		TipoDoc:     "ninguno",
		Numero:      activos.Limpio(form.Numero),
		Estado:      models.GastoRegistrado,
	}
	if form.TipoDoc != nil {
		gasto.TipoDoc = *form.TipoDoc
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return Registrar(ctx, &gasto, partes, userID)
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return gasto, fail
	}
	if err != nil {
		return gasto, web.Fail(err)
	}

	return gasto, nil
}

// Registrar guarda el gasto con sus partes, cada una sacada de la caja abierta (o
// cajas.ErrSinCaja), de una cuenta (o bancos.ErrInactiva) o solo anotada. Las partes deben sumar
// el gasto (o bancos.NoCuadran). Debe correr en una transacción.
func Registrar(ctx context.Context, gasto *models.Gasto, partes []bancos.Parte, userID int64) error {
	partes, err := bancos.Completar(partes, gasto.Monto)
	if err != nil {
		return err
	}
	gasto.Metodo = bancos.MetodoDe(partes)
	if err := model.Create(ctx, gasto); err != nil {
		return err
	}

	concepto := "Gasto: " + gasto.Concepto
	gasto.Pagos = make([]models.GastoPago, len(partes))
	for i, p := range partes {
		pago := models.GastoPago{GastoID: gasto.ID, Metodo: p.Metodo, Monto: p.Monto}
		if p.CuentaID != nil {
			mov, err := bancos.Salida(ctx, *p.CuentaID, models.OrigenGasto, p.Monto, concepto, p.Operacion, userID)
			if err != nil {
				return err
			}
			pago.CuentaMovimientoID = &mov
		}
		if p.DesdeCaja {
			egreso, err := cajas.Egreso(ctx, gasto.SucursalID, userID, p.Monto, concepto)
			if err != nil {
				return err
			}
			pago.CajaMovimientoID = &egreso
		}
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}
		gasto.Pagos[i] = pago
	}

	return nil
}

// Anular marca el gasto como anulado; si salió de una caja que sigue abierta, el efectivo vuelve, y
// si salió de una cuenta, su salida se anula.
func Anular(ctx context.Context, gasto *models.Gasto, userID int64, motivo string) error {
	pagos, err := model.Query[models.GastoPago]().WhereEq("gasto_id", gasto.ID).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range pagos {
		if p.CuentaMovimientoID != nil {
			if err := bancos.Anular(ctx, *p.CuentaMovimientoID, userID); err != nil {
				return err
			}
		}
		if p.CajaMovimientoID != nil {
			concepto := fmt.Sprintf("Gasto #%d anulado", gasto.ID)
			if err := cajas.Devolver(ctx, *p.CajaMovimientoID, userID, concepto); err != nil {
				return err
			}
		}
	}

	return model.Update(ctx, gasto, db.Values{
		"estado":           models.GastoAnulado,
		"anulado_en":       time.Now(),
		"motivo_anulacion": strings.TrimSpace(motivo),
	})
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Gasto, error) {
	return model.Query[models.Gasto]().
		WhereEq("sucursal_id", sucursalID).
		With("proveedor", "user", "pagos").
		OrderByDesc("fecha").OrderByDesc("id").
		Limit(1000).
		Get(ctx)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("gasto.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "gastos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("gasto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		gastos      []models.Gasto
		sucursales  []models.Sucursal
		proveedores []models.Proveedor
		caja        *models.Caja
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			gastos, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereIn("id", catalogo.Proveedores.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			caja, err = cajas.Abierta(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	cuentas, err := bancos.Activas(r)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Gastos/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"gastos":       gastos,
		"proveedores":  proveedores,
		"caja_abierta": caja != nil,
		"cuentas":      cuentas,
		"categorias":   models.CategoriasGasto,
		"metodos":      models.MetodosPago,
		"hoy":          date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	gasto, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Gasto de S/ %s registrado", gasto.Monto.Round(2)))

	return web.Back()
}

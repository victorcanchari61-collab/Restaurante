// Package planilla paga al personal: adelantos a cuenta y sueldos de un periodo. El sueldo
// descuenta los adelantos pendientes. Cada pago sale como gasto de sueldos (y, en efectivo, puede
// salir de la caja).
package planilla

import (
	"context"
	"fmt"
	"net/http"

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

	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/empleados"
	"app/handlers/gastos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type PagoForm struct {
	EmpleadoID int64           `json:"empleado_id"`
	Tipo       string          `json:"tipo"`
	Monto      numeric.Decimal `json:"monto"`
	Bonos      numeric.Decimal `json:"bonos"`
	Descuentos numeric.Decimal `json:"descuentos"`
	Desde      *date.Date      `json:"desde"`
	Hasta      *date.Date      `json:"hasta"`
	Metodo     string          `json:"metodo"`
	DesdeCaja  bool            `json:"desde_caja"`
	CuentaID   *int64          `json:"cuenta_id"`
	Operacion  *string         `json:"operacion"`
	Nota       *string         `json:"nota"`
	// Para pagarlo en partes (efectivo y transferencia); deben sumar lo que se paga.
	Pagos []bancos.Parte `json:"pagos"`
}

func (f *PagoForm) Rules() validation.Rules {
	sueldo := f.Tipo == models.PagoSueldo
	return validation.For(f,
		rule.Field(&f.EmpleadoID, reglas.Requerido).Label("empleado").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.PagoAdelanto, models.PagoSueldo)).Label("tipo"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Bonos, reglas.MinNumero(0), reglas.MaxNumero(999999)).Label("bonos").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Descuentos, reglas.MinNumero(0), reglas.MaxNumero(999999)).
			Label("descuentos").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Desde, rule.When(sueldo, reglas.Requerido)).Label("desde").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Hasta, rule.When(sueldo, reglas.Requerido)).Label("hasta").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Metodo, rule.When(len(f.Pagos) == 0, reglas.Requerido), reglas.Opcion(models.MetodosPago...)).
			Label("método de pago"),
		rule.Field(&f.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

// Pendientes son los adelantos del empleado que ningún sueldo descontó todavía.
func Pendientes(ctx context.Context, empleadoID int64) ([]models.EmpleadoPago, error) {
	return model.Query[models.EmpleadoPago]().
		WhereEq("empleado_id", empleadoID).WhereEq("tipo", models.PagoAdelanto).
		WhereEq("estado", models.PagoRegistrado).WhereNull("descontado_en").Get(ctx)
}

func corta(d date.Date) string {
	s := d.String()
	return s[8:10] + "/" + s[5:7]
}

// Pagar lo comparten la web y la API.
func Pagar(r *web.Request) (models.EmpleadoPago, *web.Response) {
	var pago models.EmpleadoPago
	if err := auth.Authorize(r, models.Can("planilla.pagar")); err != nil {
		return pago, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return pago, fail
	}

	form, err := r.Validate[PagoForm]()
	if err != nil {
		return pago, web.Fail(err)
	}
	if form.Tipo == models.PagoAdelanto && form.Monto.Sign() <= 0 {
		return pago, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	if form.Tipo == models.PagoSueldo && form.Hasta.Before(*form.Desde) {
		return pago, web.Invalid("hasta", "El fin del periodo no puede ser antes del inicio.")
	}
	partes, fail := bancos.Partes(r, form.Pagos, bancos.Parte{
		Metodo: form.Metodo, DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: form.Operacion,
	})
	if fail != nil {
		return pago, fail
	}

	empleado, fail, err := empleados.DeLaSucursal(r, form.EmpleadoID, sucursal.ID)
	if err != nil {
		return pago, web.Fail(err)
	}
	if fail != nil {
		return pago, fail
	}

	userID := models.CurrentUser(r).ID
	pago = models.EmpleadoPago{
		EmpleadoID: empleado.ID,
		SucursalID: sucursal.ID,
		UserID:     &userID,
		Tipo:       form.Tipo,
		Fecha:      date.Of(models.Ahora()),
		Monto:      form.Monto.Round(2),
		Metodo:     bancos.MetodoDe(partes),
		Estado:     models.PagoRegistrado,
		Nota:       activos.Limpio(form.Nota),
	}
	concepto := "Adelanto · " + empleado.Nombre
	if form.Tipo == models.PagoSueldo {
		pago.Desde, pago.Hasta = form.Desde, form.Hasta
		pago.Bonos, pago.Descuentos = form.Bonos.Round(2), form.Descuentos.Round(2)
		concepto = fmt.Sprintf("Sueldo %s–%s · %s", corta(*form.Desde), corta(*form.Hasta), empleado.Nombre)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		var adelantos []models.EmpleadoPago
		if form.Tipo == models.PagoSueldo {
			var err error
			if adelantos, err = Pendientes(ctx, empleado.ID); err != nil {
				return err
			}
			for _, a := range adelantos {
				pago.Adelantos = pago.Adelantos.Add(a.Total)
			}
		}
		pago.Total = pago.Monto.Add(pago.Bonos).Sub(pago.Descuentos).Sub(pago.Adelantos).Round(2)
		if pago.Total.Sign() < 0 {
			return errExcede
		}

		if pago.Total.Sign() > 0 {
			gasto := models.Gasto{
				SucursalID: sucursal.ID, UserID: &userID, Categoria: "sueldos", Concepto: concepto,
				Monto: pago.Total, Fecha: pago.Fecha, Metodo: pago.Metodo, TipoDoc: "ninguno", Estado: models.GastoRegistrado,
			}
			if err := gastos.Registrar(ctx, &gasto, partes, userID); err != nil {
				return err
			}
			pago.GastoID = &gasto.ID
		}
		if err := model.Create(ctx, &pago); err != nil {
			return err
		}

		ids := make([]int64, 0, len(adelantos))
		for _, a := range adelantos {
			ids = append(ids, a.ID)
		}
		if len(ids) == 0 {
			return nil
		}
		_, err := model.Query[models.EmpleadoPago]().WhereIn("id", ids).Update(ctx, db.Values{"descontado_en": pago.ID})

		return err
	})
	switch {
	case err == errExcede:
		return pago, web.Invalid("monto", fmt.Sprintf("Los adelantos pendientes (S/ %s) superan lo que se paga.", pago.Adelantos.Round(2)))
	case bancos.ErrorDeFuente(err) != nil:
		return pago, bancos.ErrorDeFuente(err)
	case err != nil:
		return pago, web.Fail(err)
	}

	return pago, nil
}

var errExcede = fmt.Errorf("los adelantos superan el pago")

// DelUsuario trae el pago de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.EmpleadoPago, *web.Response) {
	pago, err := model.FromRoute[models.EmpleadoPago](r, "pago")
	if err != nil {
		return pago, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(pago.SucursalID) {
		return pago, web.Abort(http.StatusNotFound)
	}

	return pago, nil
}

func Listado(ctx context.Context, sucursalID int64) ([]models.EmpleadoPago, error) {
	return model.Query[models.EmpleadoPago]().
		WhereEq("sucursal_id", sucursalID).With("empleado").
		OrderByDesc("fecha").OrderByDesc("id").Limit(1000).Get(ctx)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("planilla.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "planilla.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("planilla.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		pagos      []models.EmpleadoPago
		personal   []models.Empleado
		sucursales []models.Sucursal
		caja       *models.Caja
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			pagos, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			personal, err = model.Query[models.Empleado]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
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

	return inertia.Render("Planilla/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"pagos":        pagos,
		"empleados":    personal,
		"caja_abierta": caja != nil,
		"cuentas":      cuentas,
		"metodos":      models.MetodosPago,
		"hoy":          date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	pago, fail := Pagar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Pago de S/ %s registrado", pago.Total.Round(2)))

	return web.Back()
}

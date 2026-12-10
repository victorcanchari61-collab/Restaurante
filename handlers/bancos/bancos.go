// Package bancos lleva las cuentas donde está la plata fuera de la caja (bancos, Yape, Plin) con
// sus movimientos y saldo.
package bancos

import (
	"context"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type CuentaForm struct {
	Nombre       string          `json:"nombre"`
	Tipo         string          `json:"tipo"`
	Banco        *string         `json:"banco"`
	Numero       *string         `json:"numero"`
	CCI          *string         `json:"cci"`
	Titular      *string         `json:"titular"`
	SaldoInicial numeric.Decimal `json:"saldo_inicial"`
	Activo       bool            `json:"activo"`
}

func (f *CuentaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100)).Label("nombre"),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.TiposCuenta...)).Label("tipo"),
		rule.Field(&f.Banco, reglas.MaxTexto(60)).Label("banco"),
		rule.Field(&f.Numero, reglas.MaxTexto(30)).Label("número"),
		rule.Field(&f.CCI, reglas.Formato(`^\d{20}$`, "El CCI tiene 20 dígitos.")).Label("CCI"),
		rule.Field(&f.Titular, reglas.MaxTexto(150)).Label("titular"),
		rule.Field(&f.SaldoInicial, reglas.MaxNumero(999999999)).Label("saldo inicial").Invalid(reglas.NoEsNumero),
	)
}

func (f *CuentaForm) Fill(c *models.Cuenta) {
	c.Nombre = strings.TrimSpace(f.Nombre)
	c.Tipo = f.Tipo
	c.Banco = activos.Limpio(f.Banco)
	c.Numero = activos.Limpio(f.Numero)
	c.CCI = activos.Limpio(f.CCI)
	c.Titular = activos.Limpio(f.Titular)
	c.SaldoInicial = f.SaldoInicial.Round(2)
	c.Activo = f.Activo
}

// ConSaldo es la cuenta con lo que tiene hoy.
type ConSaldo struct {
	models.Cuenta
	Saldo numeric.Decimal `json:"saldo"`
}

// Listado son las cuentas que ve el usuario, con su saldo: quien tiene sucursal fija no ve las
// bóvedas de las otras. Sin usuario, todas.
func Listado(ctx context.Context, user *models.User) ([]ConSaldo, error) {
	query := model.Query[models.Cuenta]().OrderByDesc("activo").OrderBy("nombre")
	if user != nil && user.SucursalID != nil {
		query = query.WhereRaw("(sucursal_id is null or sucursal_id = ?)", *user.SucursalID)
	}
	cuentas, err := query.Get(ctx)
	if err != nil {
		return nil, err
	}

	lista := make([]ConSaldo, len(cuentas))
	for i, c := range cuentas {
		saldo, err := c.Saldo(ctx)
		if err != nil {
			return nil, err
		}
		lista[i] = ConSaldo{Cuenta: c, Saldo: saldo}
	}

	return lista, nil
}

// Movimientos trae los últimos movimientos, de una cuenta o de todas las que ve el usuario (cuentaID 0).
func Movimientos(ctx context.Context, user *models.User, cuentaID int64) ([]models.CuentaMovimiento, error) {
	query := model.Query[models.CuentaMovimiento]().With("user").OrderByDesc("fecha").OrderByDesc("id").Limit(1000)
	if cuentaID > 0 {
		query = query.WhereEq("cuenta_id", cuentaID)
	} else if user.SucursalID != nil {
		query = query.WhereRaw("cuenta_id not in (select id from cuentas where sucursal_id is not null and sucursal_id <> ?)",
			*user.SucursalID)
	}

	return query.Get(ctx)
}

// Visible dice si el usuario ve la cuenta: las bóvedas solo quien trabaja en su sucursal.
func Visible(r *web.Request, cuenta models.Cuenta) bool {
	return cuenta.SucursalID == nil || models.CurrentUser(r).EnSucursal(*cuenta.SucursalID)
}

// DeRuta carga la cuenta de la ruta; la bóveda de otra sucursal responde 404.
func DeRuta(r *web.Request) (models.Cuenta, *web.Response) {
	cuenta, err := model.FromRoute[models.Cuenta](r, "cuenta")
	if err != nil {
		return cuenta, web.Fail(err)
	}
	if !Visible(r, cuenta) {
		return cuenta, web.Abort(http.StatusNotFound)
	}

	return cuenta, nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Cuenta, *web.Response) {
	var cuenta models.Cuenta
	if err := auth.Authorize(r, models.Can("cuenta.create")); err != nil {
		return cuenta, web.Fail(err)
	}

	form, err := r.Validate[CuentaForm]()
	if err != nil {
		return cuenta, web.Fail(err)
	}

	form.Fill(&cuenta)
	if err := model.Create(r, &cuenta); err != nil {
		return cuenta, web.Fail(err)
	}

	return cuenta, nil
}

func Actualizar(r *web.Request) (models.Cuenta, *web.Response) {
	if err := auth.Authorize(r, models.Can("cuenta.edit")); err != nil {
		return models.Cuenta{}, web.Fail(err)
	}

	cuenta, fail := DeRuta(r)
	if fail != nil {
		return cuenta, fail
	}
	if cuenta.EsBoveda() {
		return cuenta, web.Invalid("nombre", "La bóveda de la sucursal no se edita.")
	}

	form, err := r.Validate[CuentaForm]()
	if err != nil {
		return cuenta, web.Fail(err)
	}

	form.Fill(&cuenta)
	if err := model.Save(r, &cuenta); err != nil {
		return cuenta, web.Fail(err)
	}

	return cuenta, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.delete")); err != nil {
		return web.Fail(err)
	}

	cuenta, fail := DeRuta(r)
	if fail != nil {
		return fail
	}
	if cuenta.EsBoveda() {
		return web.Invalid("cuenta", "La bóveda de la sucursal no se elimina.")
	}

	usada, err := model.Query[models.CuentaMovimiento]().WhereEq("cuenta_id", cuenta.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usada {
		return web.Invalid("cuenta", "Esta cuenta tiene movimientos; desactívala en vez de eliminarla.")
	}

	if err := model.Delete(r, &cuenta); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.list")); err != nil {
		return web.Fail(err)
	}

	var (
		cuentas     []ConSaldo
		movimientos []models.CuentaMovimiento
		sucursales  []models.Sucursal
		medios      []models.MedioCobro
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			cuentas, err = Listado(ctx, models.CurrentUser(r))
			return err
		},
		func(ctx context.Context) (err error) {
			movimientos, err = Movimientos(ctx, models.CurrentUser(r), 0)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	if medios, err = model.Query[models.MedioCobro]().With("cuenta").WhereIn("sucursal_id", idsDe(sucursales)).
		OrderBy("sucursal_id").OrderBy("metodo").OrderBy("nombre").Get(r); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bancos/Index", inertia.Props{
		"medios":      medios,
		"metodos":     models.MetodosDigitales,
		"cuentas":     cuentas,
		"movimientos": movimientos,
		"sucursales":  sucursales,
		"tipos":       models.TiposCuenta,
		"hoy":         date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cuenta registrada")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cuenta actualizada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cuenta eliminada")

	return web.Back()
}

func idsDe(sucursales []models.Sucursal) []any {
	ids := []any{0}
	for _, s := range sucursales {
		ids = append(ids, s.ID)
	}

	return ids
}

// Activas son las cuentas de las que se puede pagar, para elegir en los formularios. Las bóvedas no:
// el efectivo se paga desde la caja.
func Activas(ctx context.Context) ([]models.Cuenta, error) {
	return model.Query[models.Cuenta]().WhereEq("activo", true).WhereNe("tipo", models.CuentaBoveda).
		OrderBy("nombre").Get(ctx)
}

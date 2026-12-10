// Package cajas abre la caja de una sucursal y muestra su turno: lo cobrado, los movimientos y lo que falta cobrar.
package cajas

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/clientes"
	"app/handlers/comprobantes"
	"app/handlers/pedidos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

// AbrirForm: el monto inicial es lo que hay en el cajón (debería ser el fondo que dejó el cierre
// anterior) y desde_boveda lo que se trae de la bóveda; la caja empieza con la suma.
type AbrirForm struct {
	MontoInicial numeric.Decimal `json:"monto_inicial"`
	DesdeBoveda  numeric.Decimal `json:"desde_boveda"`
	Nota         *string         `json:"nota"`
}

func (f *AbrirForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MontoInicial, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto inicial").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DesdeBoveda, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("traer de bóveda").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

// Apertura es lo que se sabe antes de abrir la caja: el fondo que dejó el último cierre (nil si no
// lo dejó) y cuánto hay en la bóveda de la sucursal.
type Apertura struct {
	FondoAnterior *numeric.Decimal `json:"fondo_anterior"`
	Boveda        numeric.Decimal  `json:"boveda"`
}

// Resumen son las cifras del turno. El efectivo esperado es lo que debería haber en el cajón al cerrar.
type Resumen struct {
	Inicial          numeric.Decimal            `json:"inicial"`
	PorMetodo        map[string]numeric.Decimal `json:"por_metodo"`
	Ventas           numeric.Decimal            `json:"ventas"`
	Cuentas          int                        `json:"cuentas"`
	Descuentos       numeric.Decimal            `json:"descuentos"`
	Propinas         numeric.Decimal            `json:"propinas"`
	Ingresos         numeric.Decimal            `json:"ingresos"`
	Egresos          numeric.Decimal            `json:"egresos"`
	EfectivoEsperado numeric.Decimal            `json:"efectivo_esperado"`
}

// Turno es una caja con todo lo que pasó en ella.
type Turno struct {
	Caja        models.Caja             `json:"caja"`
	Resumen     Resumen                 `json:"resumen"`
	Movimientos []models.CajaMovimiento `json:"movimientos"`
	Cobrados    []models.Pedido         `json:"cobrados"`
}

// Abierta devuelve la caja abierta de la sucursal; nil si no hay.
func Abierta(ctx context.Context, sucursalID int64) (*models.Caja, error) {
	cajas, err := model.Query[models.Caja]().
		WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.CajaAbierta).With("user").Get(ctx)
	if err != nil || len(cajas) == 0 {
		return nil, err
	}

	return &cajas[0], nil
}

// CajaDelUsuario carga la caja de la ruta; para un usuario de otra sucursal responde 404.
func CajaDelUsuario(r *web.Request) (models.Caja, *web.Response) {
	caja, err := model.FromRoute[models.Caja](r, "caja")
	if err != nil {
		return caja, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(caja.SucursalID) {
		return caja, web.Abort(http.StatusNotFound)
	}

	return caja, nil
}

// CargarTurno junta las cuentas cobradas y los movimientos de la caja, y saca sus cifras.
func CargarTurno(ctx context.Context, caja models.Caja) (Turno, error) {
	turno := Turno{Caja: caja}
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			turno.Movimientos, err = model.Query[models.CajaMovimiento]().
				WhereEq("caja_id", caja.ID).With("user").OrderByDesc("id").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			turno.Cobrados, err = model.Query[models.Pedido]().
				WhereEq("caja_id", caja.ID).With("mesa", "pagos", "comprobantes").OrderByDesc("cobrado_en").Get(ctx)
			return err
		},
	)
	if err != nil {
		return turno, err
	}

	r := Resumen{Inicial: caja.MontoInicial, PorMetodo: map[string]numeric.Decimal{}, Cuentas: len(turno.Cobrados)}
	for _, p := range turno.Cobrados {
		r.Descuentos = r.Descuentos.Add(p.Descuento)
		r.Propinas = r.Propinas.Add(p.Propina)
		for _, pago := range p.Pagos {
			r.PorMetodo[pago.Metodo] = r.PorMetodo[pago.Metodo].Add(pago.Monto)
			r.Ventas = r.Ventas.Add(pago.Monto)
		}
	}
	for _, m := range turno.Movimientos {
		if m.Tipo == models.MovimientoIngreso {
			r.Ingresos = r.Ingresos.Add(m.Monto)
		} else {
			r.Egresos = r.Egresos.Add(m.Monto)
		}
	}
	r.EfectivoEsperado = r.Inicial.Add(r.PorMetodo[models.PagoEfectivo]).Add(r.Ingresos).Sub(r.Egresos)
	turno.Resumen = r

	return turno, nil
}

// TurnoActual es el turno de la caja abierta de la sucursal; nil si no hay caja abierta.
func TurnoActual(ctx context.Context, sucursalID int64) (*Turno, error) {
	caja, err := Abierta(ctx, sucursalID)
	if err != nil || caja == nil {
		return nil, err
	}

	turno, err := CargarTurno(ctx, *caja)

	return &turno, err
}

// UltimaCerrada es la última caja cerrada de la sucursal; nil si nunca cerró una.
func UltimaCerrada(ctx context.Context, sucursalID int64) (*models.Caja, error) {
	cajas, err := model.Query[models.Caja]().
		WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.CajaCerrada).
		OrderByDesc("id").Limit(1).Get(ctx)
	if err != nil || len(cajas) == 0 {
		return nil, err
	}

	return &cajas[0], nil
}

func AperturaDe(ctx context.Context, sucursalID int64) (Apertura, error) {
	var a Apertura
	ultima, err := UltimaCerrada(ctx, sucursalID)
	if err != nil {
		return a, err
	}
	if ultima != nil {
		a.FondoAnterior = ultima.FondoSiguiente
	}
	boveda, err := BovedaDe(ctx, sucursalID)
	if err != nil || boveda == nil {
		return a, err
	}
	a.Boveda, err = boveda.Saldo(ctx)

	return a, err
}

// Abrir empieza el turno de caja de la sucursal con el fondo que dejó el cierre anterior; si se abre
// con otro monto hay que explicar por qué. Lo que se trae de la bóveda sale de ella y se suma al fondo.
func Abrir(r *web.Request) (models.Caja, *web.Response) {
	if err := auth.Authorize(r, models.Can("caja.abrir")); err != nil {
		return models.Caja{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return models.Caja{}, fail
	}

	form, err := r.Validate[AbrirForm]()
	if err != nil {
		return models.Caja{}, web.Fail(err)
	}

	var caja models.Caja
	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea la sucursal: dos cajeros a la vez no abren dos cajas.
		if _, err := model.Query[models.Sucursal]().WhereEq("id", sucursal.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		abierta, err := Abierta(ctx, sucursal.ID)
		if err != nil {
			return err
		}
		if abierta != nil {
			fail = web.Invalid("monto_inicial", "Esta sucursal ya tiene una caja abierta.")
			return nil
		}

		ultima, err := UltimaCerrada(ctx, sucursal.ID)
		if err != nil {
			return err
		}
		nota := limpia(form.Nota)
		if ultima != nil && ultima.FondoSiguiente != nil && form.MontoInicial.Cmp(*ultima.FondoSiguiente) != 0 && nota == nil {
			fail = web.Invalid("nota", "En el cierre anterior quedaron S/ "+ultima.FondoSiguiente.Round(2).String()+
				" de fondo: explica la diferencia.")
			return nil
		}

		var boveda models.Cuenta
		desdeBoveda := form.DesdeBoveda.Round(2)
		if desdeBoveda.Sign() > 0 {
			existente, err := BovedaDe(ctx, sucursal.ID)
			if err != nil {
				return err
			}
			if existente == nil {
				fail = web.Invalid("desde_boveda", "La bóveda no tiene ese efectivo.")
				return nil
			}
			boveda = *existente
			if err := Alcanza(ctx, boveda.ID, desdeBoveda); err == ErrBovedaSinSaldo {
				fail = web.Invalid("desde_boveda", "La bóveda no tiene ese efectivo.")
				return nil
			} else if err != nil {
				return err
			}
		}

		user := models.CurrentUser(r)
		caja = models.Caja{
			SucursalID:   sucursal.ID,
			UserID:       user.ID,
			Estado:       models.CajaAbierta,
			MontoInicial: form.MontoInicial.Round(2).Add(desdeBoveda),
			DesdeBoveda:  desdeBoveda,
			NotaApertura: nota,
		}
		if err := model.Create(ctx, &caja); err != nil {
			return err
		}
		if desdeBoveda.Sign() == 0 {
			return nil
		}

		return MoverBoveda(ctx, boveda, caja, models.CuentaEgreso, models.OrigenApertura, desdeBoveda,
			fmt.Sprintf("Apertura de caja #%d", caja.ID), user.ID)
	})
	if err != nil {
		return caja, web.Fail(err)
	}

	return caja, fail
}

// Index lleva a la caja de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "cajas.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		turno       *Turno
		ultima      *models.Caja
		apertura    Apertura
		pendientes  []models.Pedido
		sucursales  []models.Sucursal
		facturacion comprobantes.Facturacion
		conDoc      []models.Cliente
		medios      []models.MedioCobro
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			turno, err = TurnoActual(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			ultima, err = UltimaCerrada(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			apertura, err = AperturaDe(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			pendientes, err = pedidos.Abiertos(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			facturacion, err = comprobantes.FacturacionDe(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			conDoc, err = clientes.Frecuentes(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			// Para elegir a cuál Yape (o Plin, POS…) entró un pago cuando hay más de uno.
			medios, err = model.Query[models.MedioCobro]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Caja/Index", inertia.Props{
		"sucursal":       sucursal,
		"sucursales":     sucursales,
		"turno":          turno,
		"ultima":         ultima,
		"apertura":       apertura,
		"denominaciones": models.Denominaciones,
		"pendientes":     pendientes,
		"metodos":        models.MetodosCobro,
		"facturacion":    facturacion,
		"clientes":       conDoc,
		"medios":         medios,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Abrir(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Caja abierta")

	return web.Back()
}

// limpia deja la nota sin espacios de más; nil si viene vacía.
func limpia(nota *string) *string {
	if nota == nil || strings.TrimSpace(*nota) == "" {
		return nil
	}
	n := strings.TrimSpace(*nota)

	return &n
}

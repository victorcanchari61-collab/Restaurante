// Package cajacierres cierra el turno de caja: se cuenta el efectivo (a mano o por billetes y
// monedas), queda la diferencia con lo esperado y lo contado se reparte entre el fondo para el
// siguiente turno y la bóveda de la sucursal.
package cajacierres

import (
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/models"
	"app/reglas"
)

// CierreForm: con arqueo, lo contado debe ser su total. Sin fondo, queda en caja lo mismo con que
// se abrió (o todo lo contado, si es menos).
type CierreForm struct {
	MontoContado numeric.Decimal  `json:"monto_contado"`
	Arqueo       []Conteo         `json:"arqueo"`
	Fondo        *numeric.Decimal `json:"fondo"`
	Nota         *string          `json:"nota"`
}

func (f *CierreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MontoContado, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("efectivo contado").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Arqueo, rule.Max(len(models.Denominaciones)).Message("Cuenta cada denominación una sola vez.")).
			Label("arqueo"),
		rule.Field(&f.Fondo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("fondo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

type Conteo models.Conteo

func (c *Conteo) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Denominacion, reglas.Requerido).Label("denominación").Invalid(reglas.NoEsNumero),
		rule.Field(&c.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(100000)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// arqueo revisa el conteo y lo deja en el orden de las denominaciones, sin las que no se contaron,
// con su total.
func arqueo(conteos []Conteo) ([]models.Conteo, numeric.Decimal, *web.Response) {
	var total numeric.Decimal
	cantidades := make([]int, len(models.Denominaciones))
	for i, c := range conteos {
		d := slices.IndexFunc(models.Denominaciones, func(den string) bool {
			return numeric.MustParse(den).Cmp(c.Denominacion) == 0
		})
		switch {
		case d < 0:
			return nil, total, web.Invalid(fmt.Sprintf("arqueo.%d.denominacion", i), "No hay billete ni moneda de S/ "+
				c.Denominacion.String()+".")
		case cantidades[d] > 0:
			return nil, total, web.Invalid(fmt.Sprintf("arqueo.%d.denominacion", i), "Cuenta cada denominación una sola vez.")
		}
		cantidades[d] = c.Cantidad
	}

	var lista []models.Conteo
	for d, cantidad := range cantidades {
		if cantidad == 0 {
			continue
		}
		den := numeric.MustParse(models.Denominaciones[d])
		lista = append(lista, models.Conteo{Denominacion: den, Cantidad: cantidad})
		total = total.Add(den.Mul(numeric.FromInt(int64(cantidad))))
	}

	return lista, total.Round(2), nil
}

func Cerrar(r *web.Request) (models.Caja, *web.Response) {
	if err := auth.Authorize(r, models.Can("caja.cerrar")); err != nil {
		return models.Caja{}, web.Fail(err)
	}

	caja, fail := cajas.CajaDelUsuario(r)
	if fail != nil {
		return caja, fail
	}

	form, err := r.Validate[CierreForm]()
	if err != nil {
		return caja, web.Fail(err)
	}
	contado := form.MontoContado.Round(2)
	conteo, total, fail := arqueo(form.Arqueo)
	if fail != nil {
		return caja, fail
	}
	if len(form.Arqueo) > 0 && total.Cmp(contado) != 0 {
		return caja, web.Invalid("monto_contado", "El conteo por billetes y monedas suma S/ "+total.String()+".")
	}
	fondo := caja.MontoInicial
	if form.Fondo != nil {
		fondo = form.Fondo.Round(2)
	} else if fondo.Cmp(contado) > 0 {
		fondo = contado
	}
	if fondo.Cmp(contado) > 0 {
		return caja, web.Invalid("fondo", "No puede quedar en caja más de lo contado (S/ "+contado.String()+").")
	}
	userID := models.CurrentUser(r).ID

	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea la caja: no se cobra en ella mientras se cierra.
		caja, err = model.Query[models.Caja]().WhereEq("id", caja.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if caja.Estado != models.CajaAbierta {
			fail = web.Invalid("monto_contado", "Esta caja ya está cerrada.")
			return nil
		}

		turno, err := cajas.CargarTurno(ctx, caja)
		if err != nil {
			return err
		}

		cierre := db.Values{
			"estado":          models.CajaCerrada,
			"monto_esperado":  turno.Resumen.EfectivoEsperado,
			"monto_contado":   contado,
			"fondo_siguiente": fondo,
			"nota":            form.Nota,
			"cerrada_en":      time.Now(),
			"cerrada_por":     userID,
		}
		if len(conteo) > 0 {
			cierre["arqueo"] = db.NewJSON(conteo)
		}
		if err := model.Update(ctx, &caja, cierre); err != nil {
			return err
		}

		aBoveda := contado.Sub(fondo)
		if aBoveda.Sign() == 0 {
			return nil
		}
		boveda, err := cajas.Boveda(ctx, caja.SucursalID)
		if err != nil {
			return err
		}

		return cajas.MoverBoveda(ctx, boveda, caja, models.CuentaIngreso, models.OrigenCierre, aBoveda,
			fmt.Sprintf("Cierre de caja #%d", caja.ID), userID)
	})
	if err != nil {
		return caja, web.Fail(err)
	}

	return caja, fail
}

func Store(r *web.Request) *web.Response {
	caja, fail := Cerrar(r)
	if fail != nil {
		return fail
	}

	diferencia := caja.MontoContado.Sub(*caja.MontoEsperado)
	toast := "Caja cerrada: cuadra exacto"
	switch diferencia.Sign() {
	case 1:
		toast = "Caja cerrada: sobran S/ " + diferencia.Round(2).String()
	case -1:
		toast = "Caja cerrada: faltan S/ " + diferencia.Abs().Round(2).String()
	}
	if aBoveda := caja.MontoContado.Sub(*caja.FondoSiguiente); aBoveda.Sign() > 0 {
		toast += " · S/ " + aBoveda.Round(2).String() + " a la bóveda"
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}

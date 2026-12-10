package cajacierres

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/models"
)

// Detalle es lo que se ve e imprime de un cierre: el turno con sus cifras, sus ingresos y egresos de
// efectivo y lo que entró o salió de la bóveda (al abrir y al cerrar).
type Detalle struct {
	Caja        models.Caja               `json:"caja"`
	Resumen     cajas.Resumen             `json:"resumen"`
	Movimientos []models.CajaMovimiento   `json:"movimientos"`
	Boveda      []models.CuentaMovimiento `json:"boveda"`
}

// Cerrada carga la caja de la ruta ya cerrada; abierta (aún no tiene cierre) o de otra sucursal, 404.
func Cerrada(r *web.Request) (models.Caja, *web.Response) {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return models.Caja{}, web.Fail(err)
	}
	caja, fail := cajas.CajaDelUsuario(r)
	if fail != nil {
		return caja, fail
	}
	if caja.Estado != models.CajaCerrada {
		return caja, web.Abort(http.StatusNotFound)
	}

	return caja, nil
}

func DetalleDe(ctx context.Context, caja models.Caja) (Detalle, error) {
	var (
		d     Detalle
		turno cajas.Turno
	)
	d.Caja = caja
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			turno, err = cajas.CargarTurno(ctx, caja)
			return err
		},
		func(ctx context.Context) error {
			return model.Load(ctx, &d.Caja, "user", "cerrador", "sucursal")
		},
		func(ctx context.Context) (err error) {
			d.Boveda, err = model.Query[models.CuentaMovimiento]().
				WhereEq("caja_id", caja.ID).WhereIn("origen", []string{models.OrigenApertura, models.OrigenCierre}).
				OrderBy("id").Get(ctx)
			return err
		},
	)
	d.Resumen, d.Movimientos = turno.Resumen, turno.Movimientos

	return d, err
}

// Show devuelve el detalle del cierre de una caja (la web lo pide para su ventana de detalle).
func Show(r *web.Request) *web.Response {
	caja, fail := Cerrada(r)
	if fail != nil {
		return fail
	}
	detalle, err := DetalleDe(r, caja)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": detalle})
}

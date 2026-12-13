// Package trasladorecepciones confirma, en la sucursal de destino, lo que llegó de un traslado: entra
// a su stock con el costo y el vencimiento con que salió del origen, y lo que no llegó queda como
// faltante del traslado (ya salió del origen; no vuelve a ningún stock).
package trasladorecepciones

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/traslados"
	"app/inventario"
	"app/models"
	"app/reglas"
)

// RecepcionForm dice cuánto llegó de cada ítem; lo que no se menciona llegó completo.
type RecepcionForm struct {
	Nota  *string        `json:"nota"`
	Items []RecibidoForm `json:"items"`
}

func (f *RecepcionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

type RecibidoForm struct {
	ID               int64           `json:"id"`
	CantidadRecibida numeric.Decimal `json:"cantidad_recibida"`
}

func (i *RecibidoForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&i.CantidadRecibida, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad recibida").Invalid(reglas.NoEsNumero),
	)
}

// Recibir lo comparten la web y la API.
func Recibir(r *web.Request) (models.Traslado, *web.Response) {
	if err := auth.Authorize(r, models.Can("traslado.recibir")); err != nil {
		return models.Traslado{}, web.Fail(err)
	}

	traslado, fail := traslados.DelUsuario(r)
	if fail != nil {
		return traslado, fail
	}
	user := models.CurrentUser(r)
	if !user.EnSucursal(traslado.DestinoID) {
		return traslado, web.Invalid("traslado", "La recepción la confirma la sucursal de destino.")
	}

	form, err := r.Validate[RecepcionForm]()
	if err != nil {
		return traslado, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) (err error) {
		if traslado, err = traslados.Bloqueado(ctx, traslado.ID); err != nil {
			return err
		}
		if traslado.Estado != models.TrasladoEnviado {
			fail = web.Invalid("traslado", "Solo se recibe un traslado enviado.")
			return nil
		}
		items, err := model.Query[models.TrasladoItem]().WhereEq("traslado_id", traslado.ID).OrderBy("insumo_id").Get(ctx)
		if err != nil {
			return err
		}
		recibido, invalido := recibidos(items, form.Items)
		if invalido != nil {
			fail = invalido
			return nil
		}

		return ingresar(ctx, &traslado, items, recibido, activos.Limpio(form.Nota), user.ID)
	})
	if err != nil {
		return traslado, web.Fail(err)
	}
	if fail != nil {
		return traslado, fail
	}

	traslado, err = traslados.Detalle(r, traslado.ID)
	if err != nil {
		return traslado, web.Fail(err)
	}

	return traslado, nil
}

// recibidos es cuánto llegó de cada ítem: lo enviado, salvo lo que diga el formulario, que no puede
// pasar de lo enviado.
func recibidos(items []models.TrasladoItem, form []RecibidoForm) (map[int64]numeric.Decimal, *web.Response) {
	recibido := make(map[int64]numeric.Decimal, len(items))
	enviado := make(map[int64]numeric.Decimal, len(items))
	for _, item := range items {
		recibido[item.ID] = item.Cantidad
		enviado[item.ID] = item.Cantidad
	}

	var invalidos validation.Errors
	for n, f := range form {
		cantidad, ok := enviado[f.ID]
		switch {
		case !ok:
			invalidos.Add(fmt.Sprintf("items.%d.id", n), "Este ítem no es de este traslado.")
		case f.CantidadRecibida.Cmp(cantidad) > 0:
			invalidos.Add(fmt.Sprintf("items.%d.cantidad_recibida", n),
				fmt.Sprintf("No puede llegar más de lo enviado (%s).", traslados.Cantidad(cantidad)))
		default:
			recibido[f.ID] = f.CantidadRecibida.Round(3)
		}
	}
	if len(invalidos) > 0 {
		return nil, web.InvalidErrors(invalidos)
	}

	return recibido, nil
}

// ingresar suma al destino lo que llegó, como lotes al costo y con el vencimiento con que salió, y
// cierra el traslado con su faltante. El destino queda con los insumos asignados: si los recibe, los usa.
func ingresar(ctx context.Context, traslado *models.Traslado, items []models.TrasladoItem, recibido map[int64]numeric.Decimal, nota *string, userID int64) error {
	origen, err := model.Query[models.Sucursal]().WhereEq("id", traslado.OrigenID).First(ctx)
	if err != nil {
		return err
	}
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.InsumoID
	}
	if err := catalogo.Insumos.Asignar(ctx, traslado.DestinoID, ids...); err != nil {
		return err
	}

	motivo := fmt.Sprintf("Traslado #%d de %s", traslado.ID, origen.Nombre)
	var (
		cambios  []inventario.Cambio
		faltante numeric.Decimal
	)
	for _, item := range items {
		llego := recibido[item.ID]
		faltante = faltante.Add(item.Cantidad.Sub(llego).Mul(item.Costo))
		if llego.Sign() <= 0 {
			continue
		}
		cambio := inventario.Cambio{
			InsumoID: item.InsumoID, Tipo: models.MovTraslado, Cantidad: llego, Motivo: &motivo,
			VenceEn: item.VenceEn, Codigo: item.Codigo,
		}
		if item.Costo.Sign() > 0 {
			cambio.Costo = &item.Costo
		}
		cambios = append(cambios, cambio)
	}
	if _, err := inventario.Mover(ctx, traslado.DestinoID, &userID, cambios); err != nil {
		return err
	}

	ahora := time.Now()
	for _, item := range items {
		if err := model.Update(ctx, &item, db.Values{"cantidad_recibida": recibido[item.ID]}); err != nil {
			return err
		}
		if item.RequerimientoItemID != nil {
			if _, err := db.Table("requerimiento_items").WhereEq("id", *item.RequerimientoItemID).
				Update(ctx, db.Values{"cantidad_recibida": recibido[item.ID], "updated_at": ahora}); err != nil {
				return err
			}
		}
	}

	return model.Update(ctx, traslado, db.Values{
		"estado":         models.TrasladoRecibido,
		"recibido_por":   userID,
		"recibido_en":    ahora,
		"nota_recepcion": nota,
		"faltante":       faltante.Round(2),
	})
}

func Store(r *web.Request) *web.Response {
	traslado, fail := Recibir(r)
	if fail != nil {
		return fail
	}

	mensaje := fmt.Sprintf("Traslado #%d recibido", traslado.ID)
	if traslado.Faltante.Sign() > 0 {
		mensaje += fmt.Sprintf(": faltó S/ %s", traslado.Faltante.Round(2))
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}

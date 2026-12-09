// Package requerimientodecisiones aprueba o rechaza un requerimiento: primero lo revisa el
// administrador de la sucursal y, si es caro o pide bienes, lo aprueba gerencia.
package requerimientodecisiones

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/requerimientos"
	"app/models"
	"app/reglas"
)

type DecisionForm struct {
	Aprobar bool    `json:"aprobar"`
	Motivo  *string `json:"motivo"`
	// Cuánto se aprueba de cada ítem; los que no vienen quedan como estaban. Cero lo quita.
	Items []AjusteForm `json:"items"`
}

func (f *DecisionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, rule.When(!f.Aprobar, reglas.Requerido), reglas.MaxTexto(255)).Label("motivo"),
	)
}

type AjusteForm struct {
	ID       int64           `json:"id"`
	Cantidad numeric.Decimal `json:"cantidad"`
}

func (a *AjusteForm) Rules() validation.Rules {
	return validation.For(a,
		rule.Field(&a.ID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&a.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// Decidir resuelve el paso en que está el requerimiento; lo comparten la web y la API.
func Decidir(r *web.Request) (models.Requerimiento, *web.Response) {
	requerimiento, fail := requerimientos.DelUsuario(r)
	if fail != nil {
		return requerimiento, fail
	}

	var permiso string
	switch requerimiento.Estado {
	case models.RequerimientoPendiente:
		permiso = "requerimiento.revisar"
	case models.RequerimientoPorAprobar:
		permiso = "requerimiento.aprobar"
	default:
		return requerimiento, web.Invalid("requerimiento", "Este requerimiento ya fue resuelto.")
	}
	if err := auth.Authorize(r, models.Can(permiso)); err != nil {
		return requerimiento, web.Fail(err)
	}

	form, err := r.Validate[DecisionForm]()
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	user := models.CurrentUser(r)
	ahora := time.Now()
	if !form.Aprobar {
		motivo := strings.TrimSpace(*form.Motivo)
		err := model.Update(r, &requerimiento, db.Values{
			"estado":         models.RequerimientoRechazado,
			"rechazado_por":  user.ID,
			"rechazado_en":   ahora,
			"motivo_rechazo": motivo,
		})
		if err != nil {
			return requerimiento, web.Fail(err)
		}

		return requerimiento, nil
	}

	ajustes := map[int64]numeric.Decimal{}
	for _, a := range form.Items {
		ajustes[a.ID] = a.Cantidad.Round(3)
	}
	var invalidos validation.Errors
	for n, a := range form.Items {
		if !tieneItem(requerimiento, a.ID) {
			invalidos.Add(fmt.Sprintf("items.%d.id", n), "Este ítem no es de este requerimiento.")
		}
	}
	if len(invalidos) > 0 {
		return requerimiento, web.InvalidErrors(invalidos)
	}

	conBienes := false
	alguno := false
	for n, item := range requerimiento.Items {
		cantidad := item.Pedida()
		if c, ok := ajustes[item.ID]; ok {
			cantidad = c
		}
		requerimiento.Items[n].CantidadAprobada = &cantidad
		if cantidad.Sign() > 0 {
			alguno = true
			conBienes = conBienes || item.InsumoID == nil
		}
	}
	if !alguno {
		return requerimiento, web.Invalid("items", "Aprueba al menos un ítem, o rechaza el requerimiento.")
	}
	total := requerimientos.Total(requerimiento.Items)

	valores := db.Values{"total": total}
	if requerimiento.Estado == models.RequerimientoPendiente {
		valores["revisado_por"] = user.ID
		valores["revisado_en"] = ahora
	}
	// Quien revisa y además puede aprobar no tiene por qué mandárselo a sí mismo.
	puedeAprobar, _, err := user.Resolver(r, "requerimiento.aprobar")
	if err != nil {
		return requerimiento, web.Fail(err)
	}
	if requerimiento.Estado == models.RequerimientoPendiente && !puedeAprobar &&
		(conBienes || total.Cmp(models.UmbralGerencia) > 0) {
		valores["estado"] = models.RequerimientoPorAprobar
	} else {
		valores["estado"] = models.RequerimientoAprobado
		valores["aprobado_por"] = user.ID
		valores["aprobado_en"] = ahora
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		for _, item := range requerimiento.Items {
			_, err := db.Table("requerimiento_items").WhereEq("id", item.ID).
				Update(ctx, db.Values{"cantidad_aprobada": *item.CantidadAprobada, "updated_at": ahora})
			if err != nil {
				return err
			}
		}

		return model.Update(ctx, &requerimiento, valores)
	})
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	return requerimiento, nil
}

func tieneItem(requerimiento models.Requerimiento, id int64) bool {
	for _, i := range requerimiento.Items {
		if i.ID == id {
			return true
		}
	}

	return false
}

func Store(r *web.Request) *web.Response {
	requerimiento, fail := Decidir(r)
	if fail != nil {
		return fail
	}

	mensajes := map[string]string{
		models.RequerimientoRechazado:  "Requerimiento rechazado",
		models.RequerimientoPorAprobar: "Revisado: pasa a gerencia para su aprobación",
		models.RequerimientoAprobado:   "Requerimiento aprobado: ya se puede comprar",
	}
	inertia.Flash(r, "toast", mensajes[requerimiento.Estado])

	return web.Back()
}

// Package activotraslados mueve un bien a otra área o a otra sucursal y lo deja en su hoja de vida.
package activotraslados

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/models"
	"app/reglas"
)

type TrasladoForm struct {
	SucursalID int64   `json:"sucursal_id"`
	AreaID     *int64  `json:"area_id"`
	Motivo     *string `json:"motivo"`
}

func (f *TrasladoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SucursalID, reglas.Requerido,
			model.Exists[models.Sucursal]().Message("Esa sucursal no existe."),
		).Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&f.AreaID).Label("área").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Motivo, reglas.MaxTexto(150)).Label("motivo"),
	)
}

// Trasladar lo comparten la web y la API.
func Trasladar(r *web.Request) (models.Activo, *web.Response) {
	if err := auth.Authorize(r, models.Can("activo.trasladar")); err != nil {
		return models.Activo{}, web.Fail(err)
	}

	activo, fail := activos.DelUsuario(r)
	if fail != nil {
		return activo, fail
	}
	if activo.Estado == models.ActivoBaja {
		return activo, web.Invalid("sucursal_id", "Este bien ya fue dado de baja.")
	}

	form, err := r.Validate[TrasladoForm]()
	if err != nil {
		return activo, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(form.SucursalID) {
		return activo, web.Invalid("sucursal_id", "No trabajas en esa sucursal.")
	}
	if form.SucursalID == activo.SucursalID && sameArea(form.AreaID, activo.AreaID) {
		return activo, web.Invalid("area_id", "El bien ya está ahí.")
	}
	if ok, err := activos.AreaDeLaSucursal(r, form.AreaID, form.SucursalID); err != nil || !ok {
		if err != nil {
			return activo, web.Fail(err)
		}
		return activo, web.Invalid("area_id", "Esa área no es de la sucursal elegida.")
	}

	desde, err := lugar(r, activo.SucursalID, activo.AreaID)
	if err != nil {
		return activo, web.Fail(err)
	}
	hasta, err := lugar(r, form.SucursalID, form.AreaID)
	if err != nil {
		return activo, web.Fail(err)
	}
	detalle := desde + " → " + hasta
	if m := activos.Limpio(form.Motivo); m != nil {
		detalle += " (" + *m + ")"
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		valores := db.Values{"sucursal_id": form.SucursalID, "area_id": form.AreaID}
		// En otra sucursal, el responsable de antes ya no lo tiene a la mano.
		if form.SucursalID != activo.SucursalID {
			valores["responsable_id"] = nil
		}
		if err := model.Update(ctx, &activo, valores); err != nil {
			return err
		}

		return activos.Registrar(ctx, activo.ID, &userID, models.ActivoMovTraslado, detalle)
	})
	if err != nil {
		return activo, web.Fail(err)
	}

	return activo, nil
}

func sameArea(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

// lugar nombra dónde está un bien: "Sede Centro · Terraza".
func lugar(ctx context.Context, sucursalID int64, areaID *int64) (string, error) {
	sucursal, err := model.Query[models.Sucursal]().WhereEq("id", sucursalID).First(ctx)
	if err != nil {
		return "", err
	}
	partes := []string{sucursal.Nombre}
	if areaID != nil {
		area, err := model.Query[models.Area]().WhereEq("id", *areaID).First(ctx)
		if err != nil {
			return "", err
		}
		partes = append(partes, area.Nombre)
	}

	return strings.Join(partes, " · "), nil
}

func Store(r *web.Request) *web.Response {
	activo, fail := Trasladar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s trasladado", activo.Codigo))

	return web.Back()
}

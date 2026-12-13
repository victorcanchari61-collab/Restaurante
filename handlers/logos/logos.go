// Package logos guarda el logo de la empresa que sale en la representación impresa de los comprobantes.
package logos

import (
	"encoding/base64"
	"io"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/impresion"
	"app/models"
	"app/reglas"
)

type LogoForm struct {
	Archivo *web.Upload `json:"archivo"`
}

func (f *LogoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Archivo, reglas.Requerido, rule.Mimes("png", "jpg").Message("El logo debe ser una imagen PNG o JPG."), rule.Max(1024).Message("El logo no debe pasar de 1 MB.")).Label("logo"),
	)
}

// Guardar lo comparten la web y la API; la empresa debe estar configurada antes.
func Guardar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	form, err := r.Validate[LogoForm]()
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}
	if emisor == nil {
		return models.Emisor{}, web.Invalid("archivo", "Primero guarda los datos de la empresa.")
	}

	archivo, err := form.Archivo.Open()
	if err != nil {
		return *emisor, web.Fail(err)
	}
	contenido, err := io.ReadAll(archivo)
	archivo.Close()
	if err != nil {
		return *emisor, web.Fail(err)
	}

	logo := "data:" + http.DetectContentType(contenido) + ";base64," + base64.StdEncoding.EncodeToString(contenido)
	if _, _, err := impresion.LeerLogo(logo); err != nil {
		return *emisor, web.Invalid("archivo", "No se puede usar esta imagen: guárdala de nuevo como PNG o JPG.")
	}
	if err := model.Update(r, emisor, db.Values{"logo": logo}); err != nil {
		return *emisor, web.Fail(err)
	}
	emisor.Logo = &logo

	return *emisor, nil
}

// Quitar deja los comprobantes sin logo.
func Quitar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}
	if emisor == nil {
		return models.Emisor{}, web.Invalid("archivo", "Primero guarda los datos de la empresa.")
	}
	if err := model.Update(r, emisor, db.Values{"logo": nil}); err != nil {
		return *emisor, web.Fail(err)
	}
	emisor.Logo = nil

	return *emisor, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Logo guardado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := Quitar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Logo quitado")

	return web.Back()
}

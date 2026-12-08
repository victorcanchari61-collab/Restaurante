// Package certificados guarda el certificado digital con el que se firman las boletas y facturas.
// En modo beta se puede generar uno de prueba, que SUNAT acepta solo en su servidor de pruebas.
package certificados

import (
	"io"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
	"app/reglas"
	"app/sunat"
)

type CertificadoForm struct {
	Archivo *web.Upload `json:"archivo"`
	Clave   string      `json:"clave"`
	// Prueba genera un certificado autofirmado en vez de subir uno.
	Prueba bool `json:"prueba"`
}

func (f *CertificadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Archivo, rule.Max(512)).Label("certificado"),
		rule.Field(&f.Clave, reglas.MaxTexto(100)).Label("contraseña del certificado"),
	)
}

func Guardar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	form, err := r.Validate[CertificadoForm]()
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

	var cert sunat.Certificado
	switch {
	case form.Prueba:
		if emisor.Entorno != sunat.Beta {
			return *emisor, web.Invalid("archivo", "El certificado de prueba solo sirve en modo beta.")
		}
		if cert, err = sunat.CertificadoDePrueba(emisor.RUC, emisor.RazonSocial); err != nil {
			return *emisor, web.Fail(err)
		}
	case form.Archivo == nil:
		return *emisor, web.Invalid("archivo", "Elige el archivo .pem o .pfx del certificado.")
	default:
		archivo, err := form.Archivo.Open()
		if err != nil {
			return *emisor, web.Fail(err)
		}
		contenido, err := io.ReadAll(archivo)
		archivo.Close()
		if err != nil {
			return *emisor, web.Fail(err)
		}
		if cert, err = sunat.LeerCertificado(contenido, form.Clave); err != nil {
			return *emisor, web.Invalid("archivo", err.Error())
		}
		// En producción SUNAT rechaza lo firmado con el certificado de otra empresa.
		if rucs := cert.RUCs(); emisor.Entorno == sunat.Produccion && len(rucs) > 0 && !slices.Contains(rucs, emisor.RUC) {
			return *emisor, web.Invalid("archivo", "El certificado es de otro RUC ("+rucs[0]+").")
		}
	}

	err = model.Update(r, emisor, db.Values{
		"certificado":         crypt.NewEncrypted(cert.PEM()),
		"certificado_titular": cert.Titular(),
		"certificado_vence":   cert.Cert.NotAfter,
	})
	if err != nil {
		return *emisor, web.Fail(err)
	}

	return *emisor, nil
}

func Store(r *web.Request) *web.Response {
	e, fail := Guardar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Certificado guardado: "+*e.CertificadoTitular)

	return web.Back()
}

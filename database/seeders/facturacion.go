package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/crypt"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/sunat"
)

// facturacion deja lista la emisión en el servidor beta de SUNAT, con los datos de prueba que SUNAT
// publica, y crea las series F00n, B00n, NV0n y las de notas (FC0n, BC0n, FD0n, BD0n) de cada sucursal. No toca una empresa ya configurada.
func facturacion(ctx context.Context) error {
	existe, err := model.Query[models.Emisor]().Exists(ctx)
	if err != nil {
		return err
	}
	if !existe {
		cert, err := sunat.CertificadoDePrueba("20000000001", "RESTAURANTE DEMO S.A.C.")
		if err != nil {
			return err
		}
		usuario, comercial := "MODDATOS", "Restaurante Demo"
		clave, pem := crypt.NewEncrypted("moddatos"), crypt.NewEncrypted(cert.PEM())
		titular, vence := cert.Titular(), cert.Cert.NotAfter
		emisor := models.Emisor{
			RUC: "20000000001", RazonSocial: "RESTAURANTE DEMO S.A.C.", NombreComercial: &comercial,
			Direccion: "AV. LARCO 123", Ubigeo: "150122", Departamento: "LIMA", Provincia: "LIMA", Distrito: "MIRAFLORES",
			TasaIGV: numeric.FromInt(18), Entorno: sunat.Beta,
			UsuarioSOL: &usuario, ClaveSOL: &clave, Certificado: &pem, CertificadoTitular: &titular, CertificadoVence: &vence,
		}
		if err := model.Create(ctx, &emisor); err != nil {
			return err
		}
	}

	sucursales, err := model.Query[models.Sucursal]().OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	for i, s := range sucursales {
		for _, serie := range []models.Serie{
			{Tipo: models.TipoFactura, Serie: fmt.Sprintf("F%03d", i+1)},
			{Tipo: models.TipoBoleta, Serie: fmt.Sprintf("B%03d", i+1)},
			{Tipo: models.TipoNotaVenta, Serie: fmt.Sprintf("NV%02d", i+1)},
			{Tipo: models.TipoNotaCredito, Serie: fmt.Sprintf("FC%02d", i+1)},
			{Tipo: models.TipoNotaCredito, Serie: fmt.Sprintf("BC%02d", i+1)},
			{Tipo: models.TipoNotaDebito, Serie: fmt.Sprintf("FD%02d", i+1)},
			{Tipo: models.TipoNotaDebito, Serie: fmt.Sprintf("BD%02d", i+1)},
		} {
			usada, err := model.Query[models.Serie]().WhereEq("tipo", serie.Tipo).WhereEq("serie", serie.Serie).Exists(ctx)
			if err != nil {
				return err
			}
			if usada {
				continue
			}
			serie.SucursalID = s.ID
			if err := model.Create(ctx, &serie); err != nil {
				return err
			}
		}
	}

	return nil
}

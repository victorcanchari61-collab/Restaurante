package guias

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
	"app/sunat"
)

// Emitir le da a un borrador el siguiente número de la serie T… de su sucursal y la fecha de
// emisión; queda pendiente de envío. Va dentro de una transacción.
func Emitir(ctx context.Context, g *models.Guia, emisor models.Emisor) (*web.Response, error) {
	if g.TrasladoEn.Before(date.Of(models.Ahora())) {
		return web.Invalid("traslado_en", "La fecha de traslado ya pasó: corrige el borrador antes de emitirlo."), nil
	}

	serie, fail, err := comprobantes.Numerar(ctx, g.SucursalID, models.TipoGuia, "", "guia")
	if err != nil || fail != nil {
		return fail, err
	}

	tomada, err := model.Query[models.Guia]().WhereEq("id", g.ID).WhereEq("estado", models.GuiaBorrador).
		Update(ctx, db.Values{"serie": serie.Serie, "numero": serie.Ultimo, "entorno": emisor.Entorno,
			"emitida_en": time.Now(), "estado": models.GuiaPendiente, "updated_at": time.Now()})
	if err != nil {
		return nil, err
	}
	if tomada == 0 {
		return web.Invalid("guia", "Otra persona ya emitió esta guía."), nil
	}

	return nil, nil
}

// reintentables son los estados desde los que se puede (volver a) enviar.
var reintentables = []any{models.GuiaPendiente, models.GuiaError}

// Enviar firma la guía la primera vez, la manda a SUNAT y, si da ticket, pregunta enseguida por la
// constancia. Un reenvío usa el mismo XML firmado. Si otro proceso ya la está enviando, la devuelve
// tal cual.
func Enviar(ctx context.Context, id int64) (models.Guia, error) {
	tomada, err := model.Query[models.Guia]().WhereEq("id", id).WhereIn("estado", reintentables).
		Update(ctx, db.Values{"estado": models.GuiaEnviando, "updated_at": time.Now()})
	if err == nil && tomada == 0 {
		// Un envío que quedó colgado (se cayó el servidor a medias) se puede retomar a los dos minutos.
		tomada, err = model.Query[models.Guia]().
			WhereEq("id", id).WhereEq("estado", models.GuiaEnviando).WhereLt("updated_at", time.Now().Add(-2*time.Minute)).
			Update(ctx, db.Values{"estado": models.GuiaEnviando, "updated_at": time.Now()})
	}
	if err != nil {
		return models.Guia{}, err
	}

	g, err := model.Query[models.Guia]().WhereEq("id", id).With("items").First(ctx)
	if err != nil || tomada == 0 {
		return g, err
	}

	emisor, cred, mensaje, err := credenciales(ctx)
	if err != nil {
		return g, err
	}
	if mensaje != "" {
		return g, model.Update(ctx, &g, db.Values{"estado": models.GuiaError, "sunat_mensaje": mensaje})
	}

	if g.XML == nil {
		cert, err := sunat.LeerCertificado([]byte(emisor.Certificado.Value), "")
		if err != nil {
			return g, model.Update(ctx, &g, db.Values{"estado": models.GuiaError, "sunat_mensaje": err.Error()})
		}
		firmado, hash, err := sunat.Firmar(Documento(g, emisor).XML(), cert)
		if err != nil {
			return g, model.Update(ctx, &g, db.Values{"estado": models.GuiaError, "sunat_mensaje": "No se pudo firmar: " + err.Error()})
		}
		if err := model.Update(ctx, &g, db.Values{"xml": string(firmado), "hash": hash}); err != nil {
			return g, err
		}
	}

	r := sunat.EnviarGuia(ctx, *g.Entorno, cred, Documento(g, emisor).Nombre(), []byte(*g.XML))
	if r.Estado != sunat.EnProceso {
		return g, guardarRespuesta(ctx, &g, r)
	}

	err = model.Update(ctx, &g, db.Values{
		"estado": models.GuiaEnviada, "ticket": r.Ticket, "enviada_en": time.Now(),
		"sunat_codigo": nil, "sunat_mensaje": r.Mensaje,
	})
	if err != nil {
		return g, err
	}

	return Consultar(ctx, g)
}

// Consultar pregunta a SUNAT por el ticket de una guía enviada y guarda su constancia. Si SUNAT aún
// la procesa (o no se le pudo preguntar), la guía sigue enviada.
func Consultar(ctx context.Context, g models.Guia) (models.Guia, error) {
	_, cred, mensaje, err := credenciales(ctx)
	if err != nil {
		return g, err
	}
	if mensaje != "" {
		return g, model.Update(ctx, &g, db.Values{"sunat_mensaje": mensaje})
	}

	r := sunat.ConsultarGuia(ctx, *g.Entorno, cred, *g.Ticket)
	if r.Estado == sunat.EnProceso {
		return g, model.Update(ctx, &g, db.Values{"sunat_mensaje": r.Mensaje})
	}

	return g, guardarRespuesta(ctx, &g, r)
}

// estados traduce la respuesta de SUNAT al estado de la guía.
var estados = map[string]string{
	sunat.Aceptado:  models.GuiaAceptada,
	sunat.Observado: models.GuiaObservada,
	sunat.Rechazado: models.GuiaRechazada,
	sunat.Error:     models.GuiaError,
}

func guardarRespuesta(ctx context.Context, g *models.Guia, r sunat.Respuesta) error {
	valores := db.Values{"estado": estados[r.Estado], "sunat_codigo": nil, "sunat_mensaje": r.Mensaje, "sunat_notas": nil}
	if r.Codigo != "" {
		valores["sunat_codigo"] = r.Codigo
	}
	if len(r.Notas) > 0 {
		notas, _ := json.Marshal(r.Notas)
		valores["sunat_notas"] = string(notas)
	}
	if len(r.CDR) > 0 {
		valores["cdr"] = base64.StdEncoding.EncodeToString(r.CDR)
	}
	if r.QR != "" {
		valores["sunat_qr"] = r.QR
	}

	return model.Update(ctx, g, valores)
}

// credenciales trae la empresa y sus credenciales de la API de SUNAT; mensaje dice qué falta configurar.
func credenciales(ctx context.Context) (models.Emisor, sunat.CredencialesGRE, string, error) {
	emisor, err := comprobantes.EmisorActual(ctx)
	if err != nil {
		return models.Emisor{}, sunat.CredencialesGRE{}, "", err
	}
	if emisor == nil || !emisor.ListoGRE() {
		return models.Emisor{}, sunat.CredencialesGRE{}, FaltaConfigurar, nil
	}

	return *emisor, sunat.CredencialesGRE{
		Credenciales: sunat.Credenciales{RUC: emisor.RUC, Usuario: *emisor.UsuarioSOL, Clave: emisor.ClaveSOL.Value},
		ClientID:     *emisor.GreClientID,
		ClientSecret: emisor.GreClientSecret.Value,
	}, "", nil
}

const FaltaConfigurar = "Para emitir guías configura la clave SOL, el certificado y las credenciales de la API de SUNAT (Configuración › Facturación)."

// Documento arma, desde lo guardado, la guía que se firma.
func Documento(g models.Guia, e models.Emisor) sunat.Guia {
	doc := sunat.Guia{
		Serie: deref(g.Serie), Numero: derefInt(g.Numero), Observaciones: deref(g.Observaciones),
		Empresa:      sunat.Empresa{RUC: e.RUC, RazonSocial: e.RazonSocial},
		Destinatario: sunat.Cliente{TipoDoc: g.DestinatarioTipoDoc, NumDoc: g.DestinatarioNumDoc, Nombre: g.DestinatarioNombre},
		Motivo:       g.Motivo, DescripcionMotivo: deref(g.MotivoDescripcion), Modalidad: g.Modalidad,
		InicioTraslado: g.TrasladoEn.In(sunat.Lima),
		PesoBruto:      g.PesoBruto, UnidadPeso: g.PesoUnidad, Bultos: derefInt(g.Bultos),
		Partida: sunat.Punto{Ubigeo: g.PartidaUbigeo, Direccion: g.PartidaDireccion, Establecimiento: deref(g.PartidaCodigo), RUC: e.RUC},
		Llegada: sunat.Punto{Ubigeo: g.LlegadaUbigeo, Direccion: g.LlegadaDireccion, Establecimiento: deref(g.LlegadaCodigo),
			RUC: g.DestinatarioNumDoc},
		Placa: deref(g.VehiculoPlaca),
	}
	if g.EmitidaEn != nil {
		doc.Emision = *g.EmitidaEn
	}
	// El nombre del motivo "Otros" lo escribe el usuario; los demás llevan el del catálogo.
	if doc.DescripcionMotivo == "" {
		doc.DescripcionMotivo = models.MotivosTraslado[g.Motivo]
	}
	if g.Modalidad == models.TransportePublico {
		doc.Transportista = &sunat.Transportista{RUC: deref(g.TransportistaRUC), RazonSocial: deref(g.TransportistaNombre),
			MTC: deref(g.TransportistaMTC)}
	} else {
		doc.Conductor = &sunat.Conductor{TipoDoc: sunat.DocDNI, NumDoc: deref(g.ConductorDoc), Nombres: deref(g.ConductorNombres),
			Apellidos: deref(g.ConductorApellidos), Licencia: deref(g.ConductorLicencia)}
	}
	if g.DocTipo != nil && g.DocNumero != nil {
		doc.Relacionado = &sunat.Relacionado{Tipo: *g.DocTipo, Numero: *g.DocNumero, RUC: deref(g.DocRUC)}
	}
	for _, item := range g.Items {
		doc.Items = append(doc.Items, sunat.ItemGuia{Codigo: deref(item.Codigo), Descripcion: item.Descripcion,
			Unidad: item.Unidad, Cantidad: item.Cantidad})
	}

	return doc
}

// Resultado resume en una línea cómo quedó la guía.
func Resultado(g models.Guia) string {
	doc := "Guía " + g.Documento()
	switch g.Estado {
	case models.GuiaAceptada:
		return doc + " aceptada por SUNAT"
	case models.GuiaObservada:
		return doc + " aceptada con observaciones"
	case models.GuiaRechazada:
		return doc + " rechazada por SUNAT"
	case models.GuiaEnviada:
		return doc + " enviada: SUNAT aún no responde"
	default:
		return doc + " pendiente de envío a SUNAT"
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

func derefInt(n *int) int {
	if n == nil {
		return 0
	}

	return *n
}

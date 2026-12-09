package sunat

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
)

// ServicioGRE son las direcciones de la API REST con que SUNAT recibe las guías de remisión desde
// 2023: Token da el acceso (OAuth2, con el client_id de la aplicación) y API recibe y responde.
type ServicioGRE struct {
	Token string
	API   string
}

// SUNAT no publica un entorno de pruebas propio para esta API: en beta se usa el de pruebas que
// ofrece Nubefact, el que usan las librerías de facturación (cada empresa usa su client_id de prueba).
var ServiciosGRE = map[string]ServicioGRE{
	Beta:       {Token: "https://gre-test.nubefact.com/v1/clientessol/%s/oauth2/token", API: "https://gre-test.nubefact.com/v1"},
	Produccion: {Token: "https://api-seguridad.sunat.gob.pe/v1/clientessol/%s/oauth2/token/", API: "https://api-cpe.sunat.gob.pe/v1"},
}

// EnProceso es la guía que SUNAT recibió (dio ticket) y aún no responde.
const EnProceso = "en_proceso"

// CredencialesGRE son las de SOL más las de la aplicación registrada en SUNAT para usar su API.
type CredencialesGRE struct {
	Credenciales
	ClientID     string
	ClientSecret string
}

// EnviarGuia manda la guía firmada y devuelve el ticket con que se consulta (Estado EnProceso).
// Un Error se puede reintentar; un Rechazado no.
func EnviarGuia(ctx context.Context, entorno string, cred CredencialesGRE, nombre string, firmado []byte) Respuesta {
	acceso, fallo := tokenGRE(ctx, entorno, cred)
	if fallo != nil {
		return *fallo
	}

	zipeado, err := zipear(nombre, firmado)
	if err != nil {
		return Respuesta{Estado: Error, Mensaje: err.Error()}
	}
	suma := sha256.Sum256(zipeado)
	cuerpo := map[string]any{"archivo": map[string]string{
		"nomArchivo": nombre + ".zip",
		"arcGreZip":  base64.StdEncoding.EncodeToString(zipeado),
		"hashZip":    hex.EncodeToString(suma[:]),
	}}

	res, err := httpclient.Token(acceso).AcceptJSON().JSON(cuerpo).
		Post(ctx, ServiciosGRE[entorno].API+"/contribuyente/gem/comprobantes/"+nombre)
	if err != nil {
		return Respuesta{Estado: Error, Mensaje: "No se pudo conectar con SUNAT: " + err.Error()}
	}
	if !res.Successful() {
		return falloGRE(res)
	}

	recibido, err := res.JSON[struct {
		Ticket string `json:"numTicket"`
	}]()
	if err != nil || recibido.Ticket == "" {
		return Respuesta{Estado: Error, Mensaje: "SUNAT no devolvió el ticket: " + recortar(res.Text(), 200)}
	}

	return Respuesta{Estado: EnProceso, Ticket: recibido.Ticket, Mensaje: "SUNAT recibió la guía y la está procesando."}
}

// ConsultarGuia pregunta por el ticket: sigue EnProceso o trae la constancia (aceptada, observada
// o rechazada).
func ConsultarGuia(ctx context.Context, entorno string, cred CredencialesGRE, ticket string) Respuesta {
	// Si no se le pudo preguntar a SUNAT, el ticket sigue valiendo: la guía queda esperando respuesta.
	sinRespuesta := func(motivo string) Respuesta {
		return Respuesta{Estado: EnProceso, Ticket: ticket, Mensaje: "No se pudo consultar a SUNAT: " + motivo}
	}

	acceso, fallo := tokenGRE(ctx, entorno, cred)
	if fallo != nil {
		return sinRespuesta(fallo.Mensaje)
	}

	res, err := httpclient.Token(acceso).AcceptJSON().
		Get(ctx, ServiciosGRE[entorno].API+"/contribuyente/gem/comprobantes/envios/"+url.PathEscape(ticket))
	if err != nil {
		return sinRespuesta(err.Error())
	}
	if !res.Successful() {
		return sinRespuesta(falloGRE(res).Mensaje)
	}

	estado, err := res.JSON[struct {
		Codigo string `json:"codRespuesta"`
		CDR    string `json:"arcCdr"`
		Error  struct {
			Codigo  string `json:"numError"`
			Mensaje string `json:"desError"`
		} `json:"error"`
	}]()
	if err != nil {
		return sinRespuesta("respondió algo que no se entiende: " + recortar(res.Text(), 200))
	}

	var r Respuesta
	switch {
	case estado.Codigo == "98":
		r = Respuesta{Estado: EnProceso, Mensaje: "SUNAT aún está procesando la guía."}
	case estado.CDR != "":
		zipeado, err := base64.StdEncoding.DecodeString(estado.CDR)
		if err != nil {
			r = Respuesta{Estado: Error, Mensaje: "La constancia de SUNAT no se pudo leer."}
			break
		}
		r = leerCDR(zipeado)
	case estado.Error.Codigo != "":
		codigo := digitos.FindString(estado.Error.Codigo)
		r = Respuesta{Estado: estadoDeFallo(codigo), Codigo: codigo, Mensaje: strings.TrimSpace(estado.Error.Mensaje)}
	default:
		r = Respuesta{Estado: Error, Mensaje: "SUNAT respondió sin constancia (código " + estado.Codigo + ")."}
	}
	r.Ticket = ticket

	return r
}

// tokenGRE pide el acceso a la API; dura una hora, pero se pide en cada operación porque son pocas.
func tokenGRE(ctx context.Context, entorno string, cred CredencialesGRE) (string, *Respuesta) {
	res, err := httpclient.AcceptJSON().Form(url.Values{
		"grant_type":    {"password"},
		"scope":         {"https://api-cpe.sunat.gob.pe"},
		"client_id":     {cred.ClientID},
		"client_secret": {cred.ClientSecret},
		"username":      {cred.RUC + cred.Usuario},
		"password":      {cred.Clave},
	}).Post(ctx, fmt.Sprintf(ServiciosGRE[entorno].Token, url.PathEscape(cred.ClientID)))
	if err != nil {
		return "", &Respuesta{Estado: Error, Mensaje: "No se pudo conectar con SUNAT: " + err.Error()}
	}

	acceso, _ := res.JSON[struct {
		Token   string `json:"access_token"`
		Mensaje string `json:"error_description"`
	}]()
	if !res.Successful() || acceso.Token == "" {
		mensaje := "SUNAT no dio acceso a su API: revisa el client_id, el client_secret y la clave SOL."
		if acceso.Mensaje != "" {
			mensaje += " (" + acceso.Mensaje + ")"
		}
		return "", &Respuesta{Estado: Error, Codigo: fmt.Sprint(res.Status), Mensaje: mensaje}
	}

	return acceso.Token, nil
}

// falloGRE lee el error de la API: {"cod", "msg", "errors": [{"cod", "msg"}]}. Un código de 2000 a
// 3999 es un rechazo de la guía; lo demás (o una caída del servicio) se puede reintentar.
func falloGRE(res *httpclient.Response) Respuesta {
	fallo, err := res.JSON[struct {
		Codigo  string `json:"cod"`
		Mensaje string `json:"msg"`
		Errores []struct {
			Codigo  string `json:"cod"`
			Mensaje string `json:"msg"`
		} `json:"errors"`
	}]()
	if err != nil || res.Status >= http.StatusInternalServerError {
		return Respuesta{Estado: Error, Codigo: fmt.Sprint(res.Status), Mensaje: "SUNAT no pudo atender el envío: " + recortar(res.Text(), 200)}
	}

	codigo, mensaje := fallo.Codigo, fallo.Mensaje
	if len(fallo.Errores) > 0 {
		codigo, mensaje = fallo.Errores[0].Codigo, fallo.Errores[0].Mensaje
	}
	codigo = digitos.FindString(codigo)

	return Respuesta{Estado: estadoDeFallo(codigo), Codigo: codigo, Mensaje: strings.TrimSpace(mensaje)}
}

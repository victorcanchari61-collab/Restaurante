// Package guias registra las guías de remisión remitente de una sucursal: el traslado de insumos a
// otro local de la empresa, la devolución a un proveedor u otro motivo. La guía nace como borrador
// (se edita o se elimina); emitirla, consultarla, anularla y recibirla son sus propios paquetes.
package guias

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/comprobantes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
	"app/sunat"
)

const (
	patronRUC   = `^(10|15|16|17|20)\d{9}$`
	patronDNI   = `^\d{8}$`
	patronPlaca = `^(?:[A-Za-z0-9]-?){5,7}[A-Za-z0-9]$`
)

type GuiaForm struct {
	TrasladoEn          *date.Date      `json:"traslado_en"`
	Motivo              string          `json:"motivo"`
	MotivoDescripcion   *string         `json:"motivo_descripcion"`
	Modalidad           string          `json:"modalidad"`
	TransportistaRUC    *string         `json:"transportista_ruc"`
	TransportistaNombre *string         `json:"transportista_nombre"`
	TransportistaMTC    *string         `json:"transportista_mtc"`
	ConductorDoc        *string         `json:"conductor_doc"`
	ConductorNombres    *string         `json:"conductor_nombres"`
	ConductorApellidos  *string         `json:"conductor_apellidos"`
	ConductorLicencia   *string         `json:"conductor_licencia"`
	VehiculoPlaca       *string         `json:"vehiculo_placa"`
	PesoBruto           numeric.Decimal `json:"peso_bruto"`
	PesoUnidad          string          `json:"peso_unidad"`
	Bultos              *int            `json:"bultos"`
	PartidaUbigeo       string          `json:"partida_ubigeo"`
	PartidaDireccion    string          `json:"partida_direccion"`
	PartidaCodigo       *string         `json:"partida_codigo"`
	// En un traslado entre locales propios (motivo 04): la sucursal que recibe.
	DestinoSucursalID *int64  `json:"destino_sucursal_id"`
	LlegadaUbigeo     string  `json:"llegada_ubigeo"`
	LlegadaDireccion  string  `json:"llegada_direccion"`
	LlegadaCodigo     *string `json:"llegada_codigo"`
	// En los demás motivos, a quién se le entrega (en el 04 es la misma empresa).
	DestinatarioTipoDoc *string `json:"destinatario_tipo_doc"`
	DestinatarioNumDoc  *string `json:"destinatario_num_doc"`
	DestinatarioNombre  *string `json:"destinatario_nombre"`
	ProveedorID         *int64  `json:"proveedor_id"`
	// El documento que sustenta el traslado: una compra registrada o uno escrito a mano.
	CompraID      *int64     `json:"compra_id"`
	DocTipo       *string    `json:"doc_tipo"`
	DocNumero     *string    `json:"doc_numero"`
	DocRUC        *string    `json:"doc_ruc"`
	Observaciones *string    `json:"observaciones"`
	MoverStock    bool       `json:"mover_stock"`
	Items         []ItemForm `json:"items"`
}

func (f *GuiaForm) Rules() validation.Rules {
	publico := f.Modalidad == models.TransportePublico
	privado := f.Modalidad == models.TransportePrivado
	propio := f.Motivo == models.MotivoTrasladoPropio
	ubigeo := reglas.Formato(`^\d{6}$`, "El ubigeo tiene 6 dígitos.")
	establecimiento := reglas.Formato(`^\d{4}$`, "El código de establecimiento tiene 4 dígitos (0000 es el domicilio fiscal).")

	return validation.For(f,
		rule.Field(&f.TrasladoEn, reglas.Requerido).Label("fecha de traslado").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Motivo, reglas.Requerido, reglas.Opcion(motivos()...)).Label("motivo"),
		rule.Field(&f.MotivoDescripcion, rule.When(f.Motivo == models.MotivoOtros, reglas.Requerido), reglas.MaxTexto(100)).
			Label("descripción del motivo"),
		rule.Field(&f.Modalidad, reglas.Requerido, reglas.Opcion(models.TransportePublico, models.TransportePrivado)).
			Label("modalidad"),
		rule.Field(&f.TransportistaRUC, rule.When(publico, reglas.Requerido),
			reglas.Formato(patronRUC, "El RUC del transportista tiene 11 dígitos.")).Label("RUC del transportista"),
		rule.Field(&f.TransportistaNombre, rule.When(publico, reglas.Requerido), reglas.MaxTexto(200)).
			Label("razón social del transportista"),
		rule.Field(&f.TransportistaMTC, reglas.Formato(`^[A-Za-z0-9-]{1,20}$`, "El registro MTC lleva hasta 20 letras y números.")).
			Label("registro MTC"),
		rule.Field(&f.ConductorDoc, rule.When(privado, reglas.Requerido),
			reglas.Formato(patronDNI, "El DNI del conductor tiene 8 dígitos.")).Label("DNI del conductor"),
		rule.Field(&f.ConductorNombres, rule.When(privado, reglas.Requerido), reglas.MaxTexto(100)).Label("nombres del conductor"),
		rule.Field(&f.ConductorApellidos, rule.When(privado, reglas.Requerido), reglas.MaxTexto(100)).Label("apellidos del conductor"),
		rule.Field(&f.ConductorLicencia, rule.When(privado, reglas.Requerido),
			reglas.Formato(`^[A-Za-z0-9]{9,10}$`, "La licencia tiene 9 o 10 letras y números, como Q12345678.")).
			Label("licencia de conducir"),
		rule.Field(&f.VehiculoPlaca, rule.When(privado, reglas.Requerido),
			reglas.Formato(patronPlaca, "La placa tiene de 6 a 8 letras y números, como ABC123 o ABC-123.")).Label("placa"),
		rule.Field(&f.PesoBruto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("peso bruto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.PesoUnidad, reglas.Requerido, reglas.Opcion("KGM", "TNE")).Label("unidad del peso"),
		rule.Field(&f.Bultos, reglas.MinNumero(0), reglas.MaxNumero(999999)).Label("bultos").Invalid(reglas.NoEsNumero),
		rule.Field(&f.PartidaUbigeo, reglas.Requerido, ubigeo).Label("ubigeo de partida"),
		rule.Field(&f.PartidaDireccion, reglas.Requerido, reglas.MaxTexto(200)).Label("dirección de partida"),
		rule.Field(&f.PartidaCodigo, establecimiento).Label("establecimiento de partida"),
		rule.Field(&f.DestinoSucursalID, rule.When(propio, reglas.Requerido),
			model.Exists[models.Sucursal]().Message("Esa sucursal no existe."),
		).Label("sucursal de destino").Invalid(reglas.NoEsNumero),
		rule.Field(&f.LlegadaUbigeo, reglas.Requerido, ubigeo).Label("ubigeo de llegada"),
		rule.Field(&f.LlegadaDireccion, reglas.Requerido, reglas.MaxTexto(200)).Label("dirección de llegada"),
		rule.Field(&f.LlegadaCodigo, establecimiento).Label("establecimiento de llegada"),
		rule.Field(&f.DestinatarioTipoDoc, rule.When(!propio, reglas.Requerido),
			reglas.Opcion(sunat.DocDNI, sunat.DocRUC, sunat.DocCE)).Label("tipo de documento del destinatario"),
		rule.Field(&f.DestinatarioNumDoc, rule.When(!propio, reglas.Requerido), reglas.MaxTexto(15)).
			Label("documento del destinatario"),
		rule.Field(&f.DestinatarioNombre, rule.When(!propio, reglas.Requerido), reglas.MaxTexto(200)).Label("destinatario"),
		rule.Field(&f.ProveedorID, model.Exists[models.Proveedor]().Message("Ese proveedor no existe.")).
			Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.CompraID, model.Exists[models.Compra]().Message("Esa compra no existe.")).
			Label("compra").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DocTipo, reglas.Opcion("01", "03", "09")).Label("tipo de documento relacionado"),
		rule.Field(&f.DocNumero, rule.When(f.DocTipo != nil && *f.DocTipo != "", reglas.Requerido),
			reglas.Formato(`^[A-Za-z0-9]{4}-\d{1,8}$`, "Escribe la serie y el número, como F001-123.")).Label("número del documento"),
		rule.Field(&f.DocRUC, reglas.Formato(patronRUC, "El RUC tiene 11 dígitos.")).Label("RUC del emisor del documento"),
		rule.Field(&f.Observaciones, reglas.MaxTexto(250)).Label("observaciones"),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un bien."),
			rule.Max(100).Message("Una guía lleva como máximo :max bienes."),
		).Label("bienes"),
	)
}

// ItemForm es un insumo del catálogo o, sin él, un bien descrito a mano con su unidad de SUNAT.
type ItemForm struct {
	InsumoID    *int64          `json:"insumo_id"`
	Descripcion *string         `json:"descripcion"`
	Unidad      *string         `json:"unidad"`
	Cantidad    numeric.Decimal `json:"cantidad"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Descripcion, rule.When(i.InsumoID == nil, reglas.Requerido), reglas.MaxTexto(250)).Label("descripción"),
		rule.Field(&i.Unidad, reglas.Opcion(models.UnidadesGuia...)).Label("unidad"),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

func motivos() []string {
	lista := make([]string, 0, len(models.MotivosTraslado))
	for m := range models.MotivosTraslado {
		lista = append(lista, m)
	}

	return lista
}

var documentos = map[string]*regexp.Regexp{
	sunat.DocDNI: regexp.MustCompile(patronDNI),
	sunat.DocRUC: regexp.MustCompile(patronRUC),
	sunat.DocCE:  regexp.MustCompile(`^[A-Za-z0-9]{6,12}$`),
}

// Preparar revisa lo que las reglas no alcanzan y arma la guía (sin número) con sus bienes. origen
// es la sucursal desde donde sale.
func Preparar(ctx context.Context, form GuiaForm, origen models.Sucursal, g *models.Guia) ([]models.GuiaItem, *web.Response, error) {
	if form.PesoBruto.Sign() <= 0 {
		return nil, web.Invalid("peso_bruto", "El peso bruto debe ser mayor que 0."), nil
	}
	if form.TrasladoEn.Before(date.Of(models.Ahora())) {
		return nil, web.Invalid("traslado_en", "El traslado no puede empezar antes de hoy."), nil
	}
	if form.PartidaUbigeo == form.LlegadaUbigeo && strings.EqualFold(strings.TrimSpace(form.PartidaDireccion), strings.TrimSpace(form.LlegadaDireccion)) {
		return nil, web.Invalid("llegada_direccion", "El punto de llegada debe ser distinto del de partida."), nil
	}

	*g = models.Guia{
		ID: g.ID, SucursalID: origen.ID, UserID: g.UserID, Estado: models.GuiaBorrador, CreatedAt: g.CreatedAt,
		TrasladoEn: *form.TrasladoEn, Motivo: form.Motivo, Modalidad: form.Modalidad,
		PesoBruto: form.PesoBruto.Round(3), PesoUnidad: form.PesoUnidad, Bultos: form.Bultos,
		PartidaUbigeo: form.PartidaUbigeo, PartidaDireccion: strings.TrimSpace(form.PartidaDireccion),
		PartidaCodigo: activos.Limpio(form.PartidaCodigo),
		LlegadaUbigeo: form.LlegadaUbigeo, LlegadaDireccion: strings.TrimSpace(form.LlegadaDireccion),
		LlegadaCodigo: activos.Limpio(form.LlegadaCodigo),
		ProveedorID:   form.ProveedorID, Observaciones: activos.Limpio(form.Observaciones),
	}
	if form.Motivo == models.MotivoOtros {
		g.MotivoDescripcion = activos.Limpio(form.MotivoDescripcion)
	}
	if form.Modalidad == models.TransportePublico {
		g.TransportistaRUC = activos.Limpio(form.TransportistaRUC)
		g.TransportistaNombre = mayusculas(form.TransportistaNombre)
		g.TransportistaMTC = mayusculas(form.TransportistaMTC)
	} else {
		g.ConductorDoc = activos.Limpio(form.ConductorDoc)
		g.ConductorNombres = mayusculas(form.ConductorNombres)
		g.ConductorApellidos = mayusculas(form.ConductorApellidos)
		g.ConductorLicencia = mayusculas(form.ConductorLicencia)
		placa := strings.ToUpper(strings.ReplaceAll(*form.VehiculoPlaca, "-", ""))
		g.VehiculoPlaca = &placa
	}

	if fail, err := destinatario(ctx, form, origen, g); fail != nil || err != nil {
		return nil, fail, err
	}
	if fail, err := relacionado(ctx, form, g); fail != nil || err != nil {
		return nil, fail, err
	}
	if fail := catalogo.Proveedores.Revisar(ctx, origen.ID, form.ProveedorID, "proveedor_id"); fail != nil {
		return nil, fail, nil
	}

	items, fail, err := bienes(ctx, form.Items, origen.ID)
	if fail != nil || err != nil {
		return nil, fail, err
	}
	if form.MoverStock && g.Motivo == models.MotivoTrasladoPropio {
		for i, item := range items {
			if item.InsumoID == nil {
				return nil, web.Invalid(fmt.Sprintf("items.%d.insumo_id", i), "Para mover el stock, todos los bienes deben ser insumos."), nil
			}
		}
		g.MoverStock = true
	}

	return items, nil, nil
}

// destinatario: en un traslado entre locales propios es la misma empresa y la llegada es la otra
// sucursal; en los demás motivos, quien se escribió.
func destinatario(ctx context.Context, form GuiaForm, origen models.Sucursal, g *models.Guia) (*web.Response, error) {
	if form.Motivo != models.MotivoTrasladoPropio {
		tipo, num := *form.DestinatarioTipoDoc, strings.TrimSpace(*form.DestinatarioNumDoc)
		if !documentos[tipo].MatchString(num) {
			return web.Invalid("destinatario_num_doc", "El número de documento del destinatario no es válido."), nil
		}
		g.DestinatarioTipoDoc, g.DestinatarioNumDoc = tipo, num
		g.DestinatarioNombre = strings.ToUpper(strings.TrimSpace(*form.DestinatarioNombre))
		return nil, nil
	}

	if *form.DestinoSucursalID == origen.ID {
		return web.Invalid("destino_sucursal_id", "Elige otra sucursal: la guía sale de esta."), nil
	}
	emisor, err := comprobantes.EmisorActual(ctx)
	if err != nil || emisor == nil {
		return web.Invalid("motivo", "Primero configura los datos de la empresa (Configuración › Facturación)."), err
	}
	g.DestinoSucursalID = form.DestinoSucursalID
	g.DestinatarioTipoDoc, g.DestinatarioNumDoc, g.DestinatarioNombre = sunat.DocRUC, emisor.RUC, emisor.RazonSocial

	return nil, nil
}

// relacionado toma el documento de la compra elegida (factura o boleta del proveedor) o el escrito;
// sin RUC escrito, es uno emitido por la empresa.
func relacionado(ctx context.Context, form GuiaForm, g *models.Guia) (*web.Response, error) {
	if form.CompraID != nil {
		compra, err := model.Query[models.Compra]().WhereEq("id", *form.CompraID).With("proveedor").First(ctx)
		if err != nil {
			return nil, err
		}
		tipo := map[string]string{"factura": "01", "boleta": "03"}[compra.TipoDoc]
		if tipo == "" || compra.Numero == nil || compra.Proveedor == nil || compra.Proveedor.NumDoc == nil ||
			compra.Proveedor.TipoDoc != "ruc" {
			return web.Invalid("compra_id", "Esa compra no tiene una factura o boleta de un proveedor con RUC."), nil
		}
		g.CompraID = &compra.ID
		g.DocTipo, g.DocNumero, g.DocRUC = &tipo, mayusculas(compra.Numero), compra.Proveedor.NumDoc
		return nil, nil
	}
	if form.DocTipo == nil || *form.DocTipo == "" {
		return nil, nil
	}

	ruc := activos.Limpio(form.DocRUC)
	if ruc == nil {
		emisor, err := comprobantes.EmisorActual(ctx)
		if err != nil || emisor == nil {
			return web.Invalid("doc_ruc", "Escribe el RUC de quien emitió el documento."), err
		}
		ruc = &emisor.RUC
	}
	g.DocTipo, g.DocNumero, g.DocRUC = form.DocTipo, mayusculas(form.DocNumero), ruc

	return nil, nil
}

// bienes arma los ítems: un insumo, asignado a la sucursal de origen, lleva su nombre y su unidad
// traducida a SUNAT.
func bienes(ctx context.Context, items []ItemForm, origenID int64) ([]models.GuiaItem, *web.Response, error) {
	ids := []int64{}
	for _, item := range items {
		if item.InsumoID != nil {
			ids = append(ids, *item.InsumoID)
		}
	}
	asignados, err := catalogo.Insumos.Asignados(ctx, origenID, ids)
	if err != nil {
		return nil, nil, err
	}

	lista := make([]models.GuiaItem, len(items))
	for i, item := range items {
		if item.Cantidad.Sign() <= 0 {
			return nil, web.Invalid(fmt.Sprintf("items.%d.cantidad", i), "La cantidad debe ser mayor que 0."), nil
		}
		linea := models.GuiaItem{InsumoID: item.InsumoID, Cantidad: item.Cantidad.Round(3), Unidad: "NIU"}
		if item.Unidad != nil {
			linea.Unidad = *item.Unidad
		}
		if item.InsumoID == nil {
			linea.Descripcion = strings.TrimSpace(*item.Descripcion)
			lista[i] = linea
			continue
		}

		if !asignados[*item.InsumoID] {
			return nil, web.Invalid(fmt.Sprintf("items.%d.insumo_id", i), catalogo.Insumos.NoAsignado()), nil
		}
		insumo, err := model.Query[models.Insumo]().WhereEq("id", *item.InsumoID).First(ctx)
		if err != nil {
			return nil, nil, err
		}
		codigo := fmt.Sprintf("I%d", insumo.ID)
		linea.Codigo, linea.Descripcion = &codigo, insumo.Nombre
		if unidad, ok := models.UnidadSunat[insumo.Unidad]; ok {
			linea.Unidad = unidad
		}
		lista[i] = linea
	}

	return lista, nil, nil
}

func mayusculas(s *string) *string {
	if t := activos.Limpio(s); t != nil {
		u := strings.ToUpper(*t)
		return &u
	}

	return nil
}

// Guardar valida el formulario y guarda la guía como borrador con sus bienes (los de antes se
// reemplazan); lo comparten crear y editar, por la web y la API.
func Guardar(r *web.Request, origen models.Sucursal, g *models.Guia) *web.Response {
	form, err := r.Validate[GuiaForm]()
	if err != nil {
		return web.Fail(err)
	}

	items, fail, err := Preparar(r, form, origen, g)
	if err != nil {
		return web.Fail(err)
	}
	if fail != nil {
		return fail
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if g.ID == 0 {
			if err := model.Create(ctx, g); err != nil {
				return err
			}
		} else {
			if err := model.Save(ctx, g); err != nil {
				return err
			}
			if _, err := model.Query[models.GuiaItem]().WhereEq("guia_id", g.ID).Delete(ctx); err != nil {
				return err
			}
		}
		for i := range items {
			items[i].GuiaID = g.ID
			if err := model.Create(ctx, &items[i]); err != nil {
				return err
			}
		}
		g.Items = items

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Crear lo comparten la web y la API: un borrador en la sucursal de la ruta.
func Crear(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.create")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return models.Guia{}, fail
	}

	g := models.Guia{UserID: models.CurrentUser(r).ID}

	return g, Guardar(r, sucursal, &g)
}

// Editar cambia un borrador; una guía ya emitida no se toca.
func Editar(r *web.Request) (models.Guia, *web.Response) {
	g, fail := Borrador(r)
	if fail != nil {
		return g, fail
	}

	origen, err := model.Query[models.Sucursal]().WhereEq("id", g.SucursalID).First(r)
	if err != nil {
		return g, web.Fail(err)
	}

	return g, Guardar(r, origen, &g)
}

// Eliminar borra un borrador.
func Eliminar(r *web.Request) (models.Guia, *web.Response) {
	g, fail := Borrador(r)
	if fail != nil {
		return g, fail
	}

	if err := model.Delete(r, &g); err != nil {
		return g, web.Fail(err)
	}

	return g, nil
}

// Borrador trae la guía de la ruta si aún es un borrador de una sucursal del usuario.
func Borrador(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.create")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := DelOrigen(r)
	if fail != nil {
		return g, fail
	}
	if g.Estado != models.GuiaBorrador {
		return g, web.Invalid("guia", "La guía "+g.Documento()+" ya se emitió: no se puede cambiar.")
	}

	return g, nil
}

// DelUsuario trae la guía de la ruta si sale de una sucursal del usuario o llega a una de ellas; si
// no, 404.
func DelUsuario(r *web.Request) (models.Guia, *web.Response) {
	g, err := model.FromRoute[models.Guia](r, "guia")
	if err != nil {
		return g, web.Fail(err)
	}
	user := models.CurrentUser(r)
	llega := g.DestinoSucursalID != nil && g.Estado != models.GuiaBorrador && user.EnSucursal(*g.DestinoSucursalID)
	if !user.EnSucursal(g.SucursalID) && !llega {
		return g, web.Abort(http.StatusNotFound)
	}

	return g, nil
}

// DelOrigen trae la guía de la ruta si sale de una sucursal del usuario: solo ahí se edita, se
// emite o se anula.
func DelOrigen(r *web.Request) (models.Guia, *web.Response) {
	g, fail := DelUsuario(r)
	if fail != nil {
		return g, fail
	}
	if !models.CurrentUser(r).EnSucursal(g.SucursalID) {
		return g, web.Abort(http.StatusNotFound)
	}

	return g, nil
}

const dia = "2006-01-02"

type Filtros struct {
	Desde  string `json:"desde"`
	Hasta  string `json:"hasta"`
	Motivo string `json:"motivo"`
	Estado string `json:"estado"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
		rule.Field(&f.Motivo, reglas.Opcion(motivos()...)),
		rule.Field(&f.Estado, reglas.Opcion(models.GuiaBorrador, models.GuiaPendiente, models.GuiaEnviando,
			models.GuiaEnviada, models.GuiaAceptada, models.GuiaObservada, models.GuiaRechazada, models.GuiaError,
			models.GuiaAnulada)),
	)
}

// Buscar trae las guías que salen de la sucursal y las que llegan a ella (ya emitidas), por fecha
// de traslado, motivo y estado.
func Buscar(r *web.Request, sucursalID int64) (Filtros, []models.Guia, *web.Response) {
	var filtros Filtros
	if err := r.QueryInto(&filtros); err != nil {
		return filtros, nil, web.Fail(err)
	}

	consulta := model.Query[models.Guia]().
		WhereRaw("(sucursal_id = ? or (destino_sucursal_id = ? and estado <> ?))", sucursalID, sucursalID, models.GuiaBorrador).
		With("items", "sucursal", "destino_sucursal", "user", "recibida_por").
		OrderByDesc("id").Limit(500)
	if filtros.Desde != "" {
		consulta = consulta.WhereGe("traslado_en", filtros.Desde)
	}
	if filtros.Hasta != "" {
		consulta = consulta.WhereLe("traslado_en", filtros.Hasta)
	}
	if filtros.Motivo != "" {
		consulta = consulta.WhereEq("motivo", filtros.Motivo)
	}
	if filtros.Estado != "" {
		consulta = consulta.WhereEq("estado", filtros.Estado)
	}

	guias, err := consulta.Get(r)
	if err != nil {
		return filtros, nil, web.Fail(err)
	}

	return filtros, guias, nil
}

// Listado autoriza y trae las guías de la sucursal de la ruta; lo comparten la web y la API.
func Listado(r *web.Request) (models.Sucursal, Filtros, []models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.list")); err != nil {
		return models.Sucursal{}, Filtros{}, nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, Filtros{}, nil, fail
	}

	filtros, guias, fail := Buscar(r, sucursal.ID)

	return sucursal, filtros, guias, fail
}

// Detalle trae la guía de la ruta con sus bienes; lo usa la API.
func Detalle(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.list")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := DelUsuario(r)
	if fail != nil {
		return g, fail
	}
	if err := model.Load(r, &g, "items", "sucursal", "destino_sucursal", "user", "recibida_por"); err != nil {
		return g, web.Fail(err)
	}

	return g, nil
}

// Index lleva a las guías de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("guia.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "guias.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, filtros, guias, fail := Listado(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales  []models.Sucursal
		destinos    []models.Sucursal
		emisor      *models.Emisor
		proveedores []models.Proveedor
		compras     []models.Compra
		insumos     []models.Insumo
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			destinos, err = model.Query[models.Sucursal]().WhereEq("activo", true).WhereNe("id", sucursal.ID).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereIn("id", catalogo.Proveedores.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			compras, err = model.Query[models.Compra]().WhereEq("sucursal_id", sucursal.ID).WhereEq("estado", models.CompraRegistrada).
				WhereIn("tipo_doc", []any{"factura", "boleta"}).WhereNotNull("numero").With("proveedor").
				OrderByDesc("id").Limit(100).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereIn("id", catalogo.Insumos.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Guias/Index", inertia.Props{
		"sucursal":    sucursal,
		"sucursales":  sucursales,
		"guias":       guias,
		"filtros":     filtros,
		"destinos":    destinos,
		"empresa":     empresaDe(emisor),
		"proveedores": proveedores,
		"compras":     compras,
		"insumos":     insumos,
		"motivos":     models.MotivosTraslado,
		"unidades":    models.UnidadesGuia,
		"hoy":         date.Of(models.Ahora()),
	})
}

// Empresa es lo que la página necesita saber del emisor: quién es y si ya puede emitir guías.
type Empresa struct {
	RUC         string `json:"ruc"`
	RazonSocial string `json:"razon_social"`
	Entorno     string `json:"entorno"`
	Lista       bool   `json:"lista"`
}

func empresaDe(e *models.Emisor) *Empresa {
	if e == nil {
		return nil
	}

	return &Empresa{RUC: e.RUC, RazonSocial: e.RazonSocial, Entorno: e.Entorno, Lista: e.ListoGRE()}
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Guía guardada como borrador")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Editar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Borrador actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Borrador eliminado")

	return web.Back()
}

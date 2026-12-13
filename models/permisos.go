package models

import "slices"

// Una pantalla del sistema y las acciones que admite. El permiso guardado es "clave.accion"
// (por ejemplo "mesa.edit").
type Pantalla struct {
	Clave    string   `json:"clave"`
	Nombre   string   `json:"nombre"`
	Modulo   string   `json:"modulo"`
	Acciones []string `json:"acciones"`
}

// Catálogo es la fuente de verdad de los permisos: el seeder crea estos y solo estos,
// y la pantalla de Accesos dibuja su matriz con él. Cada pantalla declara solo las
// acciones que tienen sentido en ella; las demás no existen, no es que estén prohibidas.
// El módulo es el mismo grupo del menú.
var Catalogo = []Pantalla{
	{"pedido", "Salón (POS)", "Ventas", []string{"list", "create", "cuenta", "cobrar"}},
	{"caja", "Caja", "Ventas", []string{"list", "abrir", "cerrar", "movimiento"}},
	{"venta", "Historial de ventas", "Ventas", []string{"list"}},
	{"comprobante", "Comprobantes", "Ventas", []string{"list", "enviar", "nota"}},
	{"cocina", "Cocina (KDS)", "Ventas", []string{"list", "preparar"}},
	{"cliente", "Clientes", "Ventas", []string{"list", "create", "edit", "delete"}},
	{"reserva", "Reservas", "Ventas", []string{"list", "create", "edit", "delete", "estado"}},
	{"reservacategoria", "Categorías de reserva", "Ventas", []string{"create", "edit", "delete"}},

	{"producto", "Productos", "Carta", []string{"list", "create", "edit", "delete", "copiar"}},
	{"categoria", "Categorías", "Carta", []string{"create", "edit", "delete"}},
	{"modificador", "Modificadores", "Carta", []string{"list", "create", "edit", "delete"}},
	{"estacion", "Estaciones", "Carta", []string{"list", "create", "edit", "delete"}},
	{"foodcost", "Costo por plato", "Carta", []string{"list", "edit"}},
	{"cartaqr", "Carta QR", "Carta", []string{"list", "edit"}},

	{"insumo", "Insumos", "Inventario", []string{"list", "create", "edit", "delete"}},
	{"stock", "Stock, lotes y kardex", "Inventario", []string{"list", "movimiento"}},
	{"toma", "Tomas de inventario", "Inventario", []string{"list", "create", "contar", "cerrar", "anular"}},
	{"activo", "Activos fijos", "Inventario", []string{"list", "create", "edit", "delete", "trasladar", "baja"}},
	{"mantenimiento", "Mantenimiento", "Inventario", []string{"list", "create", "edit", "delete", "registrar"}},
	{"requerimiento", "Requerimientos", "Inventario", []string{"list", "create", "revisar", "aprobar", "atender"}},
	{"guia", "Guías de remisión", "Inventario", []string{"list", "create", "emitir", "anular", "recibir"}},
	{"traslado", "Traslados entre sucursales", "Inventario", []string{"list", "create", "recibir", "anular"}},
	{"produccion", "Producción y preparados", "Inventario", []string{"list", "create", "edit"}},
	{"merma", "Mermas", "Inventario", []string{"list", "create"}},

	{"proveedor", "Proveedores", "Compras", []string{"list", "create", "edit", "delete"}},
	{"compra", "Compras", "Compras", []string{"list", "create", "pagar", "anular"}},
	{"ordencompra", "Órdenes de compra", "Compras", []string{"list", "create", "edit", "delete", "aprobar", "recibir", "anular"}},
	{"gasto", "Gastos", "Compras", []string{"list", "create", "anular"}},

	{"porpagar", "Cuentas por pagar", "Tesorería", []string{"list"}},
	{"porcobrar", "Cuentas por cobrar", "Tesorería", []string{"list", "cobrar", "anular"}},
	{"cuenta", "Bancos y medios de cobro", "Tesorería", []string{"list", "create", "edit", "delete", "movimiento"}},
	{"flujo", "Flujo de caja", "Tesorería", []string{"list"}},

	{"reparto", "Pedidos delivery", "Delivery", []string{"list", "estado"}},
	{"zona", "Zonas de reparto", "Delivery", []string{"list", "create", "edit", "delete"}},

	{"empleado", "Empleados", "Personal", []string{"list", "create", "edit", "delete"}},
	{"asistencia", "Asistencia", "Personal", []string{"list", "marcar"}},
	{"planilla", "Pagos al personal", "Personal", []string{"list", "pagar", "anular"}},
	{"turno", "Turnos y horario", "Personal", []string{"list", "create", "edit", "delete", "asignar"}},

	{"auditoria", "Checklists", "Calidad", []string{"list", "registrar"}},
	{"checklist", "Plantillas de checklist", "Calidad", []string{"list", "create", "edit", "delete"}},
	{"encuesta", "Encuestas de clientes", "Calidad", []string{"list"}},

	{"promocion", "Promociones", "Marketing", []string{"list", "create", "edit", "delete"}},
	{"cupon", "Cupones", "Marketing", []string{"list", "create", "edit", "delete"}},
	{"puntos", "Puntos de clientes", "Marketing", []string{"list", "config", "movimiento"}},

	{"cadena", "Panel de la cadena", "Reportes", []string{"list"}},
	{"reporte", "Reportes", "Reportes", []string{"list"}},
	{"meta", "Metas de venta", "Reportes", []string{"list", "create", "edit", "delete"}},

	{"ple", "Libros electrónicos", "Contabilidad", []string{"export"}},

	{"sucursal", "Sucursales", "Configuración", []string{"list", "create", "edit", "delete"}},
	{"mesa", "Mesas", "Configuración", []string{"list", "create", "edit", "delete", "estado"}},
	{"area", "Áreas", "Configuración", []string{"create", "edit", "delete"}},
	{"facturacion", "Facturación", "Configuración", []string{"config"}},
	{"user", "Usuarios", "Configuración", []string{"list", "create", "edit", "delete"}},
	{"role", "Roles", "Configuración", []string{"list", "create", "edit", "delete"}},
	{"acceso", "Accesos", "Configuración", []string{"list", "edit"}},
	{"bitacora", "Bitácora", "Configuración", []string{"list"}},
}

// Cómo se nombra cada acción en pantalla, en el orden en que se leen las columnas.
var Acciones = []struct {
	Clave  string `json:"clave"`
	Nombre string `json:"nombre"`
}{
	{"list", "Ver"},
	{"create", "Crear"},
	{"edit", "Editar"},
	{"delete", "Eliminar"},
	{"estado", "Cambiar estado"},
	{"cuenta", "Pre-cuenta"},
	{"cobrar", "Cobrar"},
	{"abrir", "Abrir"},
	{"cerrar", "Cerrar"},
	{"movimiento", "Movimientos"},
	{"enviar", "Enviar a SUNAT"},
	{"nota", "Notas"},
	{"config", "Configurar"},
	{"preparar", "Preparar"},
	{"revisar", "Revisar"},
	{"aprobar", "Aprobar"},
	{"atender", "Atender"},
	{"trasladar", "Trasladar"},
	{"baja", "Dar de baja"},
	{"pagar", "Pagar"},
	{"anular", "Anular"},
	{"marcar", "Marcar"},
	{"contar", "Contar"},
	{"registrar", "Registrar"},
	{"export", "Exportar"},
	{"emitir", "Emitir"},
	{"recibir", "Recibir"},
	{"copiar", "Copiar carta"},
	{"asignar", "Asignar"},
}

func Permisos() []string {
	var nombres []string
	for _, p := range Catalogo {
		for _, a := range p.Acciones {
			nombres = append(nombres, p.Clave+"."+a)
		}
	}

	return nombres
}

func PermisoValido(nombre string) bool {
	return slices.Contains(Permisos(), nombre)
}

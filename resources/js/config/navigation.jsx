import {
    Activity,
    Armchair,
    ArrowLeftRight,
    ArrowRightLeft,
    Banknote,
    Bike,
    BarChart3,
    BookOpen,
    BookOpenCheck,
    BadgeCheck,
    CalendarClock,
    CalendarDays,
    CalendarRange,
    Boxes,
    Building2,
    Calculator,
    ChefHat,
    ClipboardCheck,
    ClipboardList,
    Contact,
    ConciergeBell,
    CookingPot,
    FileMinus,
    FileSpreadsheet,
    Fingerprint,
    FileText,
    FileStack,
    History,
    Flame,
    Gift,
    HandCoins,
    Handshake,
    IdCard,
    IdCardLanyard,
    KeyRound,
    Landmark,
    LayoutDashboard,
    ListChecks,
    ListTodo,
    MapPinned,
    Megaphone,
    Network,
    Package,
    PackageX,
    PiggyBank,
    QrCode,
    Receipt,
    ScrollText,
    ShieldCheck,
    ShoppingBag,
    ShoppingCart,
    SlidersHorizontal,
    Soup,
    Star,
    Tag,
    Target,
    TrendingUp,
    Ticket,
    Truck,
    Route,
    UserRound,
    Users,
    Vault,
    Wallet,
    Warehouse,
    Wrench,
} from 'lucide-react';

/**
 * Los módulos y sus vistas. `permiso` oculta la vista a quien no lo tiene; `coincide`
 * dice qué URLs son de la vista cuando no basta con empezar por `to`
 * (por ejemplo, el plano de mesas vive en /sucursales/{id}/mesas).
 */
export const navigation = [
    {
        label: 'Dashboard',
        icon: LayoutDashboard,
        sys: 'brand',
        children: [
            { label: 'General', icon: LayoutDashboard, to: '/dashboard', coincide: /^\/dashboard$/ },
            { label: 'Ventas', icon: TrendingUp, to: '/dashboard/ventas', permiso: 'reporte.list' },
            { label: 'Finanzas', icon: Wallet, to: '/dashboard/finanzas', permiso: 'reporte.list' },
            { label: 'Equipo', icon: Users, to: '/dashboard/equipo', permiso: 'reporte.list' },
            { label: 'En vivo', icon: Activity, to: '/dashboard/en-vivo', permiso: 'reporte.list' },
        ],
    },
    {
        label: 'Ventas',
        sys: 'ventas',
        icon: ShoppingBag,
        children: [
            {
                label: 'Salón (POS)',
                icon: ConciergeBell,
                to: '/pos',
                permiso: 'pedido.list',
                coincide: /^\/pos$|^\/sucursales\/\d+\/pedidos$|^\/pedidos\//,
            },
            {
                label: 'Para llevar / Delivery',
                icon: ShoppingBag,
                to: '/llevar',
                permiso: 'pedido.list',
                coincide: /^\/llevar$|^\/sucursales\/\d+\/llevar$/,
            },
            {
                label: 'Caja',
                icon: Wallet,
                to: '/caja',
                permiso: 'caja.list',
                coincide: /^\/caja$|^\/sucursales\/\d+\/caja$/,
            },
            {
                label: 'Cierres de caja',
                icon: Vault,
                to: '/cierres-caja',
                permiso: 'caja.list',
                coincide: /^\/cierres-caja$|^\/sucursales\/\d+\/cierres-caja$/,
            },
            {
                label: 'Cocina (KDS)',
                icon: CookingPot,
                to: '/cocina',
                permiso: 'cocina.list',
                coincide: /^\/cocina$|^\/sucursales\/\d+\/cocina$/,
            },
            {
                label: 'Historial de ventas',
                icon: History,
                to: '/ventas',
                permiso: 'venta.list',
                coincide: /^\/ventas$|^\/sucursales\/\d+\/ventas$/,
            },
            { label: 'Clientes', icon: UserRound, to: '/clientes', permiso: 'cliente.list' },
            {
                label: 'Reservas',
                icon: CalendarDays,
                to: '/reservas',
                permiso: 'reserva.list',
                coincide: /^\/reservas$|^\/sucursales\/\d+\/reservas$/,
            },
            {
                label: 'Comprobantes',
                icon: FileText,
                to: '/comprobantes',
                permiso: 'comprobante.list',
                coincide: /^\/comprobantes$|^\/sucursales\/\d+\/comprobantes$/,
            },
            {
                label: 'Notas de crédito/débito',
                icon: FileMinus,
                to: '/notas',
                permiso: 'comprobante.list',
                coincide: /^\/notas$|^\/sucursales\/\d+\/notas$/,
            },
        ],
    },
    {
        label: 'Delivery',
        sys: 'ventas',
        icon: Bike,
        children: [
            {
                label: 'Pedidos en reparto',
                icon: Bike,
                to: '/delivery',
                permiso: 'reparto.list',
                coincide: /^\/delivery$|^\/sucursales\/\d+\/delivery$/,
            },
            {
                label: 'Zonas de reparto',
                icon: MapPinned,
                to: '/zonas',
                permiso: 'zona.list',
                coincide: /^\/zonas$|^\/sucursales\/\d+\/zonas$/,
            },
        ],
    },
    {
        label: 'Marketing',
        sys: 'catalogo',
        icon: Megaphone,
        children: [
            { label: 'Promociones', icon: Tag, to: '/promociones', permiso: 'promocion.list' },
            { label: 'Cupones', icon: Ticket, to: '/cupones', permiso: 'cupon.list' },
            { label: 'Puntos de clientes', icon: Gift, to: '/puntos', permiso: 'puntos.list' },
        ],
    },
    {
        label: 'Carta',
        sys: 'catalogo',
        icon: BookOpen,
        children: [
            {
                label: 'Productos',
                icon: ChefHat,
                to: '/productos',
                permiso: 'producto.list',
                coincide: /^\/productos$|^\/sucursales\/\d+\/productos$/,
            },
            {
                label: 'Estaciones',
                icon: Flame,
                to: '/estaciones',
                permiso: 'estacion.list',
                coincide: /^\/estaciones$|^\/sucursales\/\d+\/estaciones$/,
            },
            {
                label: 'Costo por plato',
                icon: Calculator,
                to: '/costo-por-plato',
                permiso: 'foodcost.list',
                coincide: /^\/costo-por-plato$|^\/sucursales\/\d+\/costo-por-plato$/,
            },
            {
                label: 'Carta QR',
                icon: QrCode,
                to: '/carta-qr',
                permiso: 'cartaqr.list',
                coincide: /^\/carta-qr$|^\/sucursales\/\d+\/carta-qr$/,
            },
        ],
    },
    {
        label: 'Inventario',
        icon: Boxes,
        sys: 'inventario',
        children: [
            { label: 'Insumos', icon: Package, to: '/insumos', permiso: 'insumo.list' },
            {
                label: 'Activos fijos',
                icon: Armchair,
                to: '/activos',
                permiso: 'activo.list',
                coincide: /^\/activos$|^\/sucursales\/\d+\/activos$/,
            },
            {
                label: 'Mantenimiento',
                icon: Wrench,
                to: '/mantenimiento',
                permiso: 'mantenimiento.list',
                coincide: /^\/mantenimiento$|^\/sucursales\/\d+\/mantenimiento$/,
            },
            {
                label: 'Requerimientos',
                icon: ClipboardCheck,
                to: '/requerimientos',
                permiso: 'requerimiento.list',
                coincide: /^\/requerimientos$|^\/sucursales\/\d+\/requerimientos$/,
            },
            {
                label: 'Stock',
                icon: Warehouse,
                to: '/stock',
                permiso: 'stock.list',
                coincide: /^\/stock$|^\/sucursales\/\d+\/stock$/,
            },
            {
                label: 'Lotes y vencimientos',
                icon: CalendarClock,
                to: '/lotes',
                permiso: 'stock.list',
                coincide: /^\/lotes$|^\/sucursales\/\d+\/lotes$/,
            },
            {
                label: 'Mermas',
                icon: PackageX,
                to: '/mermas',
                permiso: 'merma.list',
                coincide: /^\/mermas$|^\/sucursales\/\d+\/mermas$/,
            },
            {
                label: 'Kardex',
                icon: ScrollText,
                to: '/kardex',
                permiso: 'stock.list',
                coincide: /^\/kardex$|^\/sucursales\/\d+\/kardex$/,
            },
            {
                label: 'Tomas de inventario',
                icon: ClipboardList,
                to: '/tomas-inventario',
                permiso: 'toma.list',
                coincide: /^\/tomas-inventario(\/\d+)?$|^\/sucursales\/\d+\/tomas-inventario$/,
            },
            {
                label: 'Traslados',
                icon: ArrowRightLeft,
                to: '/traslados',
                permiso: 'traslado.list',
                coincide: /^\/traslados$|^\/sucursales\/\d+\/traslados$/,
            },
            {
                label: 'Producción',
                icon: Soup,
                to: '/produccion',
                permiso: 'produccion.list',
                coincide: /^\/produccion$|^\/sucursales\/\d+\/produccion$/,
            },
            {
                label: 'Guías de remisión',
                icon: Route,
                to: '/guias',
                permiso: 'guia.list',
                coincide: /^\/guias$|^\/sucursales\/\d+\/guias$/,
            },
        ],
    },
    {
        label: 'Compras',
        icon: Truck,
        sys: 'compras',
        children: [
            { label: 'Proveedores', icon: Contact, to: '/proveedores', permiso: 'proveedor.list' },
            {
                label: 'Compras',
                icon: ShoppingCart,
                to: '/compras',
                permiso: 'compra.list',
                coincide: /^\/compras$|^\/sucursales\/\d+\/compras$/,
            },
            { label: 'Órdenes de compra', icon: FileStack, to: '/ordenes-compra', permiso: 'ordencompra.list' },
            {
                label: 'Gastos',
                icon: HandCoins,
                to: '/gastos',
                permiso: 'gasto.list',
                coincide: /^\/gastos$|^\/sucursales\/\d+\/gastos$/,
            },
        ],
    },
    {
        label: 'Tesorería',
        icon: Landmark,
        sys: 'tesoreria',
        children: [
            { label: 'Cuentas por pagar', icon: CalendarClock, to: '/cuentas-por-pagar', permiso: 'porpagar.list' },
            { label: 'Cuentas por cobrar', icon: Handshake, to: '/cuentas-por-cobrar', permiso: 'porcobrar.list' },
            { label: 'Bancos', icon: PiggyBank, to: '/bancos', permiso: 'cuenta.list' },
            { label: 'Flujo de caja', icon: ArrowLeftRight, to: '/flujo', permiso: 'flujo.list' },
        ],
    },
    {
        label: 'Personal',
        icon: IdCardLanyard,
        sys: 'brand',
        children: [
            {
                label: 'Empleados',
                icon: Users,
                to: '/empleados',
                permiso: 'empleado.list',
                coincide: /^\/empleados$|^\/sucursales\/\d+\/empleados$/,
            },
            {
                label: 'Asistencia',
                icon: Fingerprint,
                to: '/asistencia',
                permiso: 'asistencia.list',
                coincide: /^\/asistencia$|^\/sucursales\/\d+\/asistencia$/,
            },
            {
                label: 'Pagos al personal',
                icon: Banknote,
                to: '/planilla',
                permiso: 'planilla.list',
                coincide: /^\/planilla$|^\/sucursales\/\d+\/planilla$/,
            },
            {
                label: 'Turnos y horario',
                icon: CalendarRange,
                to: '/turnos',
                permiso: 'turno.list',
                coincide: /^\/turnos$|^\/sucursales\/\d+\/turnos$/,
            },
        ],
    },
    {
        label: 'Calidad',
        icon: BadgeCheck,
        sys: 'gestion',
        children: [
            {
                label: 'Checklists',
                icon: ListChecks,
                to: '/auditorias',
                permiso: 'auditoria.list',
                coincide: /^\/auditorias$|^\/sucursales\/\d+\/auditorias$/,
            },
            { label: 'Plantillas de checklist', icon: ListTodo, to: '/checklists', permiso: 'checklist.list' },
            {
                label: 'Encuestas',
                icon: Star,
                to: '/encuestas',
                permiso: 'encuesta.list',
                coincide: /^\/encuestas$|^\/sucursales\/\d+\/encuestas$/,
            },
        ],
    },
    {
        label: 'Reportes',
        icon: BarChart3,
        sys: 'reportes',
        children: [
            { label: 'Panel de la cadena', icon: Network, to: '/cadena', permiso: 'cadena.list' },
            {
                label: 'Ventas y resultados',
                icon: TrendingUp,
                to: '/reportes',
                permiso: 'reporte.list',
                coincide: /^\/reportes$|^\/sucursales\/\d+\/reportes$/,
            },
            {
                label: 'Metas de venta',
                icon: Target,
                to: '/metas',
                permiso: 'meta.list',
                coincide: /^\/metas$|^\/sucursales\/\d+\/metas$/,
            },
        ],
    },
    {
        label: 'Contabilidad',
        icon: BookOpenCheck,
        sys: 'reportes',
        children: [{ label: 'Libros electrónicos', icon: FileSpreadsheet, to: '/libros', permiso: 'ple.export' }],
    },
    {
        label: 'Configuración',
        sys: 'gestion',
        icon: SlidersHorizontal,
        children: [
            {
                label: 'Sucursales',
                icon: Building2,
                to: '/sucursales',
                permiso: 'sucursal.list',
                coincide: /^\/sucursales$/,
            },
            {
                label: 'Áreas y mesas',
                icon: Armchair,
                to: '/mesas',
                permiso: 'mesa.list',
                coincide: /^\/mesas$|^\/sucursales\/\d+\/mesas$/,
            },
            { label: 'Facturación', icon: Receipt, to: '/facturacion', permiso: 'facturacion.config' },
            { label: 'Usuarios', icon: Users, to: '/usuarios', permiso: 'user.list' },
            { label: 'Roles', icon: IdCard, to: '/roles', permiso: 'role.list' },
            { label: 'Accesos', icon: KeyRound, to: '/accesos', permiso: 'acceso.list' },
            { label: 'Bitácora', icon: ShieldCheck, to: '/bitacora', permiso: 'bitacora.list' },
        ],
    },
];

const vistas = new Map(navigation.flatMap((item) => item.children ?? [item]).map((item) => [item.to, item]));

/**
 * Una ruta es de la vista `to` si es la suya o cuelga de ella (p. ej. /productos/5),
 * salvo que la vista diga sus URLs con `coincide`.
 */
export const coincideRuta = (pathname, to) => {
    const coincide = vistas.get(to)?.coincide;
    return coincide ? coincide.test(pathname) : pathname === to || pathname.startsWith(`${to}/`);
};

const esDeLaVista = (pathname, item) => coincideRuta(pathname, item.to);

/**
 * Los módulos del menú, el Dashboard primero. Cada uno con sus vistas; un módulo sin hijos se
 * representa como una sola.
 */
export const navGroups = navigation
    .filter((item) => item.to !== '/dashboard')
    .map((item) => ({
        id: item.label,
        label: item.label,
        icon: item.icon,
        sys: item.sys,
        items: item.children ?? [{ label: item.label, icon: item.icon, to: item.to, permiso: item.permiso }],
    }));

/** Los módulos que le corresponde ver a una persona: solo las vistas que su rol permite. */
export const gruposPara = (user) => {
    const permisos = user?.permisos ?? [];
    return navGroups
        .map((group) => ({
            ...group,
            items: group.items.filter((item) => !item.permiso || permisos.includes(item.permiso)),
        }))
        .filter((group) => group.items.length > 0);
};

/** Busca el módulo y la vista a la que pertenece una ruta. */
export function resolverRuta(pathname) {
    for (const group of navGroups) {
        for (const item of group.items) {
            if (esDeLaVista(pathname, item)) return { group, item };
        }
    }
    return { group: null, item: null };
}

/** El color (data-sys) de la vista abierta. */
export const sistemaDeRuta = (pathname) => resolverRuta(pathname).group?.sys ?? 'brand';

/** La clave de pestaña de una ruta: la vista del menú a la que pertenece. */
export function claveDeRuta(pathname) {
    if (pathname === '/dashboard') return '/dashboard';
    return resolverRuta(pathname).item?.to ?? pathname;
}

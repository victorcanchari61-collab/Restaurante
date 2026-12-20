import { Link, router } from '@inertiajs/react';
import {
    Activity,
    AlertTriangle,
    BadgeDollarSign,
    CalendarClock,
    ChefHat,
    CircleCheckBig,
    Clock,
    Crown,
    Flame,
    HandCoins,
    PackageX,
    Percent,
    Receipt,
    ShoppingBag,
    TrendingUp,
    UserCheck,
    Users,
    UtensilsCrossed,
    Wallet,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import { cn } from '@/components/ui/cn';
import {
    Anillos,
    Area,
    Calor,
    Cascada,
    Cifra,
    Contador,
    Dona,
    Flujo,
    Medidor,
    Mosaico,
    PALETA,
    Panel,
    Piruletas,
    Podio,
    Radial,
    Ranking,
    soles,
} from '.';
import { Barritas, Calendario, Columnas, Esperando, Matriz, MetaMes, Pareto, Plano, Proporcion, Radar } from './mas';

type Num = string | number;
interface Fila {
    nombre: string;
    cantidad: number;
    monto: Num;
}
interface Dia {
    fecha: string;
    vendido: Num;
    pedidos: number;
}
interface Ventas {
    vendido: Num;
    pedidos: number;
    promedio: Num;
    comensales?: number;
    por_persona?: Num | null;
}

export interface Tablero {
    sucursal: string;
    rango: 'hoy' | '7d' | '30d';
    reporte: {
        desde: string;
        hasta: string;
        vendido: Num;
        pedidos: number;
        promedio: Num;
        descuentos: Num;
        propinas: Num;
        comprado: Num;
        gastado: Num;
        resultado: Num;
        por_dia: Dia[];
        productos: Fila[];
        meseros: Fila[];
        tipos: Fila[];
        metodos: Fila[];
        categorias: Fila[];
        horas: number[][];
    };
    ventas: Ventas;
    antes: Ventas;
    antes_dias: Dia[] | null;
    meta: { mes: string; monto: Num; vendido: Num } | null;
    ahora: {
        mesas: Record<string, number>;
        pedidos: Record<string, number>;
        cocina: Record<string, number>;
        plano: { numero: string; estado: string; area: string; capacidad: number }[] | null;
        abiertos: { id: number; tipo: string; mesa: string | null; total: Num; desde: string; platos: number }[] | null;
        personal: { activos: number; presentes: number; salieron: number };
        stock_bajo: { nombre: string; unidad: string; cantidad: Num; minimo: Num }[] | null;
        reservas: { nombre: string; hora: string; personas: number; estado: string }[] | null;
    };
}

const TIPOS: Record<string, string> = { mesa: 'Salón', llevar: 'Para llevar', delivery: 'Delivery' };
const DIAS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];
const RANGOS = [
    { clave: 'hoy', label: 'Hoy' },
    { clave: '7d', label: '7 días' },
    { clave: '30d', label: '30 días' },
] as const;

/** Las vistas del Dashboard aparte de la general, en el orden del menú. */
export const VISTAS: { clave: string; to: string; label: string; icono: LucideIcon }[] = [
    { clave: 'ventas', to: '/dashboard/ventas', label: 'Ventas', icono: TrendingUp },
    { clave: 'finanzas', to: '/dashboard/finanzas', label: 'Finanzas', icono: Wallet },
    { clave: 'equipo', to: '/dashboard/equipo', label: 'Equipo', icono: Users },
    { clave: 'en-vivo', to: '/dashboard/en-vivo', label: 'En vivo', icono: Activity },
];

const n = (v: Num | undefined | null) => Number(v ?? 0);
const filas = (f: Fila[]) => f.map((x) => ({ nombre: x.nombre, valor: n(x.monto), cantidad: x.cantidad }));
const fechaCorta = (f: string) => {
    const [, m, d] = f.split('-');
    return `${Number(d)}/${Number(m)}`;
};
const ico = 'h-4.5 w-4.5';

/** Pedidos por hora del día, sumando todos los días del periodo; solo las horas con movimiento. */
function porHora(horas: number[][]) {
    const total = Array.from({ length: 24 }, (_, h) => horas.reduce((s, d) => s + (d[h] ?? 0), 0));
    const con = total.map((v, h) => (v > 0 ? h : -1)).filter((h) => h >= 0);
    const desde = con.length ? Math.max(0, con[0] - 1) : 8;
    const hasta = con.length ? Math.min(23, con[con.length - 1] + 1) : 23;
    return total.slice(desde, hasta + 1).map((v, i) => ({ etiqueta: `${desde + i}h`, valor: v, extra: 'pedidos' }));
}

/** Pedidos por día de la semana en el periodo. */
const porDiaSemana = (horas: number[][]) =>
    DIAS.map((d, i) => ({ nombre: d, valor: (horas[i] ?? []).reduce((s, v) => s + v, 0) }));

/** Título de la vista con la sucursal, el periodo y el selector de rango. */
export function Encabezado({
    tablero,
    titulo,
    icono,
    children,
}: {
    tablero: Tablero;
    titulo: string;
    icono: ReactNode;
    children?: ReactNode;
}) {
    const [cargando, setCargando] = useState(false);
    const r = tablero.reporte;

    function elegirRango(rango: string) {
        router.get(
            window.location.pathname,
            { rango },
            {
                only: ['tablero'],
                preserveState: true,
                preserveScroll: true,
                replace: true,
                onStart: () => setCargando(true),
                onFinish: () => setCargando(false),
            },
        );
    }

    return (
        <div className="animate-subir mb-5 flex flex-wrap items-center gap-3">
            <span
                data-sys="brand"
                className="sys-gradient grid size-11 place-items-center rounded-xl text-white shadow-sm"
            >
                {icono}
            </span>
            <div className="mr-auto">
                <h1 className="font-display text-xl font-bold text-warm-900">{titulo}</h1>
                <p className="text-xs text-warm-500">
                    {tablero.sucursal} ·{' '}
                    {r.desde === r.hasta ? fechaCorta(r.desde) : `${fechaCorta(r.desde)} al ${fechaCorta(r.hasta)}`}
                </p>
            </div>
            {children}
            <div className={cn('flex rounded-xl bg-field p-1 transition', cargando && 'animate-pulse')}>
                {RANGOS.map((g) => (
                    <button
                        key={g.clave}
                        type="button"
                        onClick={() => elegirRango(g.clave)}
                        className={cn(
                            'cursor-pointer rounded-lg px-3 py-1.5 text-xs font-semibold transition',
                            tablero.rango === g.clave
                                ? 'bg-white text-primary-700 shadow-sm'
                                : 'text-warm-500 hover:text-warm-900',
                        )}
                    >
                        {g.label}
                    </button>
                ))}
            </div>
        </div>
    );
}

/** Lo que pide atención ahora: pedidos que esperan, stock bajo, reservas y personal. */
function Atencion({ tablero }: { tablero: Tablero }) {
    const a = tablero.ahora;
    const ahora = Date.now();
    const tardan = (a.abiertos ?? []).filter((p) => ahora - new Date(p.desde).getTime() > 25 * 60000).length;
    const items = [
        {
            icono: <Clock className="h-4 w-4" />,
            texto: 'Pedidos esperando +25 min',
            valor: tardan,
            malo: tardan > 0,
            to: '/dashboard/en-vivo',
        },
        {
            icono: <PackageX className="h-4 w-4" />,
            texto: 'Insumos con stock bajo',
            valor: a.stock_bajo?.length ?? 0,
            malo: (a.stock_bajo?.length ?? 0) > 0,
            to: '/stock',
        },
        {
            icono: <CalendarClock className="h-4 w-4" />,
            texto: 'Reservas para hoy',
            valor: a.reservas?.length ?? 0,
            malo: false,
            to: '/reservas',
        },
        {
            icono: <UserCheck className="h-4 w-4" />,
            texto: 'Personal trabajando',
            valor: `${a.personal.presentes}/${a.personal.activos}`,
            malo: false,
            to: '/asistencia',
        },
    ];
    return (
        <ul className="space-y-2">
            {items.map((it, i) => (
                <li key={it.texto} style={{ animationDelay: `${i * 70}ms` }} className="animate-subir">
                    <Link
                        href={it.to}
                        className={cn(
                            'flex items-center gap-3 rounded-xl border px-3 py-2.5 text-sm transition hover:-translate-y-0.5 hover:shadow-md',
                            it.malo ? 'border-red-200 bg-red-50' : 'border-slate-200 bg-white',
                        )}
                    >
                        <span
                            className={cn(
                                'grid size-8 place-items-center rounded-lg',
                                it.malo ? 'bg-red-500 text-white' : 'bg-field text-warm-500',
                            )}
                        >
                            {it.icono}
                        </span>
                        <span className={cn('flex-1', it.malo ? 'font-semibold text-red-700' : 'text-warm-900')}>
                            {it.texto}
                        </span>
                        <span
                            className={cn(
                                'font-display text-lg font-bold tabular-nums',
                                it.malo ? 'text-red-600' : 'text-warm-900',
                            )}
                        >
                            {it.valor}
                        </span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}

/* ================================================================== General */

export function General({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const v = tablero.ventas;
    const varios = r.por_dia.length > 1;
    const porDia = r.por_dia.map((d) => ({
        etiqueta: fechaCorta(d.fecha),
        valor: n(d.vendido),
        extra: `${d.pedidos} pedidos`,
    }));
    const antes = tablero.antes_dias?.map((d) => n(d.vendido));
    const horas = porHora(r.horas);
    const tipos = filas(r.tipos).map((t) => ({ ...t, nombre: TIPOS[t.nombre] ?? t.nombre }));

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra
                    titulo="Vendido"
                    valor={n(r.vendido)}
                    formato={soles}
                    antes={n(tablero.antes.vendido)}
                    serie={r.por_dia.map((d) => n(d.vendido))}
                    icono={<BadgeDollarSign className={ico} />}
                />
                <Cifra
                    titulo="Pedidos"
                    valor={r.pedidos}
                    antes={tablero.antes.pedidos}
                    serie={r.por_dia.map((d) => d.pedidos)}
                    icono={<Receipt className={ico} />}
                    color={PALETA[1]}
                    delay={80}
                />
                <Cifra
                    titulo="Ticket promedio"
                    valor={n(r.promedio)}
                    formato={soles}
                    antes={n(tablero.antes.promedio)}
                    icono={<ShoppingBag className={ico} />}
                    color={PALETA[3]}
                    delay={160}
                />
                <Cifra
                    titulo="Comensales"
                    valor={v.comensales ?? 0}
                    antes={tablero.antes.comensales}
                    icono={<Users className={ico} />}
                    color={PALETA[2]}
                    delay={240}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                {varios ? (
                    <Panel
                        titulo="Ventas por día"
                        detalle="Comparadas con el periodo anterior · pasa el mouse por la curva"
                        className="lg:col-span-2"
                        delay={100}
                    >
                        <Area puntos={porDia} comparar={antes} />
                    </Panel>
                ) : (
                    <Panel
                        titulo="Pedidos por hora"
                        detalle="Cómo se mueve el día"
                        className="lg:col-span-2"
                        delay={100}
                    >
                        <Columnas barras={horas} tip={(x) => `${x} pedidos`} />
                    </Panel>
                )}
                {tablero.meta ? (
                    <Panel titulo="Meta del mes" detalle="La raya gris es donde deberías ir hoy" delay={180}>
                        <MetaMes
                            monto={n(tablero.meta.monto)}
                            vendido={n(tablero.meta.vendido)}
                            hoy={new Date(`${r.hasta}T12:00:00`)}
                        />
                    </Panel>
                ) : (
                    <Panel titulo="Por tipo de pedido" detalle="Salón, para llevar y delivery" delay={180}>
                        <Dona partes={tipos} />
                    </Panel>
                )}
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                {varios ? (
                    <Panel
                        titulo="Horas de más pedidos"
                        detalle="Todo el periodo junto · la barra más alta es la hora pico"
                        className="lg:col-span-2"
                        delay={140}
                    >
                        <Columnas barras={horas} tip={(x) => `${x} pedidos`} />
                    </Panel>
                ) : (
                    <Panel titulo="Lo más vendido hoy" detalle="Top 8 por monto" className="lg:col-span-2" delay={140}>
                        <Ranking filas={filas(r.productos).slice(0, 8)} detalle={(f) => `× ${f.cantidad}`} />
                    </Panel>
                )}
                {tablero.meta ? (
                    <Panel titulo="Por tipo de pedido" detalle="Salón, para llevar y delivery" delay={220}>
                        <Dona partes={tipos} />
                    </Panel>
                ) : (
                    <Panel titulo="Días de la semana" detalle="Pedidos de cada día" delay={220}>
                        <Radar ejes={porDiaSemana(r.horas)} />
                    </Panel>
                )}
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                <Panel titulo="Top 5 platos" detalle="Los que más dejaron" delay={180}>
                    <Ranking filas={filas(r.productos).slice(0, 5)} detalle={(f) => `× ${f.cantidad}`} />
                </Panel>
                <Panel titulo="Cómo te pagan" detalle="Medios de cobro del periodo" delay={260}>
                    <Proporcion partes={filas(r.metodos)} />
                </Panel>
                <Panel
                    titulo="Necesita atención"
                    detalle="Ahora mismo en el local"
                    delay={340}
                    accion={<AlertTriangle className="h-5 w-5 text-amber-500" />}
                >
                    <Atencion tablero={tablero} />
                </Panel>
            </div>
        </div>
    );
}

/* ================================================================== Ventas */

export function Ventas({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const productos = filas(r.productos);
    const unidades = productos.reduce((s, p) => s + (p.cantidad ?? 0), 0);

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra
                    titulo="Platos vendidos"
                    valor={unidades}
                    icono={<UtensilsCrossed className={ico} />}
                    color={PALETA[1]}
                />
                <Cifra
                    titulo="Pedidos"
                    valor={r.pedidos}
                    antes={tablero.antes.pedidos}
                    serie={r.por_dia.map((d) => d.pedidos)}
                    icono={<Receipt className={ico} />}
                    delay={80}
                />
                <Cifra
                    titulo="Por comensal"
                    valor={n(tablero.ventas.por_persona)}
                    formato={soles}
                    antes={n(tablero.antes.por_persona) || undefined}
                    icono={<Users className={ico} />}
                    color={PALETA[3]}
                    delay={160}
                />
                <Cifra
                    titulo="Descuentos"
                    valor={n(r.descuentos)}
                    formato={soles}
                    icono={<Percent className={ico} />}
                    color="#ef4444"
                    delay={240}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Mapa de calor"
                    detalle="Pedidos por día y hora · pasa el mouse por cada casilla"
                    className="lg:col-span-3"
                    accion={<Flame className="h-5 w-5 text-orange-500" />}
                    delay={100}
                >
                    <Calor horas={r.horas} />
                </Panel>
                <Panel titulo="Días de la semana" detalle="Qué día se llena más" className="lg:col-span-2" delay={180}>
                    <Radar ejes={porDiaSemana(r.horas)} />
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Regla 80/20"
                    detalle="Las barras naranjas hacen el 80% de lo vendido; la línea es el acumulado"
                    className="lg:col-span-3"
                    delay={140}
                >
                    <Pareto filas={productos} />
                </Panel>
                <Panel titulo="Lo más vendido" detalle="Top 10 por monto" className="lg:col-span-2" delay={220}>
                    <Ranking filas={productos.slice(0, 10)} detalle={(f) => `× ${f.cantidad}`} />
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Matriz de la carta"
                    detalle="Cada burbuja es un plato: más a la derecha se pide más, más arriba cuesta más; el tamaño es lo que dejó"
                    className="lg:col-span-3"
                    delay={180}
                >
                    <Matriz filas={productos} />
                </Panel>
                {r.por_dia.length > 1 ? (
                    <Panel
                        titulo="Calendario de ventas"
                        detalle="Más intenso, más vendido · el aro marca el mejor día"
                        className="lg:col-span-2"
                        delay={260}
                    >
                        <Calendario
                            dias={r.por_dia.map((d) => ({ fecha: d.fecha, valor: n(d.vendido), pedidos: d.pedidos }))}
                        />
                    </Panel>
                ) : (
                    <Panel
                        titulo="Por tipo de pedido"
                        detalle="Salón, para llevar y delivery"
                        className="lg:col-span-2"
                        delay={260}
                    >
                        <Dona partes={filas(r.tipos).map((t) => ({ ...t, nombre: TIPOS[t.nombre] ?? t.nombre }))} />
                    </Panel>
                )}
            </div>
        </div>
    );
}

/* ================================================================== Finanzas */

export function Finanzas({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const vendido = n(r.vendido);
    const margen = vendido > 0 ? (n(r.resultado) / vendido) * 100 : 0;
    const varios = r.por_dia.length > 1;

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra
                    titulo="Entró"
                    valor={vendido}
                    formato={soles}
                    antes={n(tablero.antes.vendido)}
                    serie={r.por_dia.map((d) => n(d.vendido))}
                    icono={<BadgeDollarSign className={ico} />}
                    color={PALETA[2]}
                />
                <Cifra
                    titulo="Compras"
                    valor={n(r.comprado)}
                    formato={soles}
                    icono={<ShoppingBag className={ico} />}
                    color="#ef4444"
                    delay={80}
                />
                <Cifra
                    titulo="Gastos"
                    valor={n(r.gastado)}
                    formato={soles}
                    icono={<Receipt className={ico} />}
                    color={PALETA[4]}
                    delay={160}
                />
                <div
                    style={{ animationDelay: '240ms' }}
                    className="animate-subir flex flex-col justify-center rounded-2xl border border-slate-200 bg-white p-4 shadow-sm"
                >
                    <span className="text-xs font-semibold tracking-wide text-warm-500 uppercase">Margen</span>
                    <p
                        className={cn(
                            'mt-2 font-display text-3xl font-bold tabular-nums',
                            margen >= 0 ? 'text-emerald-600' : 'text-red-600',
                        )}
                    >
                        <Contador valor={margen} formato={(x) => `${x.toFixed(0)}%`} />
                    </p>
                    <span className="text-[11px] text-warm-500">de lo vendido queda como resultado</span>
                </div>
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                <Panel
                    titulo={varios ? 'Ingresos por día' : 'Ingresos'}
                    detalle="Comparados con el periodo anterior"
                    className="lg:col-span-2"
                    delay={100}
                >
                    {varios ? (
                        <Area
                            puntos={r.por_dia.map((d) => ({
                                etiqueta: fechaCorta(d.fecha),
                                valor: n(d.vendido),
                                extra: `${d.pedidos} pedidos`,
                            }))}
                            comparar={tablero.antes_dias?.map((d) => n(d.vendido))}
                            color={PALETA[2]}
                        />
                    ) : (
                        <Columnas
                            barras={[
                                { etiqueta: 'Periodo anterior', valor: n(tablero.antes.vendido) },
                                { etiqueta: 'Hoy', valor: vendido },
                            ]}
                            color={PALETA[2]}
                            formato={soles}
                        />
                    )}
                </Panel>
                <Panel
                    titulo="De cada S/ 100 que entran"
                    detalle="Cuánto se va en compras y gastos y cuánto queda"
                    delay={180}
                >
                    <Proporcion
                        alto="h-8"
                        partes={[
                            { nombre: 'Compras', valor: n(r.comprado), color: '#ef4444' },
                            { nombre: 'Gastos', valor: n(r.gastado), color: '#f59e0b' },
                            { nombre: 'Queda', valor: Math.max(n(r.resultado), 0), color: '#10b981' },
                        ]}
                    />
                    <div className="mt-4 grid grid-cols-2 gap-2 text-center">
                        <div className="rounded-xl bg-field px-2 py-2">
                            <p className="text-[11px] text-warm-500">Propinas</p>
                            <p className="text-sm font-bold text-warm-900">{soles(n(r.propinas))}</p>
                        </div>
                        <div className="rounded-xl bg-field px-2 py-2">
                            <p className="text-[11px] text-warm-500">Descuentos</p>
                            <p className="text-sm font-bold text-red-600">{soles(n(r.descuentos))}</p>
                        </div>
                    </div>
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-2">
                <Panel titulo="De lo vendido al resultado" detalle="Lo que entró menos compras y gastos" delay={140}>
                    <Cascada
                        pasos={[
                            { nombre: 'Vendido', valor: vendido, tipo: 'suma' },
                            { nombre: 'Compras', valor: n(r.comprado), tipo: 'resta' },
                            { nombre: 'Gastos', valor: n(r.gastado), tipo: 'resta' },
                            { nombre: 'Resultado', valor: n(r.resultado), tipo: 'total' },
                        ]}
                    />
                </Panel>
                <Panel titulo="Medios de cobro" detalle="Cada anillo es un medio" delay={220}>
                    <Anillos partes={filas(r.metodos)} />
                </Panel>
            </div>

            <Panel titulo="En qué se gastó" detalle="Gastos por categoría · el tamaño es lo gastado" delay={260}>
                <Mosaico partes={filas(r.categorias)} />
            </Panel>
        </div>
    );
}

/* ================================================================== Equipo */

export function Equipo({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const equipo = filas(r.meseros);
    const p = tablero.ahora.personal;
    const faltan = Math.max(p.activos - p.presentes - p.salieron, 0);

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra titulo="Vendieron" valor={equipo.length} icono={<Users className={ico} />} color={PALETA[3]} />
                <Cifra
                    titulo={equipo[0] ? `Mejor: ${equipo[0].nombre.split(' ')[0]}` : 'Mejor vendedor'}
                    valor={equipo[0]?.valor ?? 0}
                    formato={soles}
                    icono={<Crown className={ico} />}
                    color={PALETA[4]}
                    delay={80}
                />
                <Cifra
                    titulo="Trabajando hoy"
                    valor={p.presentes}
                    formato={(x) => `${Math.round(x)} de ${p.activos}`}
                    icono={<UserCheck className={ico} />}
                    color={PALETA[2]}
                    delay={160}
                />
                <Cifra
                    titulo="Propinas"
                    valor={n(r.propinas)}
                    formato={soles}
                    icono={<HandCoins className={ico} />}
                    color={PALETA[1]}
                    delay={240}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Podio de ventas"
                    detalle="Quién más vendió en el periodo"
                    className="lg:col-span-2"
                    delay={100}
                >
                    <Podio filas={equipo} />
                </Panel>
                <Panel
                    titulo="Todo el equipo"
                    detalle="Lo vendido por cada uno · el círculo es su número de pedidos"
                    className="lg:col-span-3"
                    delay={180}
                >
                    <Piruletas filas={equipo} />
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Cuánto aporta cada uno"
                    detalle="Parte de lo vendido"
                    className="lg:col-span-2"
                    delay={140}
                >
                    <Dona partes={equipo} />
                </Panel>
                <Panel
                    titulo="Ticket por persona"
                    detalle="Lo que vende en promedio cada uno por pedido"
                    className="lg:col-span-3"
                    delay={220}
                >
                    <Ranking
                        filas={equipo
                            .map((e) => ({
                                nombre: e.nombre,
                                valor: e.cantidad ? e.valor / e.cantidad : 0,
                                cantidad: e.cantidad,
                            }))
                            .sort((a, b) => b.valor - a.valor)}
                        color={PALETA[3]}
                        detalle={(f) => `${f.cantidad} pedidos`}
                    />
                </Panel>
            </div>

            <Panel titulo="Asistencia de hoy" detalle={`${p.activos} empleados activos en la sucursal`} delay={260}>
                <Proporcion
                    alto="h-6"
                    formato={(x) => `${x}`}
                    partes={[
                        { nombre: `Trabajando (${p.presentes})`, valor: p.presentes, color: '#10b981' },
                        { nombre: `Ya salieron (${p.salieron})`, valor: p.salieron, color: '#0ea5e9' },
                        { nombre: `Sin marcar (${faltan})`, valor: faltan, color: '#cbd5e1' },
                    ]}
                />
            </Panel>
        </div>
    );
}

/* ================================================================== En vivo */

export function EnVivo({ tablero }: { tablero: Tablero }) {
    const ahora = tablero.ahora;
    const ocupadas = ahora.mesas.ocupada ?? 0;
    const total = Object.values(ahora.mesas).reduce((s, x) => s + x, 0);

    // Se refresca solo cada 30 segundos mientras está a la vista.
    useEffect(() => {
        const id = setInterval(() => router.reload({ only: ['tablero'] }), 30_000);
        return () => clearInterval(id);
    }, []);

    return (
        <div className="space-y-4">
            <div className="grid gap-4 lg:grid-cols-3">
                <Panel titulo="Ocupación del salón" detalle="Se actualiza sola cada 30 segundos">
                    <Medidor
                        valor={ocupadas}
                        total={total}
                        etiqueta={`${ocupadas} de ${total} mesas ocupadas`}
                        detalle={ahora.mesas.reservada ? `${ahora.mesas.reservada} reservadas` : undefined}
                    />
                </Panel>
                <Panel
                    titulo="Cocina ahora"
                    detalle="Platos de los pedidos abiertos"
                    className="lg:col-span-2"
                    delay={100}
                >
                    <Flujo
                        etapas={[
                            {
                                nombre: 'En espera',
                                valor: ahora.cocina.enviado ?? 0,
                                color: '#f59e0b',
                                icono: <Receipt className="h-5 w-5" />,
                            },
                            {
                                nombre: 'Preparando',
                                valor: ahora.cocina.preparando ?? 0,
                                color: PALETA[0],
                                icono: <ChefHat className="h-5 w-5" />,
                            },
                            {
                                nombre: 'Listos',
                                valor: ahora.cocina.listo ?? 0,
                                color: '#10b981',
                                icono: <CircleCheckBig className="h-5 w-5" />,
                            },
                        ]}
                    />
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                <Panel
                    titulo="Plano del salón"
                    detalle="Cada cuadro es una mesa · las ocupadas laten"
                    className="lg:col-span-2"
                    delay={140}
                >
                    <Plano mesas={ahora.plano ?? []} />
                </Panel>
                <Panel
                    titulo="Los que más esperan"
                    detalle="Pedidos abiertos, del más antiguo · rojo pasa de 45 min"
                    delay={220}
                >
                    <Esperando pedidos={ahora.abiertos ?? []} />
                </Panel>
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                <Panel titulo="Pedidos abiertos" detalle="Los que aún no se cobran" delay={180}>
                    <Radial
                        partes={[
                            { nombre: 'Salón', valor: ahora.pedidos.mesa ?? 0, color: PALETA[0] },
                            { nombre: 'Para llevar', valor: ahora.pedidos.llevar ?? 0, color: PALETA[1] },
                            { nombre: 'Delivery', valor: ahora.pedidos.delivery ?? 0, color: PALETA[3] },
                        ]}
                    />
                </Panel>
                <Panel titulo="Reservas de hoy" detalle="Por hora de llegada" delay={260}>
                    <Barritas
                        vacio="No hay reservas para hoy."
                        filas={(ahora.reservas ?? []).map((x) => ({
                            nombre: `${x.hora.slice(0, 5)} · ${x.nombre}`,
                            detalle: `${x.personas} pers.`,
                            avance: x.personas / Math.max(...(ahora.reservas ?? []).map((y) => y.personas), 1),
                            color:
                                x.estado === 'sentada' ? '#10b981' : x.estado === 'confirmada' ? PALETA[3] : '#f59e0b',
                        }))}
                    />
                </Panel>
                <Panel
                    titulo="Stock bajo"
                    detalle="Insumos en o bajo su mínimo"
                    delay={340}
                    accion={<PackageX className="h-5 w-5 text-red-500" />}
                >
                    <Barritas
                        vacio="Todo el stock está sobre su mínimo."
                        filas={(ahora.stock_bajo ?? []).map((x) => ({
                            nombre: x.nombre,
                            detalle: `${n(x.cantidad).toLocaleString('es-PE')} / ${n(x.minimo).toLocaleString('es-PE')} ${x.unidad}`,
                            avance: n(x.cantidad) / (n(x.minimo) || 1),
                            color: n(x.cantidad) <= 0 ? '#ef4444' : '#f59e0b',
                        }))}
                    />
                </Panel>
            </div>
        </div>
    );
}

import { Link, router } from '@inertiajs/react';
import {
    Activity,
    ArrowRight,
    BadgeDollarSign,
    Bike,
    ChefHat,
    CircleCheckBig,
    Flame,
    Receipt,
    ShoppingBag,
    TrendingUp,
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

type Num = string | number;
interface Fila {
    nombre: string;
    cantidad: number;
    monto: Num;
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
        por_dia: { fecha: string; vendido: Num; pedidos: number }[];
        productos: Fila[];
        meseros: Fila[];
        tipos: Fila[];
        metodos: Fila[];
        categorias: Fila[];
        horas: number[][];
    };
    antes: { vendido: Num; pedidos: number; promedio: Num };
    ahora: { mesas: Record<string, number>; pedidos: Record<string, number>; cocina: Record<string, number> };
}

const TIPOS: Record<string, string> = { mesa: 'Salón', llevar: 'Para llevar', delivery: 'Delivery' };
const RANGOS = [
    { clave: 'hoy', label: 'Hoy' },
    { clave: '7d', label: '7 días' },
    { clave: '30d', label: '30 días' },
] as const;

/** Las vistas del Dashboard, en el orden del menú. */
export const VISTAS: { clave: string; to: string; label: string; detalle: string; icono: LucideIcon; color: string }[] =
    [
        {
            clave: 'ventas',
            to: '/dashboard/ventas',
            label: 'Ventas',
            detalle: 'Horas pico y lo más vendido',
            icono: TrendingUp,
            color: PALETA[1],
        },
        {
            clave: 'finanzas',
            to: '/dashboard/finanzas',
            label: 'Finanzas',
            detalle: 'Resultado, cobros y gastos',
            icono: Wallet,
            color: PALETA[2],
        },
        {
            clave: 'equipo',
            to: '/dashboard/equipo',
            label: 'Equipo',
            detalle: 'Quién vende más',
            icono: Users,
            color: PALETA[3],
        },
        {
            clave: 'en-vivo',
            to: '/dashboard/en-vivo',
            label: 'En vivo',
            detalle: 'Salón y cocina ahora mismo',
            icono: Activity,
            color: '#10b981',
        },
    ];

const n = (v: Num | undefined) => Number(v ?? 0);
const filas = (f: Fila[]) => f.map((x) => ({ nombre: x.nombre, valor: n(x.monto), cantidad: x.cantidad }));
const fechaCorta = (f: string) => {
    const [, m, d] = f.split('-');
    return `${Number(d)}/${Number(m)}`;
};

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

/* ================================================================== General */

export function General({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const porDia = r.por_dia.map((d) => ({
        etiqueta: fechaCorta(d.fecha),
        valor: n(d.vendido),
        extra: `${d.pedidos} pedidos`,
    }));
    const hoyDia = (new Date(`${r.hasta}T12:00:00`).getDay() + 6) % 7;
    const porHora = r.horas[hoyDia]?.map((v, h) => ({ etiqueta: `${h}h`, valor: v })) ?? [];
    const ocupadas = tablero.ahora.mesas.ocupada ?? 0;
    const mesas = Object.values(tablero.ahora.mesas).reduce((s, v) => s + v, 0);
    const enCocina = Object.values(tablero.ahora.cocina).reduce((s, v) => s + v, 0);
    const top = r.productos[0];

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra
                    titulo="Vendido"
                    valor={n(r.vendido)}
                    formato={soles}
                    antes={n(tablero.antes.vendido)}
                    serie={r.por_dia.map((d) => n(d.vendido))}
                    icono={<BadgeDollarSign className="h-4.5 w-4.5" />}
                />
                <Cifra
                    titulo="Pedidos"
                    valor={r.pedidos}
                    antes={tablero.antes.pedidos}
                    serie={r.por_dia.map((d) => d.pedidos)}
                    icono={<Receipt className="h-4.5 w-4.5" />}
                    color={PALETA[1]}
                    delay={80}
                />
                <Cifra
                    titulo="Ticket promedio"
                    valor={n(r.promedio)}
                    formato={soles}
                    antes={n(tablero.antes.promedio)}
                    icono={<ShoppingBag className="h-4.5 w-4.5" />}
                    color={PALETA[3]}
                    delay={160}
                />
                <Cifra
                    titulo="Resultado"
                    valor={n(r.resultado)}
                    formato={soles}
                    icono={<Wallet className="h-4.5 w-4.5" />}
                    color={n(r.resultado) >= 0 ? PALETA[2] : '#ef4444'}
                    delay={240}
                />
            </div>

            <div className="grid gap-4 lg:grid-cols-3">
                {porDia.length > 1 ? (
                    <Panel
                        titulo="Ventas por día"
                        detalle="Pasa el mouse sobre la curva para ver cada día"
                        className="lg:col-span-2"
                        delay={120}
                    >
                        <Area puntos={porDia} />
                    </Panel>
                ) : (
                    <Panel
                        titulo="Pedidos por hora"
                        detalle="Cómo se movió el día"
                        className="lg:col-span-2"
                        delay={120}
                    >
                        <Area
                            puntos={porHora}
                            color={PALETA[1]}
                            formato={(v) => String(Math.round(v))}
                            tip={(v) => `${v} pedidos`}
                        />
                    </Panel>
                )}
                <Panel titulo="Por tipo de pedido" detalle="Salón, para llevar y delivery" delay={200}>
                    <Dona partes={filas(r.tipos).map((t) => ({ ...t, nombre: TIPOS[t.nombre] ?? t.nombre }))} />
                </Panel>
            </div>

            {/* Lo importante de cada vista, como atajo para entrar a verla completa. */}
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
                {VISTAS.map((v, i) => {
                    const dato =
                        v.clave === 'ventas'
                            ? {
                                  cifra: top ? soles(n(top.monto)) : '—',
                                  texto: top ? `Lo más vendido: ${top.nombre}` : 'Aún sin ventas',
                              }
                            : v.clave === 'finanzas'
                              ? { cifra: soles(n(r.comprado) + n(r.gastado)), texto: 'En compras y gastos' }
                              : v.clave === 'equipo'
                                ? {
                                      cifra: String(r.meseros.length),
                                      texto: r.meseros[0] ? `Lidera ${r.meseros[0].nombre}` : 'Nadie vendió aún',
                                  }
                                : {
                                      cifra: `${ocupadas}/${mesas}`,
                                      texto: `Mesas ocupadas · ${enCocina} platos en cocina`,
                                  };
                    return (
                        <Link
                            key={v.clave}
                            href={v.to}
                            style={{ animationDelay: `${300 + i * 80}ms` }}
                            className="animate-subir group relative overflow-hidden rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition hover:-translate-y-1 hover:shadow-lg"
                        >
                            <span
                                className="absolute inset-x-0 bottom-0 h-1 origin-left scale-x-0 transition-transform duration-500 group-hover:scale-x-100"
                                style={{ background: v.color }}
                            />
                            <div className="flex items-center gap-2">
                                <span
                                    className="grid size-8 place-items-center rounded-lg text-white"
                                    style={{ background: v.color }}
                                >
                                    <v.icono className="h-4 w-4" />
                                </span>
                                <span className="text-sm font-bold text-warm-900">{v.label}</span>
                                <ArrowRight
                                    className="ml-auto h-4 w-4 text-warm-500 transition group-hover:translate-x-1"
                                    style={{ color: v.color }}
                                />
                            </div>
                            <p className="mt-3 font-display text-xl font-bold text-warm-900 tabular-nums">
                                {dato.cifra}
                            </p>
                            <p className="truncate text-xs text-warm-500">{dato.texto}</p>
                        </Link>
                    );
                })}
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
                    icono={<UtensilsCrossed className="h-4.5 w-4.5" />}
                    color={PALETA[1]}
                />
                <Cifra
                    titulo="Pedidos"
                    valor={r.pedidos}
                    antes={tablero.antes.pedidos}
                    icono={<Receipt className="h-4.5 w-4.5" />}
                    color={PALETA[0]}
                    delay={80}
                />
                <Cifra
                    titulo="Descuentos"
                    valor={n(r.descuentos)}
                    formato={soles}
                    icono={<BadgeDollarSign className="h-4.5 w-4.5" />}
                    color="#ef4444"
                    delay={160}
                />
                <Cifra
                    titulo="Propinas"
                    valor={n(r.propinas)}
                    formato={soles}
                    icono={<ShoppingBag className="h-4.5 w-4.5" />}
                    color={PALETA[2]}
                    delay={240}
                />
            </div>
            <div className="grid gap-4 lg:grid-cols-5">
                <Panel
                    titulo="Horas de más movimiento"
                    detalle="Pedidos cobrados por día de la semana y hora · pasa el mouse sobre cada casilla"
                    className="lg:col-span-3"
                    accion={<Flame className="h-5 w-5 text-orange-500" />}
                    delay={100}
                >
                    <Calor horas={r.horas} />
                </Panel>
                <Panel titulo="Lo más vendido" detalle="Top 10 platos por monto" className="lg:col-span-2" delay={180}>
                    <Ranking filas={productos.slice(0, 10)} detalle={(f) => `× ${f.cantidad}`} />
                </Panel>
            </div>
        </div>
    );
}

/* ================================================================== Finanzas */

export function Finanzas({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const margen = n(r.vendido) > 0 ? (n(r.resultado) / n(r.vendido)) * 100 : 0;

    return (
        <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4 lg:grid-cols-4">
                <Cifra
                    titulo="Entró"
                    valor={n(r.vendido)}
                    formato={soles}
                    antes={n(tablero.antes.vendido)}
                    icono={<BadgeDollarSign className="h-4.5 w-4.5" />}
                    color={PALETA[2]}
                />
                <Cifra
                    titulo="Compras"
                    valor={n(r.comprado)}
                    formato={soles}
                    icono={<ShoppingBag className="h-4.5 w-4.5" />}
                    color="#ef4444"
                    delay={80}
                />
                <Cifra
                    titulo="Gastos"
                    valor={n(r.gastado)}
                    formato={soles}
                    icono={<Receipt className="h-4.5 w-4.5" />}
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
                        <Contador valor={margen} formato={(v) => `${v.toFixed(0)}%`} />
                    </p>
                    <span className="text-[11px] text-warm-500">de lo vendido queda como resultado</span>
                </div>
            </div>
            <div className="grid gap-4 lg:grid-cols-2">
                <Panel titulo="De lo vendido al resultado" detalle="Lo que entró menos compras y gastos" delay={100}>
                    <Cascada
                        pasos={[
                            { nombre: 'Vendido', valor: n(r.vendido), tipo: 'suma' },
                            { nombre: 'Compras', valor: n(r.comprado), tipo: 'resta' },
                            { nombre: 'Gastos', valor: n(r.gastado), tipo: 'resta' },
                            { nombre: 'Resultado', valor: n(r.resultado), tipo: 'total' },
                        ]}
                    />
                </Panel>
                <Panel titulo="Cómo te pagaron" detalle="Medios de cobro" delay={180}>
                    <Anillos partes={filas(r.metodos)} />
                </Panel>
                <Panel
                    titulo="En qué se gastó"
                    detalle="Gastos por categoría · el tamaño es lo gastado"
                    className="lg:col-span-2"
                    delay={260}
                >
                    <Mosaico partes={filas(r.categorias)} />
                </Panel>
            </div>
        </div>
    );
}

/* ================================================================== Equipo */

export function Equipo({ tablero }: { tablero: Tablero }) {
    const r = tablero.reporte;
    const equipo = filas(r.meseros);

    return (
        <div className="grid gap-4 lg:grid-cols-5">
            <Panel titulo="Podio de ventas" detalle="Quién más vendió en el periodo" className="lg:col-span-2">
                <Podio filas={equipo} />
            </Panel>
            <Panel
                titulo="Todo el equipo"
                detalle="Lo vendido por cada uno · el círculo es su número de pedidos"
                className="lg:col-span-3"
                delay={100}
            >
                <Piruletas filas={equipo} />
            </Panel>
            <Panel
                titulo="Ticket por persona"
                detalle="Lo que vende en promedio cada uno por pedido"
                className="lg:col-span-5"
                delay={200}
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
    );
}

/* ================================================================== En vivo */

export function EnVivo({ tablero }: { tablero: Tablero }) {
    const ahora = tablero.ahora;
    const ocupadas = ahora.mesas.ocupada ?? 0;
    const total = Object.values(ahora.mesas).reduce((s, v) => s + v, 0);

    // Se refresca solo cada 30 segundos mientras está a la vista.
    useEffect(() => {
        const id = setInterval(() => router.reload({ only: ['tablero'] }), 30_000);
        return () => clearInterval(id);
    }, []);

    return (
        <div className="grid gap-4 lg:grid-cols-3">
            <Panel titulo="Ocupación del salón" detalle="Se actualiza solo cada 30 segundos">
                <Medidor
                    valor={ocupadas}
                    total={total}
                    etiqueta={`${ocupadas} de ${total} mesas ocupadas`}
                    detalle={ahora.mesas.reservada ? `${ahora.mesas.reservada} reservadas` : undefined}
                />
            </Panel>
            <Panel titulo="Cocina ahora" detalle="Platos de los pedidos abiertos" className="lg:col-span-2" delay={100}>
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
            <Panel titulo="Pedidos abiertos" detalle="Los que aún no se cobran" className="lg:col-span-3" delay={200}>
                <Radial
                    partes={[
                        { nombre: 'Salón', valor: ahora.pedidos.mesa ?? 0, color: PALETA[0] },
                        { nombre: 'Para llevar', valor: ahora.pedidos.llevar ?? 0, color: PALETA[1] },
                        { nombre: 'Delivery', valor: ahora.pedidos.delivery ?? 0, color: PALETA[3] },
                    ]}
                />
                <div className="mt-3 flex justify-center gap-6 text-xs text-warm-500">
                    <span className="flex items-center gap-1.5">
                        <UtensilsCrossed className="h-3.5 w-3.5" /> salón
                    </span>
                    <span className="flex items-center gap-1.5">
                        <ShoppingBag className="h-3.5 w-3.5" /> para llevar
                    </span>
                    <span className="flex items-center gap-1.5">
                        <Bike className="h-3.5 w-3.5" /> delivery
                    </span>
                </div>
            </Panel>
        </div>
    );
}

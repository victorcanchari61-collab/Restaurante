import { router } from '@inertiajs/react';
import {
    Activity,
    BadgeDollarSign,
    Bike,
    ChefHat,
    CircleCheckBig,
    Flame,
    LayoutDashboard,
    Receipt,
    ShoppingBag,
    TrendingUp,
    Users,
    UtensilsCrossed,
    Wallet,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import { cn } from '@/components/ui/cn';
import {
    Anillos,
    Area,
    Calor,
    Cascada,
    Cifra,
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
const PESTANAS: { clave: string; label: string; icono: LucideIcon }[] = [
    { clave: 'resumen', label: 'Resumen', icono: LayoutDashboard },
    { clave: 'ventas', label: 'Ventas', icono: TrendingUp },
    { clave: 'finanzas', label: 'Finanzas', icono: Wallet },
    { clave: 'equipo', label: 'Equipo', icono: Users },
    { clave: 'vivo', label: 'En vivo', icono: Activity },
];

const n = (v: Num | undefined) => Number(v ?? 0);
const filas = (f: Fila[]) => f.map((x) => ({ nombre: x.nombre, valor: n(x.monto), cantidad: x.cantidad }));
const fechaCorta = (f: string) => {
    const [, m, d] = f.split('-');
    return `${Number(d)}/${Number(m)}`;
};

/** Los tableros de Inicio: cinco vistas del negocio, cada una con sus propios gráficos. */
export default function Tableros({ tablero }: { tablero: Tablero }) {
    const [pestana, setPestana] = useState('resumen');
    const [cargando, setCargando] = useState(false);
    const r = tablero.reporte;

    // En vivo se refresca solo cada 30 segundos mientras está a la vista.
    useEffect(() => {
        if (pestana !== 'vivo') return;
        const id = setInterval(() => router.reload({ only: ['tablero'] }), 30_000);
        return () => clearInterval(id);
    }, [pestana]);

    function elegirRango(rango: string) {
        router.get(
            '/dashboard',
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

    const porDia = r.por_dia.map((d) => ({
        etiqueta: fechaCorta(d.fecha),
        valor: n(d.vendido),
        extra: `${d.pedidos} pedidos`,
    }));
    const hoyDia = (new Date(`${r.hasta}T12:00:00`).getDay() + 6) % 7;
    const porHora = r.horas[hoyDia]?.map((v, h) => ({ etiqueta: `${h}h`, valor: v })) ?? [];

    return (
        <div className="mb-8">
            <div className="mb-4 flex flex-wrap items-center gap-3">
                <div className="mr-auto">
                    <h2 className="font-display text-lg font-bold text-warm-900">Tableros</h2>
                    <p className="text-xs text-warm-500">
                        {tablero.sucursal} ·{' '}
                        {r.desde === r.hasta ? fechaCorta(r.desde) : `${fechaCorta(r.desde)} al ${fechaCorta(r.hasta)}`}
                    </p>
                </div>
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

            <nav className="mb-5 flex gap-1 overflow-x-auto border-b border-slate-200 [scrollbar-width:none]">
                {PESTANAS.map(({ clave, label, icono: Icono }) => (
                    <button
                        key={clave}
                        type="button"
                        onClick={() => setPestana(clave)}
                        className={cn(
                            'relative flex shrink-0 cursor-pointer items-center gap-2 px-4 py-2.5 text-sm font-semibold transition',
                            pestana === clave ? 'text-primary-700' : 'text-warm-500 hover:text-warm-900',
                        )}
                    >
                        <Icono className="h-4 w-4" />
                        {label}
                        {clave === 'vivo' && <span className="size-2 animate-pulse rounded-full bg-emerald-500" />}
                        <span
                            className={cn(
                                'absolute inset-x-2 -bottom-px h-0.5 origin-center rounded-full bg-primary-600 transition-transform duration-300',
                                pestana === clave ? 'scale-x-100' : 'scale-x-0',
                            )}
                        />
                    </button>
                ))}
            </nav>

            <div key={`${pestana}-${tablero.rango}`}>
                {pestana === 'resumen' && (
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
                                <Dona
                                    partes={filas(r.tipos).map((t) => ({ ...t, nombre: TIPOS[t.nombre] ?? t.nombre }))}
                                />
                            </Panel>
                        </div>
                    </div>
                )}

                {pestana === 'ventas' && (
                    <div className="grid gap-4 lg:grid-cols-5">
                        <Panel
                            titulo="Horas de más movimiento"
                            detalle="Pedidos cobrados por día de la semana y hora"
                            className="lg:col-span-3"
                            accion={<Flame className="h-5 w-5 text-orange-500" />}
                        >
                            <Calor horas={r.horas} />
                        </Panel>
                        <Panel
                            titulo="Lo más vendido"
                            detalle="Top 10 platos por monto"
                            className="lg:col-span-2"
                            delay={100}
                        >
                            <Ranking filas={filas(r.productos).slice(0, 10)} detalle={(f) => `× ${f.cantidad}`} />
                        </Panel>
                    </div>
                )}

                {pestana === 'finanzas' && (
                    <div className="grid gap-4 lg:grid-cols-2">
                        <Panel titulo="De lo vendido al resultado" detalle="Lo que entró menos compras y gastos">
                            <Cascada
                                pasos={[
                                    { nombre: 'Vendido', valor: n(r.vendido), tipo: 'suma' },
                                    { nombre: 'Compras', valor: n(r.comprado), tipo: 'resta' },
                                    { nombre: 'Gastos', valor: n(r.gastado), tipo: 'resta' },
                                    { nombre: 'Resultado', valor: n(r.resultado), tipo: 'total' },
                                ]}
                            />
                        </Panel>
                        <Panel titulo="Cómo te pagaron" detalle="Medios de cobro" delay={100}>
                            <Anillos partes={filas(r.metodos)} />
                        </Panel>
                        <Panel
                            titulo="En qué se gastó"
                            detalle="Gastos por categoría"
                            className="lg:col-span-2"
                            delay={200}
                        >
                            <Mosaico partes={filas(r.categorias)} />
                        </Panel>
                    </div>
                )}

                {pestana === 'equipo' && (
                    <div className="grid gap-4 lg:grid-cols-5">
                        <Panel
                            titulo="Podio de ventas"
                            detalle="Quién más vendió en el periodo"
                            className="lg:col-span-2"
                        >
                            <Podio filas={filas(r.meseros)} />
                        </Panel>
                        <Panel
                            titulo="Todo el equipo"
                            detalle="Lo vendido por cada uno · el círculo es su número de pedidos"
                            className="lg:col-span-3"
                            delay={100}
                        >
                            <Piruletas filas={filas(r.meseros)} />
                        </Panel>
                    </div>
                )}

                {pestana === 'vivo' && <EnVivo ahora={tablero.ahora} />}
            </div>
        </div>
    );
}

function EnVivo({ ahora }: { ahora: Tablero['ahora'] }) {
    const ocupadas = ahora.mesas.ocupada ?? 0;
    const total = Object.values(ahora.mesas).reduce((s, v) => s + v, 0);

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

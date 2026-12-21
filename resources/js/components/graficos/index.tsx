/**
 * Gráficos del Dashboard, dibujados en SVG y animados con CSS: sin librerías. Cada uno es distinto
 * (área, dona, mapa de calor, barras, cascada, mosaico, anillos, medidor, podio y flujo) y
 * todos toman los colores del tema, así que se ven bien en claro y en oscuro.
 */
import { useEffect, useId, useMemo, useRef, useState, type ReactNode } from 'react';
import { cn } from '@/components/ui/cn';

export const PALETA = ['#f54900', '#0ea5e9', '#10b981', '#8b5cf6', '#f59e0b', '#ec4899', '#14b8a6', '#6366f1'];

export const soles = (v: number) =>
    `S/ ${v.toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
export const solesCorto = (v: number) =>
    v >= 1000 ? `S/ ${(v / 1000).toLocaleString('es-PE', { maximumFractionDigits: 1 })}k` : `S/ ${Math.round(v)}`;

/** true un instante después de montar: lo que cambia con él se anima con su transición. */
export function useEntrada(clave?: unknown) {
    const [listo, setListo] = useState(false);
    useEffect(() => {
        setListo(false);
        const id = requestAnimationFrame(() => requestAnimationFrame(() => setListo(true)));
        return () => cancelAnimationFrame(id);
    }, [clave]);
    return listo;
}

/** Cuenta desde 0 hasta el valor, con frenado al final. */
export function Contador({
    valor,
    formato = (v) => String(Math.round(v)),
    ms = 1100,
}: {
    valor: number;
    formato?: (v: number) => string;
    ms?: number;
}) {
    const [actual, setActual] = useState(0);
    useEffect(() => {
        let inicio: number | null = null;
        let id = 0;
        const paso = (t: number) => {
            inicio ??= t;
            const p = Math.min(1, (t - inicio) / ms);
            setActual(valor * (1 - Math.pow(1 - p, 3)));
            if (p < 1) id = requestAnimationFrame(paso);
        };
        id = requestAnimationFrame(paso);
        return () => cancelAnimationFrame(id);
    }, [valor, ms]);
    return <>{formato(actual)}</>;
}

/** El marco de cada gráfico. */
export function Panel({
    titulo,
    detalle,
    children,
    className,
    accion,
    delay = 0,
}: {
    titulo: string;
    detalle?: ReactNode;
    children: ReactNode;
    className?: string;
    accion?: ReactNode;
    delay?: number;
}) {
    return (
        <section
            style={{ animationDelay: `${delay}ms` }}
            className={cn(
                'animate-subir flex min-w-0 flex-col rounded-2xl border border-slate-200 bg-white p-5 shadow-sm',
                className,
            )}
        >
            <header className="mb-4 flex items-start gap-3">
                <div className="min-w-0 flex-1">
                    <h3 className="font-display text-[15px] font-bold text-warm-900">{titulo}</h3>
                    {detalle && <p className="mt-0.5 text-xs text-warm-500">{detalle}</p>}
                </div>
                {accion}
            </header>
            <div className="flex-1">{children}</div>
        </section>
    );
}

export function SinDatos({ texto = 'Aún no hay datos en este periodo.' }: { texto?: string }) {
    return (
        <div className="grid h-full min-h-40 place-items-center rounded-xl border border-dashed border-slate-200 text-sm text-warm-500">
            {texto}
        </div>
    );
}

/* ------------------------------------------------------------------ Tarjeta de cifra con mini curva */

export function Cifra({
    titulo,
    valor,
    formato,
    antes,
    serie,
    icono,
    color = PALETA[0],
    delay = 0,
}: {
    titulo: string;
    valor: number;
    formato?: (v: number) => string;
    antes?: number;
    serie?: number[];
    icono: ReactNode;
    color?: string;
    delay?: number;
}) {
    const variacion = antes !== undefined && antes > 0 ? ((valor - antes) / antes) * 100 : null;
    const id = useId().replace(/:/g, '');
    const pts = serie && serie.length > 1 ? serie : null;
    const max = pts ? Math.max(...pts, 1) : 1;
    const linea = pts?.map((v, i) => `${(i / (pts.length - 1)) * 100},${28 - (v / max) * 24}`).join(' ');

    return (
        <div
            style={{ animationDelay: `${delay}ms` }}
            className="animate-subir group relative overflow-hidden rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition hover:-translate-y-0.5 hover:shadow-md"
        >
            <div
                className="pointer-events-none absolute -top-10 -right-10 size-28 rounded-full opacity-10 blur-2xl transition group-hover:opacity-20"
                style={{ background: color }}
            />
            <div className="flex items-center gap-2.5">
                <span
                    className="grid size-9 place-items-center rounded-xl text-white shadow-sm"
                    style={{ background: color }}
                >
                    {icono}
                </span>
                <span className="text-xs font-semibold tracking-wide text-warm-500 uppercase">{titulo}</span>
            </div>
            <p className="mt-3 font-display text-2xl font-bold text-warm-900 tabular-nums">
                <Contador valor={valor} formato={formato} />
            </p>
            <div className="mt-1 flex items-end gap-2">
                {variacion !== null ? (
                    <span
                        className={cn(
                            'rounded-full px-2 py-0.5 text-[11px] font-bold',
                            variacion >= 0 ? 'bg-emerald-50 text-emerald-700' : 'bg-red-50 text-red-700',
                        )}
                    >
                        {variacion >= 0 ? '▲' : '▼'} {Math.abs(variacion).toFixed(0)}%
                    </span>
                ) : (
                    <span className="text-[11px] text-warm-500">sin periodo anterior</span>
                )}
                {linea && (
                    <svg viewBox="0 0 100 30" preserveAspectRatio="none" className="ml-auto h-8 w-24">
                        <defs>
                            <linearGradient id={`c${id}`} x1="0" x2="0" y1="0" y2="1">
                                <stop offset="0%" stopColor={color} stopOpacity={0.35} />
                                <stop offset="100%" stopColor={color} stopOpacity={0} />
                            </linearGradient>
                        </defs>
                        <polygon
                            points={`0,30 ${linea} 100,30`}
                            fill={`url(#c${id})`}
                            className="animate-[fade-in_1s_ease_both]"
                        />
                        <polyline
                            points={linea}
                            fill="none"
                            stroke={color}
                            strokeWidth={2}
                            vectorEffect="non-scaling-stroke"
                            pathLength={300}
                            strokeDasharray={300}
                            className="animate-[draw-line_1.4s_ease-out_both]"
                        />
                    </svg>
                )}
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Área con curva suave y cursor */

/** El ancho real de un elemento, para dibujar en píxeles y que el texto no crezca con la pantalla. */
export function useAncho<T extends HTMLElement>() {
    const ref = useRef<T>(null);
    const [ancho, setAncho] = useState(0);
    useEffect(() => {
        const el = ref.current;
        if (!el) return;
        const ro = new ResizeObserver(([e]) => setAncho(Math.round(e.contentRect.width)));
        ro.observe(el);
        return () => ro.disconnect();
    }, []);
    return [ref, ancho] as const;
}

/** Curva monótona: pasa por cada punto sin pasarse de largo (no baja de cero ni inventa picos). */
export function curva(p: [number, number][]) {
    const n = p.length;
    if (n < 2) return '';
    const dx: number[] = [];
    const m: number[] = [];
    for (let i = 0; i < n - 1; i++) {
        dx[i] = p[i + 1][0] - p[i][0] || 1;
        m[i] = (p[i + 1][1] - p[i][1]) / dx[i];
    }
    const t = [m[0]];
    for (let i = 1; i < n - 1; i++) {
        t[i] =
            m[i - 1] * m[i] <= 0
                ? 0
                : (3 * (dx[i - 1] + dx[i])) / ((2 * dx[i] + dx[i - 1]) / m[i - 1] + (dx[i] + 2 * dx[i - 1]) / m[i]);
    }
    t[n - 1] = m[n - 2];
    let d = `M${p[0][0]},${p[0][1]}`;
    for (let i = 0; i < n - 1; i++) {
        const h = dx[i] / 3;
        d += ` C${p[i][0] + h},${p[i][1] + t[i] * h} ${p[i + 1][0] - h},${p[i + 1][1] - t[i + 1] * h} ${p[i + 1][0]},${p[i + 1][1]}`;
    }
    return d;
}

export function Area({
    puntos,
    comparar,
    color = PALETA[0],
    formato = solesCorto,
    tip = soles,
    alto = 250,
    nombres = ['Este periodo', 'Periodo anterior'],
}: {
    puntos: { etiqueta: string; valor: number; extra?: string }[];
    /** La serie del periodo anterior, punto por punto: se dibuja punteada debajo. */
    comparar?: number[];
    color?: string;
    formato?: (v: number) => string;
    tip?: (v: number) => string;
    alto?: number;
    nombres?: [string, string];
}) {
    const id = useId().replace(/:/g, '');
    const [sobre, setSobre] = useState<number | null>(null);
    const [ref, W] = useAncho<HTMLDivElement>();
    const H = alto;
    const pad = { l: 52, r: 12, t: 14, b: 26 };
    const otra = comparar && comparar.length === puntos.length && comparar.some((v) => v > 0) ? comparar : null;
    const max = Math.max(...puntos.map((p) => p.valor), ...(otra ?? []), 1) * 1.12;
    const x = (i: number) => pad.l + (puntos.length < 2 ? 0.5 : i / (puntos.length - 1)) * (W - pad.l - pad.r);
    const y = (v: number) => pad.t + (1 - v / max) * (H - pad.t - pad.b);
    const pts = puntos.map((p, i) => [x(i), y(p.valor)] as [number, number]);
    const d = curva(pts);
    const dOtra = otra ? curva(otra.map((v, i) => [x(i), y(v)])) : '';
    const marcas = [0, 0.25, 0.5, 0.75, 1].map((f) => max * f);
    const cada = Math.max(1, Math.ceil(puntos.length / Math.max(2, Math.floor(W / 70))));

    function mover(e: React.PointerEvent) {
        const caja = ref.current?.getBoundingClientRect();
        if (!caja || puntos.length === 0) return;
        const i = Math.round(((e.clientX - caja.left - pad.l) / (W - pad.l - pad.r)) * (puntos.length - 1));
        setSobre(Math.max(0, Math.min(puntos.length - 1, i)));
    }

    if (puntos.every((p) => p.valor === 0)) return <SinDatos />;

    return (
        <div>
            {otra && (
                <div className="mb-2 flex gap-4 text-[11px] text-warm-500">
                    <span className="flex items-center gap-1.5">
                        <span className="h-1 w-4 rounded-full" style={{ background: color }} />
                        {nombres[0]}
                    </span>
                    <span className="flex items-center gap-1.5">
                        <span className="w-4 border-t-2 border-dashed border-slate-400" />
                        {nombres[1]}
                    </span>
                </div>
            )}
            <div ref={ref} className="relative" style={{ height: H }}>
                {W > 0 && (
                    <svg
                        width={W}
                        height={H}
                        className="touch-none overflow-visible"
                        onPointerMove={mover}
                        onPointerLeave={() => setSobre(null)}
                    >
                        <defs>
                            <linearGradient id={`a${id}`} x1="0" x2="0" y1="0" y2="1">
                                <stop offset="0%" stopColor={color} stopOpacity={0.28} />
                                <stop offset="100%" stopColor={color} stopOpacity={0} />
                            </linearGradient>
                        </defs>
                        {marcas.map((m) => (
                            <g key={m}>
                                <line
                                    x1={pad.l}
                                    x2={W - pad.r}
                                    y1={y(m)}
                                    y2={y(m)}
                                    stroke="var(--color-edge)"
                                    strokeDasharray="3 5"
                                />
                                <text
                                    x={pad.l - 8}
                                    y={y(m) + 4}
                                    textAnchor="end"
                                    className="fill-warm-500"
                                    fontSize={11}
                                >
                                    {formato(m)}
                                </text>
                            </g>
                        ))}
                        {puntos.map(
                            (p, i) =>
                                i % cada === 0 && (
                                    <text
                                        key={i}
                                        x={x(i)}
                                        y={H - 6}
                                        textAnchor="middle"
                                        className="fill-warm-500"
                                        fontSize={11}
                                    >
                                        {p.etiqueta}
                                    </text>
                                ),
                        )}
                        {dOtra && (
                            <path
                                d={dOtra}
                                fill="none"
                                stroke="#94a3b8"
                                strokeWidth={2}
                                strokeDasharray="5 5"
                                className="animate-[fade-in_1s_ease_0.6s_both]"
                            />
                        )}
                        <path
                            d={`${d} L${x(puntos.length - 1)},${H - pad.b} L${pad.l},${H - pad.b} Z`}
                            fill={`url(#a${id})`}
                            className="animate-[fade-in_1.2s_ease_0.3s_both]"
                        />
                        <path
                            d={d}
                            fill="none"
                            stroke={color}
                            strokeWidth={2.5}
                            strokeLinecap="round"
                            pathLength={300}
                            strokeDasharray={300}
                            className="animate-[draw-line_1.6s_cubic-bezier(0.22,1,0.36,1)_both]"
                        />
                        {puntos.length <= 31 &&
                            pts.map(([px, py], i) => (
                                <circle
                                    key={i}
                                    cx={px}
                                    cy={py}
                                    r={sobre === i ? 6 : 3}
                                    fill="var(--color-white, #fff)"
                                    stroke={color}
                                    strokeWidth={2}
                                    style={{ animationDelay: `${600 + i * 40}ms` }}
                                    className="animate-[fade-in_0.4s_ease_both] transition-all"
                                />
                            ))}
                        {sobre !== null && (
                            <line
                                x1={pts[sobre][0]}
                                x2={pts[sobre][0]}
                                y1={pad.t}
                                y2={H - pad.b}
                                stroke={color}
                                strokeOpacity={0.35}
                                strokeDasharray="4 4"
                                className="pointer-events-none"
                            />
                        )}
                    </svg>
                )}
                {sobre !== null && W > 0 && (
                    <div
                        className="pointer-events-none absolute z-10 -translate-x-1/2 -translate-y-full rounded-xl bg-slate-900 px-3 py-2 text-xs whitespace-nowrap text-white shadow-lg"
                        style={{ left: Math.min(Math.max(pts[sobre][0], 70), W - 70), top: pts[sobre][1] - 12 }}
                    >
                        <p className="font-semibold">{puntos[sobre].etiqueta}</p>
                        <p className="font-display text-sm font-bold">{tip(puntos[sobre].valor)}</p>
                        {puntos[sobre].extra && <p className="text-white/70">{puntos[sobre].extra}</p>}
                        {otra && (
                            <p className="mt-1 border-t border-white/15 pt-1 text-white/70">
                                Antes: {tip(otra[sobre])}
                            </p>
                        )}
                    </div>
                )}
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Dona con leyenda */

export function Dona({
    partes,
    centro,
    formato = soles,
}: {
    partes: { nombre: string; valor: number }[];
    centro?: string;
    formato?: (v: number) => string;
}) {
    const listo = useEntrada(partes.length);
    const [sobre, setSobre] = useState<number | null>(null);
    const total = partes.reduce((s, p) => s + p.valor, 0);
    if (total <= 0) return <SinDatos />;

    const R = 70;
    const C = 2 * Math.PI * R;
    let acumulado = 0;
    const elegido = sobre !== null ? partes[sobre] : null;

    return (
        <div className="@container">
            <div className="flex flex-col items-center gap-5 @md:flex-row">
                <div className="relative size-48 shrink-0">
                    <svg viewBox="0 0 180 180" className="size-full -rotate-90">
                        <circle cx={90} cy={90} r={R} fill="none" stroke="var(--color-field)" strokeWidth={22} />
                        {partes.map((p, i) => {
                            const largo = (p.valor / total) * C;
                            const inicio = acumulado;
                            acumulado += largo;
                            return (
                                <circle
                                    key={p.nombre}
                                    cx={90}
                                    cy={90}
                                    r={R}
                                    fill="none"
                                    stroke={PALETA[i % PALETA.length]}
                                    strokeWidth={sobre === i ? 28 : 22}
                                    strokeDasharray={`${listo ? Math.max(0, largo - 2) : 0} ${C}`}
                                    strokeDashoffset={-inicio}
                                    strokeLinecap="butt"
                                    onPointerEnter={() => setSobre(i)}
                                    onPointerLeave={() => setSobre(null)}
                                    style={{
                                        transition: `stroke-dasharray 1s cubic-bezier(0.22,1,0.36,1) ${i * 120}ms, stroke-width .2s`,
                                    }}
                                    className="cursor-pointer"
                                />
                            );
                        })}
                    </svg>
                    <div className="pointer-events-none absolute inset-0 grid place-content-center text-center">
                        <span className="text-[11px] font-semibold text-warm-500 uppercase">
                            {elegido?.nombre ?? centro ?? 'Total'}
                        </span>
                        <span className="font-display text-lg font-bold text-warm-900 tabular-nums">
                            {elegido ? `${((elegido.valor / total) * 100).toFixed(0)}%` : formato(total)}
                        </span>
                    </div>
                </div>
                <ul className="w-full space-y-2">
                    {partes.map((p, i) => (
                        <li
                            key={p.nombre}
                            onPointerEnter={() => setSobre(i)}
                            onPointerLeave={() => setSobre(null)}
                            className={cn(
                                'flex items-center gap-2 rounded-lg px-2 py-1 text-sm transition',
                                sobre === i && 'bg-field',
                            )}
                        >
                            <span
                                className="size-2.5 shrink-0 rounded-full"
                                style={{ background: PALETA[i % PALETA.length] }}
                            />
                            <span className="flex-1 truncate text-warm-900 capitalize">{p.nombre}</span>
                            <span className="font-semibold text-warm-900 tabular-nums">{formato(p.valor)}</span>
                            <span className="w-10 text-right text-xs text-warm-500">
                                {((p.valor / total) * 100).toFixed(0)}%
                            </span>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Mapa de calor día × hora */

const DIAS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];

export function Calor({ horas, color = PALETA[0] }: { horas: number[][]; color?: string }) {
    const [sobre, setSobre] = useState<[number, number] | null>(null);
    const max = Math.max(...horas.flat(), 0);
    // Solo las horas en que hubo movimiento, para que el mapa no sea mayormente vacío.
    const usadas = useMemo(() => {
        const con = [...Array(24).keys()].filter((h) => horas.some((d) => d[h] > 0));
        if (con.length === 0) return [];
        const desde = Math.max(0, Math.min(...con) - 1);
        const hasta = Math.min(23, Math.max(...con) + 1);
        return [...Array(hasta - desde + 1).keys()].map((i) => desde + i);
    }, [horas]);
    if (max === 0) return <SinDatos />;

    const pico = horas.flatMap((d, di) => d.map((v, h) => ({ v, di, h }))).sort((a, b) => b.v - a.v)[0];

    return (
        <div>
            <div className="overflow-x-auto">
                <div
                    className="inline-grid min-w-full gap-1"
                    style={{ gridTemplateColumns: `2.5rem repeat(${usadas.length}, minmax(1.4rem, 1fr))` }}
                >
                    <span />
                    {usadas.map((h) => (
                        <span key={h} className="text-center text-[10px] text-warm-500">
                            {h}
                        </span>
                    ))}
                    {horas.map((d, di) => (
                        <div key={di} className="contents">
                            <span className="self-center text-[11px] font-semibold text-warm-500">{DIAS[di]}</span>
                            {usadas.map((h) => {
                                const v = d[h];
                                const f = v / max;
                                return (
                                    <span
                                        key={h}
                                        onPointerEnter={() => setSobre([di, h])}
                                        onPointerLeave={() => setSobre(null)}
                                        style={{
                                            background: v ? color : 'var(--color-field)',
                                            opacity: v ? 0.18 + f * 0.82 : 1,
                                            animationDelay: `${(di * usadas.length + h) * 6}ms`,
                                        }}
                                        className={cn(
                                            'aspect-square animate-[fade-in_.5s_ease_both] rounded-md transition hover:scale-125 hover:ring-2 hover:ring-white',
                                            sobre?.[0] === di && sobre?.[1] === h && 'scale-125',
                                        )}
                                    />
                                );
                            })}
                        </div>
                    ))}
                </div>
            </div>
            <div className="mt-4 flex flex-wrap items-center gap-3 text-xs text-warm-500">
                <span className="min-h-5 flex-1">
                    {sobre ? (
                        <>
                            <b className="text-warm-900">
                                {DIAS[sobre[0]]} {sobre[1]}:00
                            </b>{' '}
                            · {horas[sobre[0]][sobre[1]]} pedidos
                        </>
                    ) : (
                        <>
                            Hora pico:{' '}
                            <b className="text-warm-900">
                                {DIAS[pico.di]} a las {pico.h}:00
                            </b>{' '}
                            ({pico.v} pedidos)
                        </>
                    )}
                </span>
                <span>Menos</span>
                {[0.2, 0.4, 0.6, 0.8, 1].map((o) => (
                    <span key={o} className="size-3 rounded-sm" style={{ background: color, opacity: o }} />
                ))}
                <span>Más</span>
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Ranking en barras horizontales */

export function Ranking({
    filas,
    formato = soles,
    color = PALETA[0],
    detalle,
}: {
    filas: { nombre: string; valor: number; cantidad?: number }[];
    formato?: (v: number) => string;
    color?: string;
    detalle?: (f: { cantidad?: number }) => string;
}) {
    const listo = useEntrada(filas.length);
    if (filas.length === 0) return <SinDatos />;
    const max = Math.max(...filas.map((f) => f.valor), 1);
    const medallas = ['🥇', '🥈', '🥉'];

    return (
        <ol className="space-y-2.5">
            {filas.map((f, i) => (
                <li key={f.nombre} className="group">
                    <div className="mb-1 flex items-center gap-2 text-sm">
                        <span className="w-6 text-center text-xs font-bold text-warm-500">{medallas[i] ?? i + 1}</span>
                        <span className="flex-1 truncate font-medium text-warm-900">{f.nombre}</span>
                        {detalle && <span className="text-xs text-warm-500">{detalle(f)}</span>}
                        <span className="font-semibold text-warm-900 tabular-nums">{formato(f.valor)}</span>
                    </div>
                    <div className="ml-8 h-2.5 overflow-hidden rounded-full bg-field">
                        <div
                            className="h-full rounded-full transition-[width] duration-1000 ease-[cubic-bezier(0.22,1,0.36,1)] group-hover:brightness-110"
                            style={{
                                width: listo ? `${(f.valor / max) * 100}%` : '0%',
                                transitionDelay: `${i * 70}ms`,
                                background: `linear-gradient(90deg, ${color}99, ${color})`,
                            }}
                        />
                    </div>
                </li>
            ))}
        </ol>
    );
}

/* ------------------------------------------------------------------ Cascada: de lo vendido al resultado */

export function Cascada({ pasos }: { pasos: { nombre: string; valor: number; tipo: 'suma' | 'resta' | 'total' }[] }) {
    const listo = useEntrada(pasos.map((p) => p.valor).join());
    const [sobre, setSobre] = useState<number | null>(null);
    if (pasos.every((p) => p.valor === 0)) return <SinDatos />;

    let nivel = 0;
    const barras = pasos.map((p) => {
        if (p.tipo === 'total') return { ...p, desde: 0, hasta: p.valor };
        const desde = nivel;
        nivel += p.tipo === 'suma' ? p.valor : -p.valor;
        return { ...p, desde, hasta: nivel };
    });
    const alto = Math.max(...barras.flatMap((b) => [b.desde, b.hasta]), 1);
    const bajo = Math.min(...barras.flatMap((b) => [b.desde, b.hasta]), 0);
    const rango = alto - bajo;
    const H = 200;
    const y = (v: number) => ((alto - v) / rango) * H;
    const colores = { suma: '#10b981', resta: '#ef4444', total: PALETA[0] };

    return (
        <div className="relative flex items-end gap-3" style={{ height: H + 48 }}>
            {bajo < 0 && (
                <span className="absolute inset-x-0 border-t border-dashed border-slate-300" style={{ top: y(0) }}>
                    <span className="absolute -top-2.5 -left-1 bg-white px-1 text-[10px] text-warm-500">S/ 0</span>
                </span>
            )}
            {barras.map((b, i) => {
                const top = y(Math.max(b.desde, b.hasta));
                const h = Math.max(3, Math.abs(y(b.desde) - y(b.hasta)));
                const color = b.tipo === 'total' && b.valor < 0 ? '#ef4444' : colores[b.tipo];
                return (
                    <div
                        key={b.nombre}
                        className="relative flex h-full flex-1 flex-col"
                        onPointerEnter={() => setSobre(i)}
                        onPointerLeave={() => setSobre(null)}
                    >
                        <div className="relative" style={{ height: H }}>
                            {i > 0 && b.tipo !== 'total' && (
                                <span
                                    className="absolute -left-3 w-3 border-t border-dashed border-slate-300"
                                    style={{ top: y(b.desde) }}
                                />
                            )}
                            <div
                                className="absolute inset-x-1 origin-bottom rounded-lg shadow-sm transition-all duration-700 ease-[cubic-bezier(0.22,1,0.36,1)]"
                                style={{
                                    top,
                                    height: h,
                                    background: `linear-gradient(180deg, ${color}, ${color}bb)`,
                                    transform: listo ? 'scaleY(1)' : 'scaleY(0)',
                                    transitionDelay: `${i * 220}ms`,
                                    filter: sobre === i ? 'brightness(1.1)' : undefined,
                                }}
                            />
                            <span
                                className={cn(
                                    'absolute inset-x-0 text-center text-xs font-bold tabular-nums transition-opacity duration-500',
                                    listo ? 'opacity-100' : 'opacity-0',
                                )}
                                style={{ top: Math.max(0, top - 18), color, transitionDelay: `${i * 220 + 500}ms` }}
                            >
                                {b.tipo === 'resta' ? '−' : ''}
                                {solesCorto(Math.abs(b.valor))}
                            </span>
                        </div>
                        <span className="mt-2 text-center text-xs font-semibold text-warm-500">{b.nombre}</span>
                        {sobre === i && (
                            <span className="absolute -top-2 left-1/2 z-10 -translate-x-1/2 -translate-y-full rounded-lg bg-slate-900 px-2 py-1 text-xs whitespace-nowrap text-white">
                                {soles(b.valor)}
                            </span>
                        )}
                    </div>
                );
            })}
        </div>
    );
}

/* ------------------------------------------------------------------ Mosaico (treemap) */

type Caja = { nombre: string; valor: number; x: number; y: number; w: number; h: number; i: number };

function cortar(
    items: { nombre: string; valor: number; i: number }[],
    x: number,
    y: number,
    w: number,
    h: number,
): Caja[] {
    if (items.length === 0) return [];
    if (items.length === 1) return [{ ...items[0], x, y, w, h }];
    const total = items.reduce((s, it) => s + it.valor, 0);
    let suma = 0;
    let corte = 0;
    while (corte < items.length - 1 && suma + items[corte].valor <= total / 2) suma += items[corte++].valor;
    if (corte === 0) suma = items[corte++].valor;
    const f = suma / total;
    const a = items.slice(0, corte);
    const b = items.slice(corte);
    return w >= h
        ? [...cortar(a, x, y, w * f, h), ...cortar(b, x + w * f, y, w * (1 - f), h)]
        : [...cortar(a, x, y, w, h * f), ...cortar(b, x, y + h * f, w, h * (1 - f))];
}

export function Mosaico({ partes }: { partes: { nombre: string; valor: number }[] }) {
    const listo = useEntrada(partes.length);
    const total = partes.reduce((s, p) => s + p.valor, 0);
    if (total <= 0) return <SinDatos texto="No hubo gastos en este periodo." />;
    const cajas = cortar(
        [...partes].sort((a, b) => b.valor - a.valor).map((p, i) => ({ ...p, i })),
        0,
        0,
        100,
        100,
    );

    return (
        <div className="relative h-64 w-full overflow-hidden rounded-xl">
            {cajas.map((c) => (
                <div
                    key={c.nombre}
                    title={`${c.nombre}: ${soles(c.valor)}`}
                    className="absolute p-0.5 transition-all duration-700 ease-[cubic-bezier(0.22,1,0.36,1)]"
                    style={{
                        left: `${c.x}%`,
                        top: `${c.y}%`,
                        width: `${c.w}%`,
                        height: `${c.h}%`,
                        opacity: listo ? 1 : 0,
                        transform: listo ? 'scale(1)' : 'scale(.6)',
                        transitionDelay: `${c.i * 90}ms`,
                    }}
                >
                    <div
                        className="flex size-full flex-col justify-end overflow-hidden rounded-lg p-2.5 text-white transition hover:brightness-110"
                        style={{
                            background: `linear-gradient(135deg, ${PALETA[c.i % PALETA.length]}, ${PALETA[c.i % PALETA.length]}cc)`,
                        }}
                    >
                        {c.w > 14 && c.h > 14 && (
                            <>
                                <span className="truncate text-xs font-semibold capitalize opacity-90">{c.nombre}</span>
                                <span className="font-display text-sm font-bold">{solesCorto(c.valor)}</span>
                                <span className="text-[10px] opacity-80">{((c.valor / total) * 100).toFixed(0)}%</span>
                            </>
                        )}
                    </div>
                </div>
            ))}
        </div>
    );
}

/* ------------------------------------------------------------------ Anillos concéntricos */

export function Anillos({
    partes,
    formato = soles,
}: {
    partes: { nombre: string; valor: number }[];
    formato?: (v: number) => string;
}) {
    const listo = useEntrada(partes.length);
    const lista = partes.slice(0, 5);
    const total = lista.reduce((s, p) => s + p.valor, 0);
    if (total <= 0) return <SinDatos />;
    const max = Math.max(...lista.map((p) => p.valor));

    return (
        <div className="@container">
            <div className="flex flex-col items-center gap-5 @md:flex-row">
                <svg viewBox="0 0 200 200" className="size-48 shrink-0 -rotate-90">
                    {lista.map((p, i) => {
                        const r = 86 - i * 17;
                        const C = 2 * Math.PI * r;
                        const color = PALETA[(i + 1) % PALETA.length];
                        return (
                            <g key={p.nombre}>
                                <circle
                                    cx={100}
                                    cy={100}
                                    r={r}
                                    fill="none"
                                    stroke={color}
                                    strokeOpacity={0.14}
                                    strokeWidth={12}
                                />
                                <circle
                                    cx={100}
                                    cy={100}
                                    r={r}
                                    fill="none"
                                    stroke={color}
                                    strokeWidth={12}
                                    strokeLinecap="round"
                                    strokeDasharray={C}
                                    strokeDashoffset={listo ? C * (1 - (p.valor / max) * 0.92) : C}
                                    style={{
                                        transition: `stroke-dashoffset 1.3s cubic-bezier(0.22,1,0.36,1) ${i * 150}ms`,
                                    }}
                                />
                            </g>
                        );
                    })}
                </svg>
                <ul className="w-full space-y-2.5">
                    {lista.map((p, i) => (
                        <li key={p.nombre} className="flex items-center gap-2 text-sm">
                            <span
                                className="size-3 rounded-full ring-4"
                                style={{
                                    background: PALETA[(i + 1) % PALETA.length],
                                    ['--tw-ring-color' as string]: `${PALETA[(i + 1) % PALETA.length]}33`,
                                }}
                            />
                            <span className="flex-1 truncate text-warm-900 capitalize">{p.nombre}</span>
                            <span className="font-semibold text-warm-900 tabular-nums">{formato(p.valor)}</span>
                            <span className="w-10 text-right text-xs text-warm-500">
                                {((p.valor / total) * 100).toFixed(0)}%
                            </span>
                        </li>
                    ))}
                </ul>
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Medidor semicircular */

export function Medidor({
    valor,
    total,
    etiqueta,
    detalle,
}: {
    valor: number;
    total: number;
    etiqueta: string;
    detalle?: string;
}) {
    const listo = useEntrada(`${valor}/${total}`);
    const f = total > 0 ? valor / total : 0;
    const R = 80;
    const L = Math.PI * R;
    const angulo = -90 + (listo ? f : 0) * 180;
    const color = f >= 0.85 ? '#ef4444' : f >= 0.5 ? '#f59e0b' : '#10b981';

    return (
        <div className="flex flex-col items-center">
            <svg viewBox="0 0 200 120" className="w-full max-w-72">
                <defs>
                    <linearGradient id="medidor" x1="0" x2="1">
                        <stop offset="0%" stopColor="#10b981" />
                        <stop offset="55%" stopColor="#f59e0b" />
                        <stop offset="100%" stopColor="#ef4444" />
                    </linearGradient>
                </defs>
                <path
                    d={`M20,100 A${R},${R} 0 0 1 180,100`}
                    fill="none"
                    stroke="var(--color-field)"
                    strokeWidth={16}
                    strokeLinecap="round"
                />
                <path
                    d={`M20,100 A${R},${R} 0 0 1 180,100`}
                    fill="none"
                    stroke="url(#medidor)"
                    strokeWidth={16}
                    strokeLinecap="round"
                    strokeDasharray={L}
                    strokeDashoffset={listo ? L * (1 - f) : L}
                    style={{ transition: 'stroke-dashoffset 1.4s cubic-bezier(0.22,1,0.36,1)' }}
                />
                <g
                    style={{
                        transform: `rotate(${angulo}deg)`,
                        transformOrigin: '100px 100px',
                        transition: 'transform 1.4s cubic-bezier(0.34,1.56,0.64,1)',
                    }}
                >
                    <path d="M100,100 L97,100 L100,32 L103,100 Z" className="fill-warm-900" />
                </g>
                <circle cx={100} cy={100} r={8} className="fill-warm-900" />
                <circle cx={100} cy={100} r={3} fill={color} />
            </svg>
            <p className="-mt-1 font-display text-3xl font-bold text-warm-900 tabular-nums">
                <Contador valor={f * 100} formato={(v) => `${Math.round(v)}%`} />
            </p>
            <p className="text-sm font-semibold text-warm-900">{etiqueta}</p>
            {detalle && <p className="text-xs text-warm-500">{detalle}</p>}
        </div>
    );
}

/* ------------------------------------------------------------------ Podio para los tres primeros */

export function Podio({
    filas,
    formato = soles,
}: {
    filas: { nombre: string; valor: number; cantidad?: number }[];
    formato?: (v: number) => string;
}) {
    const listo = useEntrada(filas.length);
    if (filas.length === 0) return <SinDatos />;
    const orden = [filas[1], filas[0], filas[2]];
    const alturas = [110, 150, 80];
    const colores = ['#94a3b8', '#f59e0b', '#c2410c'];
    const puestos = [2, 1, 3];

    return (
        <div className="flex items-end justify-center gap-3 pt-6">
            {orden.map((f, i) =>
                f ? (
                    <div key={f.nombre} className="flex w-28 flex-col items-center">
                        <span
                            className="mb-2 grid size-12 place-items-center rounded-full text-lg font-bold text-white shadow-md ring-4 ring-white transition-all duration-700"
                            style={{
                                background: colores[i],
                                opacity: listo ? 1 : 0,
                                transform: listo ? 'translateY(0)' : 'translateY(20px)',
                                transitionDelay: `${600 + i * 150}ms`,
                            }}
                        >
                            {f.nombre.charAt(0).toUpperCase()}
                        </span>
                        <span className="max-w-full truncate text-center text-sm font-semibold text-warm-900">
                            {f.nombre.split(' ')[0]}
                        </span>
                        <span className="mb-2 text-xs font-bold text-warm-500 tabular-nums">{formato(f.valor)}</span>
                        <div
                            className="flex w-full origin-bottom items-start justify-center rounded-t-xl pt-2 font-display text-2xl font-black text-white/90 shadow-inner transition-transform duration-700 ease-[cubic-bezier(0.34,1.56,0.64,1)]"
                            style={{
                                height: alturas[i],
                                background: `linear-gradient(180deg, ${colores[i]}, ${colores[i]}aa)`,
                                transform: listo ? 'scaleY(1)' : 'scaleY(0)',
                                transitionDelay: `${[150, 0, 300][i]}ms`,
                            }}
                        >
                            {puestos[i]}
                        </div>
                    </div>
                ) : (
                    <div key={i} className="w-28" />
                ),
            )}
        </div>
    );
}

/* ------------------------------------------------------------------ Piruletas (lollipop) */

export function Piruletas({
    filas,
    formato = solesCorto,
}: {
    filas: { nombre: string; valor: number; cantidad?: number }[];
    formato?: (v: number) => string;
}) {
    const listo = useEntrada(filas.length);
    if (filas.length === 0) return <SinDatos />;
    const max = Math.max(...filas.map((f) => f.valor), 1);

    return (
        <div className="flex h-64 items-end gap-2 overflow-x-auto pt-7 pb-1">
            {filas.map((f, i) => {
                const alto = (f.valor / max) * 100;
                const color = PALETA[(i + 3) % PALETA.length];
                return (
                    <div key={f.nombre} className="group flex h-full min-w-14 flex-1 flex-col items-center">
                        <div className="relative w-full flex-1">
                            <div
                                className="absolute bottom-0 left-1/2 w-1 -translate-x-1/2 rounded-full transition-[height] duration-1000 ease-[cubic-bezier(0.22,1,0.36,1)]"
                                style={{
                                    height: listo ? `${alto}%` : '0%',
                                    background: `${color}66`,
                                    transitionDelay: `${i * 80}ms`,
                                }}
                            >
                                <span
                                    className="absolute -top-4 left-1/2 grid size-8 -translate-x-1/2 place-items-center rounded-full text-[10px] font-bold text-white shadow-md transition group-hover:scale-125"
                                    style={{ background: color }}
                                >
                                    {f.cantidad ?? ''}
                                </span>
                            </div>
                        </div>
                        <span className="mt-2 text-xs font-bold text-warm-900 tabular-nums">{formato(f.valor)}</span>
                        <span className="max-w-16 truncate text-[11px] text-warm-500">{f.nombre.split(' ')[0]}</span>
                    </div>
                );
            })}
        </div>
    );
}

/* ------------------------------------------------------------------ Flujo de cocina */

export function Flujo({ etapas }: { etapas: { nombre: string; valor: number; color: string; icono: ReactNode }[] }) {
    const total = etapas.reduce((s, e) => s + e.valor, 0);
    return (
        <div>
            <div className="flex items-stretch gap-2">
                {etapas.map((e, i) => (
                    <div key={e.nombre} className="flex flex-1 items-center gap-2">
                        <div
                            style={{ animationDelay: `${i * 150}ms` }}
                            className="animate-subir relative flex-1 overflow-hidden rounded-2xl border border-slate-200 p-4 text-center"
                        >
                            <div
                                className="absolute inset-x-0 bottom-0 transition-all duration-1000"
                                style={{
                                    height: `${total ? (e.valor / total) * 100 : 0}%`,
                                    background: `${e.color}1f`,
                                }}
                            />
                            <span
                                className="relative mx-auto mb-2 grid size-10 place-items-center rounded-full text-white"
                                style={{ background: e.color }}
                            >
                                {e.valor > 0 && (
                                    <span
                                        className="absolute inset-0 animate-ping rounded-full opacity-30"
                                        style={{ background: e.color }}
                                    />
                                )}
                                {e.icono}
                            </span>
                            <p className="relative font-display text-3xl font-bold text-warm-900 tabular-nums">
                                <Contador valor={e.valor} />
                            </p>
                            <p className="relative text-xs font-semibold text-warm-500">{e.nombre}</p>
                        </div>
                        {i < etapas.length - 1 && (
                            <svg viewBox="0 0 24 24" className="size-5 shrink-0 text-slate-300">
                                <path
                                    d="M5 12h12m-5-6 6 6-6 6"
                                    fill="none"
                                    stroke="currentColor"
                                    strokeWidth={2.5}
                                    strokeLinecap="round"
                                    strokeLinejoin="round"
                                />
                            </svg>
                        )}
                    </div>
                ))}
            </div>
            {total === 0 && (
                <p className="mt-3 text-center text-xs text-warm-500">
                    La cocina está al día: no hay platos en espera.
                </p>
            )}
        </div>
    );
}

/* ------------------------------------------------------------------ Barras radiales (pedidos abiertos por tipo) */

export function Radial({ partes }: { partes: { nombre: string; valor: number; color: string }[] }) {
    const listo = useEntrada(partes.map((p) => p.valor).join());
    const max = Math.max(...partes.map((p) => p.valor), 1);
    return (
        <div className="grid grid-cols-3 gap-3">
            {partes.map((p, i) => {
                const R = 34;
                const C = 2 * Math.PI * R;
                return (
                    <div key={p.nombre} className="flex flex-col items-center">
                        <div className="relative size-24">
                            <svg viewBox="0 0 90 90" className="size-full -rotate-90">
                                <circle cx={45} cy={45} r={R} fill="none" stroke="var(--color-field)" strokeWidth={9} />
                                <circle
                                    cx={45}
                                    cy={45}
                                    r={R}
                                    fill="none"
                                    stroke={p.color}
                                    strokeWidth={9}
                                    strokeLinecap="round"
                                    strokeDasharray={C}
                                    strokeDashoffset={listo ? C * (1 - p.valor / max) : C}
                                    style={{
                                        transition: `stroke-dashoffset 1.2s cubic-bezier(0.22,1,0.36,1) ${i * 150}ms`,
                                    }}
                                />
                            </svg>
                            <span className="absolute inset-0 grid place-items-center font-display text-2xl font-bold text-warm-900 tabular-nums">
                                <Contador valor={p.valor} />
                            </span>
                        </div>
                        <span className="mt-1 text-xs font-semibold text-warm-500">{p.nombre}</span>
                    </div>
                );
            })}
        </div>
    );
}

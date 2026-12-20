/**
 * Más gráficos del Dashboard: columnas, radar, pareto, matriz de la carta, calendario, proporción,
 * meta del mes, plano de mesas y pedidos que esperan. Dibujados a su tamaño real (en píxeles) para
 * que el texto se lea igual en cualquier pantalla.
 */
import { useEffect, useMemo, useState, type ReactNode } from 'react';
import { cn } from '@/components/ui/cn';
import { Contador, curva, PALETA, SinDatos, soles, solesCorto, useAncho, useEntrada } from '.';

/* ------------------------------------------------------------------ Columnas */

export function Columnas({
    barras,
    color = PALETA[1],
    formato = (v: number) => String(Math.round(v)),
    tip,
    alto = 220,
    resaltarMax = true,
}: {
    barras: { etiqueta: string; valor: number; extra?: string }[];
    color?: string;
    formato?: (v: number) => string;
    tip?: (v: number) => string;
    alto?: number;
    resaltarMax?: boolean;
}) {
    const listo = useEntrada(barras);
    const [sobre, setSobre] = useState<number | null>(null);
    const max = Math.max(...barras.map((b) => b.valor), 1);
    const pico = resaltarMax ? barras.findIndex((b) => b.valor === max) : -1;
    const cada = Math.max(1, Math.ceil(barras.length / 12));

    if (barras.every((b) => b.valor === 0)) return <SinDatos />;

    return (
        <div>
            <div className="relative flex items-end gap-[3px]" style={{ height: alto }}>
                {[0.25, 0.5, 0.75, 1].map((f) => (
                    <div
                        key={f}
                        className="pointer-events-none absolute inset-x-0 border-t border-dashed border-slate-200"
                        style={{ bottom: `${f * 100}%` }}
                    />
                ))}
                {barras.map((b, i) => (
                    <div
                        key={i}
                        className="group relative flex h-full flex-1 cursor-default items-end"
                        onPointerEnter={() => setSobre(i)}
                        onPointerLeave={() => setSobre(null)}
                    >
                        <div
                            className="mx-auto w-full max-w-14 rounded-t-md transition-[height,opacity] duration-700 ease-out"
                            style={{
                                height: listo ? `${Math.max((b.valor / max) * 100, b.valor > 0 ? 2 : 0)}%` : '0%',
                                transitionDelay: `${i * 25}ms`,
                                background: i === pico ? `linear-gradient(to top, ${color}, ${PALETA[0]})` : color,
                                opacity: sobre === null || sobre === i ? (i === pico ? 1 : 0.75) : 0.35,
                            }}
                        />
                        {sobre === i && (
                            <div className="pointer-events-none absolute bottom-full left-1/2 z-10 mb-2 -translate-x-1/2 rounded-lg bg-slate-900 px-2.5 py-1.5 text-xs whitespace-nowrap text-white shadow-lg">
                                <p className="font-semibold">{b.etiqueta}</p>
                                <p className="font-bold">{(tip ?? formato)(b.valor)}</p>
                                {b.extra && <p className="text-white/70">{b.extra}</p>}
                            </div>
                        )}
                    </div>
                ))}
            </div>
            <div className="mt-1.5 flex gap-[3px]">
                {barras.map((b, i) => (
                    <span key={i} className="flex-1 truncate text-center text-[10px] text-warm-500">
                        {i % cada === 0 ? b.etiqueta : ''}
                    </span>
                ))}
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Radar */

export function Radar({
    ejes,
    color = PALETA[3],
    formato = (v: number) => String(Math.round(v)),
}: {
    ejes: { nombre: string; valor: number }[];
    color?: string;
    formato?: (v: number) => string;
}) {
    const listo = useEntrada(ejes);
    const [sobre, setSobre] = useState<number | null>(null);
    const max = Math.max(...ejes.map((e) => e.valor), 1);
    const n = ejes.length;
    const c = 120;
    const R = 82;
    const punto = (i: number, f: number) => {
        const a = (Math.PI * 2 * i) / n - Math.PI / 2;
        return [c + Math.cos(a) * R * f, c + Math.sin(a) * R * f] as const;
    };
    const forma = ejes.map((e, i) => punto(i, listo ? e.valor / max : 0).join(',')).join(' ');
    const mejor = ejes.reduce((m, e, i) => (e.valor > ejes[m].valor ? i : m), 0);

    if (ejes.every((e) => e.valor === 0)) return <SinDatos />;

    return (
        <div className="flex flex-col items-center">
            <svg viewBox="0 0 240 240" className="w-full max-w-72">
                {[0.25, 0.5, 0.75, 1].map((f) => (
                    <polygon
                        key={f}
                        points={ejes.map((_, i) => punto(i, f).join(',')).join(' ')}
                        fill="none"
                        stroke="var(--color-edge)"
                    />
                ))}
                {ejes.map((e, i) => {
                    const [x, y] = punto(i, 1);
                    const [lx, ly] = punto(i, 1.2);
                    return (
                        <g key={e.nombre}>
                            <line x1={c} y1={c} x2={x} y2={y} stroke="var(--color-edge)" />
                            <text
                                x={lx}
                                y={ly + 4}
                                textAnchor="middle"
                                fontSize={12}
                                className={i === mejor ? 'fill-warm-900 font-bold' : 'fill-warm-500'}
                            >
                                {e.nombre}
                            </text>
                        </g>
                    );
                })}
                <polygon
                    points={forma}
                    fill={color}
                    fillOpacity={0.22}
                    stroke={color}
                    strokeWidth={2.5}
                    strokeLinejoin="round"
                    style={{ transition: 'all 1s cubic-bezier(0.22,1,0.36,1)' }}
                />
                {ejes.map((e, i) => {
                    const [x, y] = punto(i, listo ? e.valor / max : 0);
                    return (
                        <circle
                            key={i}
                            cx={x}
                            cy={y}
                            r={sobre === i ? 6 : 4}
                            fill="#fff"
                            stroke={color}
                            strokeWidth={2.5}
                            style={{ transition: 'all 1s cubic-bezier(0.22,1,0.36,1)' }}
                            onPointerEnter={() => setSobre(i)}
                            onPointerLeave={() => setSobre(null)}
                            className="cursor-default"
                        />
                    );
                })}
            </svg>
            <p className="-mt-1 text-center text-xs text-warm-500">
                {sobre !== null ? (
                    <>
                        <b className="text-warm-900">{ejes[sobre].nombre}</b>: {formato(ejes[sobre].valor)}
                    </>
                ) : (
                    <>
                        El mejor día es el <b className="text-warm-900">{ejes[mejor].nombre}</b> (
                        {formato(ejes[mejor].valor)})
                    </>
                )}
            </p>
        </div>
    );
}

/* ------------------------------------------------------------------ Pareto (barras + acumulado) */

export function Pareto({
    filas,
    color = PALETA[0],
}: {
    filas: { nombre: string; valor: number; cantidad?: number }[];
    color?: string;
}) {
    const [ref, W] = useAncho<HTMLDivElement>();
    const [sobre, setSobre] = useState<number | null>(null);
    const listo = useEntrada(filas);
    const datos = filas.slice(0, 12);
    const total = filas.reduce((s, f) => s + f.valor, 0);
    const H = 260;
    const pad = { l: 8, r: 34, t: 12, b: 64 };
    const max = Math.max(...datos.map((d) => d.valor), 1);
    const paso = (W - pad.l - pad.r) / Math.max(datos.length, 1);
    let suma = 0;
    const acumulado = datos.map((d) => (suma += d.valor) / (total || 1));
    const y = (f: number) => pad.t + (1 - f) * (H - pad.t - pad.b);
    const linea = curva(acumulado.map((a, i) => [pad.l + paso * (i + 0.5), y(a)]));
    const corte = acumulado.findIndex((a) => a >= 0.8);

    if (total === 0) return <SinDatos />;

    return (
        <div ref={ref} className="relative" style={{ height: H }}>
            {W > 0 && (
                <svg width={W} height={H} className="overflow-visible">
                    {[0, 0.5, 0.8, 1].map((f) => (
                        <g key={f}>
                            <line
                                x1={pad.l}
                                x2={W - pad.r}
                                y1={y(f)}
                                y2={y(f)}
                                stroke={f === 0.8 ? '#f59e0b' : 'var(--color-edge)'}
                                strokeDasharray="3 5"
                            />
                            <text
                                x={W - pad.r + 6}
                                y={y(f) + 4}
                                fontSize={11}
                                className={f === 0.8 ? 'fill-amber-600 font-bold' : 'fill-warm-500'}
                            >
                                {f * 100}%
                            </text>
                        </g>
                    ))}
                    {datos.map((d, i) => {
                        const h = listo ? (d.valor / max) * (H - pad.t - pad.b) : 0;
                        const x = pad.l + paso * i + paso * 0.15;
                        return (
                            <g key={d.nombre} onPointerEnter={() => setSobre(i)} onPointerLeave={() => setSobre(null)}>
                                <rect
                                    x={pad.l + paso * i}
                                    y={pad.t}
                                    width={paso}
                                    height={H - pad.t - pad.b}
                                    fill="transparent"
                                />
                                <rect
                                    x={x}
                                    y={H - pad.b - h}
                                    width={paso * 0.7}
                                    height={h}
                                    rx={5}
                                    fill={i <= corte ? color : '#cbd5e1'}
                                    opacity={sobre === null || sobre === i ? 1 : 0.4}
                                    style={{ transition: `all 0.8s cubic-bezier(0.22,1,0.36,1) ${i * 40}ms` }}
                                />
                                <text
                                    x={x + paso * 0.35}
                                    y={H - pad.b + 12}
                                    fontSize={10.5}
                                    textAnchor="end"
                                    transform={`rotate(-35 ${x + paso * 0.35} ${H - pad.b + 12})`}
                                    className="fill-warm-500"
                                >
                                    {d.nombre.length > 14 ? `${d.nombre.slice(0, 13)}…` : d.nombre}
                                </text>
                            </g>
                        );
                    })}
                    <path
                        d={linea}
                        fill="none"
                        stroke="#f59e0b"
                        strokeWidth={2.5}
                        pathLength={300}
                        strokeDasharray={300}
                        className="pointer-events-none animate-[draw-line_1.6s_ease-out_0.4s_both]"
                    />
                    {acumulado.map((a, i) => (
                        <circle
                            key={i}
                            cx={pad.l + paso * (i + 0.5)}
                            cy={y(a)}
                            r={3.5}
                            fill="#fff"
                            stroke="#f59e0b"
                            strokeWidth={2}
                            className="pointer-events-none animate-[fade-in_0.4s_ease_both]"
                            style={{ animationDelay: `${900 + i * 60}ms` }}
                        />
                    ))}
                </svg>
            )}
            {sobre !== null && W > 0 && (
                <div
                    className="pointer-events-none absolute z-10 -translate-x-1/2 rounded-lg bg-slate-900 px-2.5 py-1.5 text-xs whitespace-nowrap text-white shadow-lg"
                    style={{ left: Math.min(Math.max(pad.l + paso * (sobre + 0.5), 80), W - 80), top: 0 }}
                >
                    <p className="font-semibold">{datos[sobre].nombre}</p>
                    <p className="font-bold">
                        {soles(datos[sobre].valor)} · {((datos[sobre].valor / total) * 100).toFixed(1)}%
                    </p>
                    <p className="text-white/70">Acumulado: {(acumulado[sobre] * 100).toFixed(0)}% de lo vendido</p>
                </div>
            )}
        </div>
    );
}

/* ------------------------------------------------------------------ Matriz de la carta (burbujas) */

const CUADRANTES = [
    { clave: 'estrella', nombre: 'Estrellas', texto: 'Se piden mucho y dejan más', color: '#10b981' },
    { clave: 'caballo', nombre: 'Populares', texto: 'Se piden mucho, dejan poco', color: '#0ea5e9' },
    { clave: 'enigma', nombre: 'Enigmas', texto: 'Dejan bien, se piden poco', color: '#8b5cf6' },
    { clave: 'perro', nombre: 'A revisar', texto: 'Se piden poco y dejan poco', color: '#ef4444' },
];

export function Matriz({ filas }: { filas: { nombre: string; valor: number; cantidad?: number }[] }) {
    const [ref, W] = useAncho<HTMLDivElement>();
    const [sobre, setSobre] = useState<number | null>(null);
    const listo = useEntrada(filas);
    const H = 300;
    const pad = { l: 44, r: 16, t: 16, b: 30 };
    const datos = filas
        .filter((f) => (f.cantidad ?? 0) > 0)
        .map((f) => ({ ...f, cant: f.cantidad ?? 0, precio: f.valor / (f.cantidad || 1) }));
    const mediana = (v: number[]) => {
        const o = [...v].sort((a, b) => a - b);
        return o.length ? o[Math.floor(o.length / 2)] : 0;
    };
    const mCant = mediana(datos.map((d) => d.cant));
    const mPrecio = mediana(datos.map((d) => d.precio));
    const maxC = Math.max(...datos.map((d) => d.cant), 1) * 1.1;
    const maxP = Math.max(...datos.map((d) => d.precio), 1) * 1.15;
    const maxV = Math.max(...datos.map((d) => d.valor), 1);
    const x = (v: number) => pad.l + (v / maxC) * (W - pad.l - pad.r);
    const y = (v: number) => pad.t + (1 - v / maxP) * (H - pad.t - pad.b);
    const cuadrante = (d: { cant: number; precio: number }) =>
        CUADRANTES[d.cant >= mCant ? (d.precio >= mPrecio ? 0 : 1) : d.precio >= mPrecio ? 2 : 3];
    const cuenta = CUADRANTES.map((c) => datos.filter((d) => cuadrante(d) === c).length);

    if (datos.length < 2) return <SinDatos texto="Hacen falta más platos vendidos para comparar." />;

    return (
        <div>
            <div ref={ref} className="relative" style={{ height: H }}>
                {W > 0 && (
                    <svg width={W} height={H} className="overflow-visible">
                        <rect
                            x={x(mCant)}
                            y={pad.t}
                            width={W - pad.r - x(mCant)}
                            height={y(mPrecio) - pad.t}
                            fill="#10b981"
                            opacity={0.06}
                        />
                        <rect
                            x={pad.l}
                            y={y(mPrecio)}
                            width={x(mCant) - pad.l}
                            height={H - pad.b - y(mPrecio)}
                            fill="#ef4444"
                            opacity={0.05}
                        />
                        <line
                            x1={x(mCant)}
                            x2={x(mCant)}
                            y1={pad.t}
                            y2={H - pad.b}
                            stroke="var(--color-edge)"
                            strokeDasharray="4 4"
                        />
                        <line
                            x1={pad.l}
                            x2={W - pad.r}
                            y1={y(mPrecio)}
                            y2={y(mPrecio)}
                            stroke="var(--color-edge)"
                            strokeDasharray="4 4"
                        />
                        <line x1={pad.l} x2={W - pad.r} y1={H - pad.b} y2={H - pad.b} stroke="var(--color-edge)" />
                        <text x={(W + pad.l) / 2} y={H - 6} textAnchor="middle" fontSize={11} className="fill-warm-500">
                            Unidades vendidas →
                        </text>
                        <text
                            x={12}
                            y={(H - pad.b + pad.t) / 2}
                            textAnchor="middle"
                            fontSize={11}
                            className="fill-warm-500"
                            transform={`rotate(-90 12 ${(H - pad.b + pad.t) / 2})`}
                        >
                            Precio promedio →
                        </text>
                        {datos.map((d, i) => {
                            const c = cuadrante(d);
                            const r = 6 + Math.sqrt(d.valor / maxV) * 16;
                            return (
                                <g
                                    key={d.nombre}
                                    onPointerEnter={() => setSobre(i)}
                                    onPointerLeave={() => setSobre(null)}
                                    className="cursor-default"
                                >
                                    <circle
                                        cx={listo ? x(d.cant) : x(0)}
                                        cy={listo ? y(d.precio) : H - pad.b}
                                        r={listo ? r : 0}
                                        fill={c.color}
                                        fillOpacity={sobre === null || sobre === i ? 0.55 : 0.15}
                                        stroke={c.color}
                                        strokeWidth={sobre === i ? 3 : 1.5}
                                        style={{ transition: `all 0.9s cubic-bezier(0.22,1,0.36,1) ${i * 30}ms` }}
                                    />
                                </g>
                            );
                        })}
                    </svg>
                )}
                {sobre !== null && W > 0 && (
                    <div
                        className="pointer-events-none absolute z-10 -translate-x-1/2 -translate-y-full rounded-lg bg-slate-900 px-2.5 py-1.5 text-xs whitespace-nowrap text-white shadow-lg"
                        style={{
                            left: Math.min(Math.max(x(datos[sobre].cant), 80), W - 80),
                            top: y(datos[sobre].precio) - 18,
                        }}
                    >
                        <p className="font-semibold">{datos[sobre].nombre}</p>
                        <p>
                            × {datos[sobre].cant} · {soles(datos[sobre].precio)} c/u
                        </p>
                        <p className="font-bold" style={{ color: cuadrante(datos[sobre]).color }}>
                            {cuadrante(datos[sobre]).nombre}
                        </p>
                    </div>
                )}
            </div>
            <div className="mt-3 grid grid-cols-2 gap-2 @container sm:grid-cols-4">
                {CUADRANTES.map((c, i) => (
                    <div key={c.clave} className="rounded-xl border border-slate-200 px-3 py-2">
                        <p className="flex items-center gap-1.5 text-xs font-bold text-warm-900">
                            <span className="size-2.5 rounded-full" style={{ background: c.color }} />
                            {c.nombre}
                            <span className="ml-auto tabular-nums">{cuenta[i]}</span>
                        </p>
                        <p className="mt-0.5 text-[11px] leading-tight text-warm-500">{c.texto}</p>
                    </div>
                ))}
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Calendario de ventas */

const DIAS = ['L', 'M', 'M', 'J', 'V', 'S', 'D'];

export function Calendario({
    dias,
    color = PALETA[2],
}: {
    dias: { fecha: string; valor: number; pedidos: number }[];
    color?: string;
}) {
    const [sobre, setSobre] = useState<string | null>(null);
    const max = Math.max(...dias.map((d) => d.valor), 1);
    const semanas = useMemo(() => {
        if (!dias.length) return [];
        const primero = (new Date(`${dias[0].fecha}T12:00:00`).getDay() + 6) % 7;
        const celdas: ((typeof dias)[number] | null)[] = [...Array(primero).fill(null), ...dias];
        const filas: ((typeof dias)[number] | null)[][] = [];
        for (let i = 0; i < celdas.length; i += 7) filas.push(celdas.slice(i, i + 7));
        return filas;
    }, [dias]);
    const elegido = dias.find((d) => d.fecha === sobre);
    const mejor = dias.reduce((m, d) => (d.valor > m.valor ? d : m), dias[0] ?? { fecha: '', valor: 0, pedidos: 0 });

    if (dias.every((d) => d.valor === 0)) return <SinDatos />;

    return (
        <div>
            <div className="grid grid-cols-7 gap-1.5">
                {DIAS.map((d, i) => (
                    <span key={i} className="text-center text-[10px] font-semibold text-warm-500">
                        {d}
                    </span>
                ))}
                {semanas.flat().map((d, i) =>
                    d ? (
                        <button
                            key={d.fecha}
                            type="button"
                            onPointerEnter={() => setSobre(d.fecha)}
                            onPointerLeave={() => setSobre(null)}
                            style={{
                                background: d.valor > 0 ? color : undefined,
                                opacity: d.valor > 0 ? 0.2 + (d.valor / max) * 0.8 : 1,
                                animationDelay: `${i * 18}ms`,
                            }}
                            className={cn(
                                'animate-crecer grid aspect-square cursor-default place-items-center rounded-lg text-[11px] font-semibold transition hover:scale-110',
                                d.valor > 0 ? 'text-white' : 'bg-field text-warm-500',
                                d.fecha === mejor.fecha && 'ring-2 ring-amber-400 ring-offset-1',
                            )}
                        >
                            {Number(d.fecha.slice(8))}
                        </button>
                    ) : (
                        <span key={`v${i}`} />
                    ),
                )}
            </div>
            <p className="mt-3 text-center text-xs text-warm-500">
                {elegido ? (
                    <>
                        <b className="text-warm-900">{elegido.fecha.split('-').reverse().slice(0, 2).join('/')}</b>:{' '}
                        {soles(elegido.valor)} · {elegido.pedidos} pedidos
                    </>
                ) : (
                    <>
                        Mejor día:{' '}
                        <b className="text-warm-900">{mejor.fecha.split('-').reverse().slice(0, 2).join('/')}</b> con{' '}
                        {soles(mejor.valor)}
                    </>
                )}
            </p>
        </div>
    );
}

/* ------------------------------------------------------------------ Proporción (barra 100%) */

export function Proporcion({
    partes,
    formato = soles,
    alto = 'h-5',
}: {
    partes: { nombre: string; valor: number; color?: string }[];
    formato?: (v: number) => string;
    alto?: string;
}) {
    const listo = useEntrada(partes);
    const total = partes.reduce((s, p) => s + Math.max(p.valor, 0), 0);
    if (total === 0) return <SinDatos />;

    return (
        <div>
            <div className={cn('flex w-full overflow-hidden rounded-full bg-field', alto)}>
                {partes.map((p, i) => (
                    <div
                        key={p.nombre}
                        title={`${p.nombre}: ${formato(p.valor)}`}
                        className="h-full transition-[width] duration-1000 ease-out first:rounded-l-full last:rounded-r-full hover:brightness-110"
                        style={{
                            width: listo ? `${(Math.max(p.valor, 0) / total) * 100}%` : '0%',
                            background: p.color ?? PALETA[i % PALETA.length],
                            transitionDelay: `${i * 120}ms`,
                        }}
                    />
                ))}
            </div>
            <ul className="mt-4 grid grid-cols-2 gap-x-4 gap-y-2.5">
                {partes.map((p, i) => (
                    <li key={p.nombre} className="flex items-center gap-2 text-sm">
                        <span
                            className="size-2.5 shrink-0 rounded-full"
                            style={{ background: p.color ?? PALETA[i % PALETA.length] }}
                        />
                        <span className="min-w-0 flex-1 truncate text-warm-900">{p.nombre}</span>
                        <span className="text-xs font-bold text-warm-900 tabular-nums">
                            {((Math.max(p.valor, 0) / total) * 100).toFixed(0)}%
                        </span>
                    </li>
                ))}
            </ul>
        </div>
    );
}

/* ------------------------------------------------------------------ Meta del mes */

export function MetaMes({ monto, vendido, hoy }: { monto: number; vendido: number; hoy: Date }) {
    const listo = useEntrada(vendido);
    const diasMes = new Date(hoy.getFullYear(), hoy.getMonth() + 1, 0).getDate();
    const dia = hoy.getDate();
    const avance = monto > 0 ? vendido / monto : 0;
    const proyeccion = (vendido / dia) * diasMes;
    const esperado = dia / diasMes;
    const vaBien = proyeccion >= monto;
    const R = 70;
    const L = 2 * Math.PI * R;

    return (
        <div className="flex flex-col items-center">
            <div className="relative size-48">
                <svg viewBox="0 0 180 180" className="size-full -rotate-90">
                    <circle cx={90} cy={90} r={R} fill="none" stroke="var(--color-field, #f1f5f9)" strokeWidth={16} />
                    <circle
                        cx={90}
                        cy={90}
                        r={R}
                        fill="none"
                        stroke="#94a3b8"
                        strokeWidth={2}
                        strokeDasharray={`2 ${L}`}
                        strokeDashoffset={-esperado * L}
                    />
                    <circle
                        cx={90}
                        cy={90}
                        r={R}
                        fill="none"
                        stroke={vaBien ? '#10b981' : PALETA[0]}
                        strokeWidth={16}
                        strokeLinecap="round"
                        strokeDasharray={L}
                        strokeDashoffset={listo ? L * (1 - Math.min(avance, 1)) : L}
                        style={{ transition: 'stroke-dashoffset 1.4s cubic-bezier(0.22,1,0.36,1)' }}
                    />
                </svg>
                <div className="absolute inset-0 grid place-items-center text-center">
                    <div>
                        <p className="font-display text-3xl font-bold text-warm-900 tabular-nums">
                            <Contador valor={avance * 100} formato={(v) => `${v.toFixed(0)}%`} />
                        </p>
                        <p className="text-[11px] text-warm-500">de {solesCorto(monto)}</p>
                    </div>
                </div>
            </div>
            <div className="mt-2 grid w-full grid-cols-2 gap-2 text-center">
                <div className="rounded-xl bg-field px-2 py-2">
                    <p className="text-[11px] text-warm-500">Vendido</p>
                    <p className="text-sm font-bold text-warm-900 tabular-nums">{solesCorto(vendido)}</p>
                </div>
                <div className="rounded-xl bg-field px-2 py-2">
                    <p className="text-[11px] text-warm-500">Al cierre irías</p>
                    <p className={cn('text-sm font-bold tabular-nums', vaBien ? 'text-emerald-600' : 'text-amber-600')}>
                        {solesCorto(proyeccion)}
                    </p>
                </div>
            </div>
            <p className={cn('mt-2 text-center text-xs font-semibold', vaBien ? 'text-emerald-600' : 'text-amber-600')}>
                {vaBien
                    ? '¡A este ritmo cumples la meta!'
                    : `Faltan ${soles(Math.max(monto - vendido, 0))} · ${diasMes - dia} días`}
            </p>
        </div>
    );
}

/* ------------------------------------------------------------------ Plano de mesas */

const ESTADOS_MESA: Record<string, { nombre: string; clase: string }> = {
    libre: { nombre: 'Libre', clase: 'bg-emerald-500/15 text-emerald-700 ring-emerald-500/30' },
    ocupada: { nombre: 'Ocupada', clase: 'bg-orange-500 text-white ring-orange-500 shadow-md shadow-orange-500/30' },
    reservada: { nombre: 'Reservada', clase: 'bg-violet-500/20 text-violet-700 ring-violet-500/40' },
};

export function Plano({ mesas }: { mesas: { numero: string; estado: string; area: string; capacidad: number }[] }) {
    const areas = useMemo(() => {
        const m = new Map<string, typeof mesas>();
        mesas.forEach((x) => m.set(x.area, [...(m.get(x.area) ?? []), x]));
        return [...m.entries()];
    }, [mesas]);

    if (!mesas.length) return <SinDatos texto="Aún no hay mesas en esta sucursal." />;

    let i = 0;
    return (
        <div className="space-y-4">
            {areas.map(([area, lista]) => (
                <div key={area}>
                    <p className="mb-2 text-[11px] font-semibold tracking-wide text-warm-500 uppercase">
                        {area} · {lista.filter((m) => m.estado === 'ocupada').length}/{lista.length} ocupadas
                    </p>
                    <div className="grid grid-cols-[repeat(auto-fill,minmax(3.25rem,1fr))] gap-2">
                        {lista.map((m) => (
                            <div
                                key={m.numero}
                                title={`Mesa ${m.numero} · ${ESTADOS_MESA[m.estado]?.nombre ?? m.estado} · ${m.capacidad} personas`}
                                style={{ animationDelay: `${i++ * 25}ms` }}
                                className={cn(
                                    'animate-crecer relative grid aspect-square place-items-center rounded-xl text-sm font-bold ring-1 transition hover:scale-110',
                                    ESTADOS_MESA[m.estado]?.clase ?? 'bg-field text-warm-500 ring-slate-200',
                                )}
                            >
                                {m.numero}
                                {m.estado === 'ocupada' && (
                                    <span className="absolute -top-1 -right-1 flex size-2.5">
                                        <span className="absolute inline-flex size-full animate-ping rounded-full bg-orange-400 opacity-75" />
                                        <span className="relative inline-flex size-2.5 rounded-full bg-orange-300" />
                                    </span>
                                )}
                            </div>
                        ))}
                    </div>
                </div>
            ))}
            <div className="flex flex-wrap gap-3 border-t border-slate-200 pt-3 text-xs text-warm-500">
                {Object.entries(ESTADOS_MESA).map(([k, v]) => (
                    <span key={k} className="flex items-center gap-1.5">
                        <span className={cn('size-3 rounded ring-1', v.clase)} />
                        {v.nombre}
                    </span>
                ))}
            </div>
        </div>
    );
}

/* ------------------------------------------------------------------ Pedidos que esperan */

const TIPO_PEDIDO: Record<string, string> = { mesa: 'Mesa', llevar: 'Para llevar', delivery: 'Delivery' };

export function Esperando({
    pedidos,
}: {
    pedidos: { id: number; tipo: string; mesa: string | null; total: string | number; desde: string; platos: number }[];
}) {
    const [ahora, setAhora] = useState(() => Date.now());
    useEffect(() => {
        const id = setInterval(() => setAhora(Date.now()), 15_000);
        return () => clearInterval(id);
    }, []);

    if (!pedidos.length) return <SinDatos texto="No hay pedidos abiertos. ¡Todo al día!" />;

    const minutos = pedidos.map((p) => Math.max(0, Math.round((ahora - new Date(p.desde).getTime()) / 60000)));
    const max = Math.max(...minutos, 30);

    return (
        <ul className="space-y-2.5">
            {pedidos.map((p, i) => {
                const m = minutos[i];
                const color = m >= 45 ? '#ef4444' : m >= 25 ? '#f59e0b' : '#10b981';
                return (
                    <li key={p.id} style={{ animationDelay: `${i * 60}ms` }} className="animate-subir">
                        <div className="flex items-center gap-2 text-sm">
                            <span
                                className="grid size-8 shrink-0 place-items-center rounded-lg text-xs font-bold text-white"
                                style={{ background: color }}
                            >
                                {p.mesa ?? '#'}
                            </span>
                            <div className="min-w-0 flex-1">
                                <p className="truncate font-semibold text-warm-900">
                                    {p.mesa ? `Mesa ${p.mesa}` : (TIPO_PEDIDO[p.tipo] ?? p.tipo)}
                                    <span className="font-normal text-warm-500"> · {p.platos} platos</span>
                                </p>
                                <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-field">
                                    <div
                                        className="h-full rounded-full transition-[width] duration-1000"
                                        style={{ width: `${(m / max) * 100}%`, background: color }}
                                    />
                                </div>
                            </div>
                            <div className="text-right">
                                <p className="text-sm font-bold tabular-nums" style={{ color }}>
                                    {m >= 60 ? `${Math.floor(m / 60)}h ${m % 60}m` : `${m} min`}
                                </p>
                                <p className="text-[11px] text-warm-500 tabular-nums">{soles(Number(p.total))}</p>
                            </div>
                        </div>
                    </li>
                );
            })}
        </ul>
    );
}

/* ------------------------------------------------------------------ Lista con barra (alertas) */

export function Barritas({
    filas,
    vacio,
}: {
    filas: { nombre: string; detalle: ReactNode; avance: number; color: string; icono?: ReactNode }[];
    vacio: string;
}) {
    const listo = useEntrada(filas);
    if (!filas.length) return <SinDatos texto={vacio} />;
    return (
        <ul className="space-y-3">
            {filas.map((f, i) => (
                <li key={f.nombre} className="text-sm">
                    <div className="flex items-center gap-2">
                        {f.icono}
                        <span className="min-w-0 flex-1 truncate font-semibold text-warm-900">{f.nombre}</span>
                        <span className="shrink-0 text-xs text-warm-500">{f.detalle}</span>
                    </div>
                    <div className="mt-1 h-1.5 overflow-hidden rounded-full bg-field">
                        <div
                            className="h-full rounded-full transition-[width] duration-1000 ease-out"
                            style={{
                                width: listo ? `${Math.min(Math.max(f.avance, 0.03), 1) * 100}%` : '0%',
                                background: f.color,
                                transitionDelay: `${i * 80}ms`,
                            }}
                        />
                    </div>
                </li>
            ))}
        </ul>
    );
}

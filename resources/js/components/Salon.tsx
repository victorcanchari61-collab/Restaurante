import { Users } from 'lucide-react';
import type { CSSProperties, PointerEvent, ReactNode } from 'react';
import { cn } from '@/components/ui/cn';

export type EstadoMesa = 'libre' | 'ocupada' | 'reservada' | 'por_cobrar';

export interface Mesa {
    id: number;
    area_id: number;
    numero: string;
    capacidad: number;
    forma: 'cuadrada' | 'rectangular' | 'redonda';
    posicion_x: number;
    posicion_y: number;
    estado: EstadoMesa;
    /** La mesa principal del grupo cuando está junta con otras; null si está sola. */
    unida_a: number | null;
}

export interface Area {
    id: number;
    nombre: string;
    orden: number;
    activo: boolean;
    mesas: Mesa[] | null;
    /** Un salón privado se reserva entero, con su aforo; alquiler y consumo mínimo son opcionales. */
    privado?: boolean;
    capacidad?: number | null;
    alquiler?: string | null;
    consumo_minimo?: string | null;
    /** El área que la agrupa ("Piso 2" de sus salones). */
    padre_id?: number | null;
    padre?: { id: number; nombre: string } | null;
}

// Mismas medidas que el servidor (mesaposiciones.AnchoPlano / AltoPlano). LADO incluye las sillas.
export const ANCHO = 1000;
export const ALTO = 600;
export const LADO = 90;

export const FORMAS: Record<Mesa['forma'], string> = {
    cuadrada: 'Cuadrada',
    rectangular: 'Rectangular',
    redonda: 'Redonda',
};

/** Ancho de la mesa en el plano (con sus sillas): la rectangular ocupa dos cuadros. */
export const anchoDe = (forma: Mesa['forma']) => (forma === 'rectangular' ? LADO * 2 : LADO);

export const estadosMesa: Record<EstadoMesa, { label: string; mesa: string; punto: string; silla: string }> = {
    libre: {
        label: 'Libre',
        mesa: 'bg-emerald-50 border-emerald-400 text-emerald-800',
        punto: 'bg-emerald-500',
        silla: 'bg-emerald-200',
    },
    ocupada: {
        label: 'Ocupada',
        mesa: 'bg-rose-50 border-rose-400 text-rose-800',
        punto: 'bg-rose-500',
        silla: 'bg-rose-300',
    },
    reservada: {
        label: 'Reservada',
        mesa: 'bg-amber-50 border-amber-400 text-amber-800',
        punto: 'bg-amber-500',
        silla: 'bg-amber-200',
    },
    por_cobrar: {
        label: 'Por cobrar',
        mesa: 'bg-sky-50 border-sky-400 text-sky-800',
        punto: 'bg-sky-500',
        silla: 'bg-sky-200',
    },
};

const MAX_SILLAS = 12;
// En unidades del plano: el lado de una silla y el espacio que dejan alrededor de la mesa.
const SILLA = 13.5;
const BORDE = 15;

/** Cuántas sillas van en cada lado: arriba, derecha, abajo, izquierda. */
function porLado(n: number, forma: Mesa['forma']) {
    if (forma === 'rectangular') {
        const costado = n >= 12 ? 2 : n >= 6 ? 1 : 0;
        const resto = n - costado * 2;
        return [Math.ceil(resto / 2), costado, Math.floor(resto / 2), costado];
    }
    const lados = [0, 0, 0, 0];
    for (let i = 0; i < n; i++) lados[[0, 2, 1, 3][i % 4]]++;
    return lados;
}

// Reparte las sillas alrededor de una mesa de `ancho` x LADO: por lados, o en círculo si es redonda.
function sillas(capacidad: number, forma: Mesa['forma'], ancho: number): CSSProperties[] {
    const n = Math.min(capacidad, MAX_SILLAS);
    const pct = (v: number, total: number) => `${(v / total) * 100}%`;
    const caja = (x: number, y: number): CSSProperties => ({
        left: pct(x - SILLA / 2, ancho),
        top: pct(y - SILLA / 2, LADO),
        width: pct(SILLA, ancho),
        height: pct(SILLA, LADO),
    });

    if (forma === 'redonda') {
        const radio = LADO / 2 - SILLA / 2 - 0.5;
        return Array.from({ length: n }, (_, i) => {
            const angulo = (2 * Math.PI * i) / n - Math.PI / 2;
            return caja(ancho / 2 + radio * Math.cos(angulo), LADO / 2 + radio * Math.sin(angulo));
        });
    }

    const [arriba, derecha, abajo, izquierda] = porLado(n, forma);
    const repartir = (k: number, largo: number) => Array.from({ length: k }, (_, j) => ((j + 1) / (k + 1)) * largo);
    const medio = SILLA / 2;
    return [
        ...repartir(arriba, ancho).map((x) => caja(x, medio)),
        ...repartir(derecha, LADO).map((y) => caja(ancho - medio, y)),
        ...repartir(abajo, ancho).map((x) => caja(x, LADO - medio)),
        ...repartir(izquierda, LADO).map((y) => caja(medio, y)),
    ];
}

interface Props {
    mesa: Mesa;
    x?: number;
    y?: number;
    detalle?: ReactNode;
    className?: string;
    onClick?: () => void;
    onPointerDown?: (e: PointerEvent<HTMLButtonElement>) => void;
    onPointerMove?: (e: PointerEvent<HTMLButtonElement>) => void;
    onPointerUp?: (e: PointerEvent<HTMLButtonElement>) => void;
}

export function MesaEnPlano({ mesa, x = mesa.posicion_x, y = mesa.posicion_y, detalle, className, ...eventos }: Props) {
    const estado = estadosMesa[mesa.estado] ?? estadosMesa.libre;
    const ancho = anchoDe(mesa.forma);

    return (
        <div
            className="absolute"
            style={{
                left: `${(x / ANCHO) * 100}%`,
                top: `${(y / ALTO) * 100}%`,
                width: `${(ancho / ANCHO) * 100}%`,
                height: `${(LADO / ALTO) * 100}%`,
            }}
        >
            {sillas(mesa.capacidad, mesa.forma, ancho).map((style, i) => (
                <span
                    key={i}
                    aria-hidden="true"
                    className={cn('pointer-events-none absolute rounded-[30%]', estado.silla)}
                    style={style}
                />
            ))}
            <button
                type="button"
                {...eventos}
                aria-label={`Mesa ${mesa.numero}, ${estado.label}`}
                style={{
                    left: `${(BORDE / ancho) * 100}%`,
                    right: `${(BORDE / ancho) * 100}%`,
                    top: `${(BORDE / LADO) * 100}%`,
                    bottom: `${(BORDE / LADO) * 100}%`,
                }}
                className={cn(
                    'absolute flex flex-col items-center justify-center border-2 font-semibold shadow-sm transition-shadow',
                    mesa.forma === 'redonda' ? 'rounded-full' : 'rounded-lg',
                    estado.mesa,
                    className,
                )}
            >
                <span className="text-sm leading-none sm:text-base">{mesa.numero}</span>
                <span className="mt-0.5 flex items-center gap-0.5 text-[9px] font-medium opacity-75 sm:text-[11px]">
                    {detalle ?? (
                        <>
                            <Users className="h-2.5 w-2.5 sm:h-3 sm:w-3" /> {mesa.capacidad}
                        </>
                    )}
                </span>
            </button>
        </div>
    );
}

export function LeyendaEstados({
    mesas,
    estados = Object.keys(estadosMesa) as EstadoMesa[],
}: {
    mesas: Mesa[];
    estados?: EstadoMesa[];
}) {
    return (
        <>
            {estados.map((estado) => (
                <span key={estado} className="flex items-center gap-1.5">
                    <span className={cn('h-2.5 w-2.5 rounded-full', estadosMesa[estado].punto)} />
                    {estadosMesa[estado].label}: <strong>{mesas.filter((m) => m.estado === estado).length}</strong>
                </span>
            ))}
        </>
    );
}

/**
 * Las mesas juntas, unidas en el plano por una línea punteada desde la principal.
 * `posicion` da dónde se dibuja cada mesa (la que se arrastra va donde está el mouse).
 */
export function UnionesEnPlano({
    mesas,
    posicion = (m) => ({ x: m.posicion_x, y: m.posicion_y }),
}: {
    mesas: Mesa[];
    posicion?: (m: Mesa) => { x: number; y: number };
}) {
    const porId = new Map(mesas.map((m) => [m.id, m]));
    const centro = (m: Mesa) => {
        const { x, y } = posicion(m);
        return { x: x + anchoDe(m.forma) / 2, y: y + LADO / 2 };
    };
    const uniones = mesas.flatMap((m) => {
        const principal = m.unida_a ? porId.get(m.unida_a) : undefined;
        return principal ? [{ id: m.id, desde: centro(principal), hasta: centro(m) }] : [];
    });
    if (uniones.length === 0) return null;

    return (
        <svg
            aria-hidden="true"
            viewBox={`0 0 ${ANCHO} ${ALTO}`}
            preserveAspectRatio="none"
            className="pointer-events-none absolute inset-0 h-full w-full"
        >
            {uniones.map((u) => (
                <line
                    key={u.id}
                    x1={u.desde.x}
                    y1={u.desde.y}
                    x2={u.hasta.x}
                    y2={u.hasta.y}
                    stroke="#64748b"
                    strokeWidth={10}
                    strokeOpacity={0.25}
                    strokeLinecap="round"
                    strokeDasharray="4 14"
                    vectorEffect="non-scaling-stroke"
                />
            ))}
        </svg>
    );
}

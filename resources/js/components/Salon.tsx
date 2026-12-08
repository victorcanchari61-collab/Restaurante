import { Users } from 'lucide-react';
import type { CSSProperties, PointerEvent, ReactNode } from 'react';
import { cn } from '@/components/ui/cn';

export type EstadoMesa = 'libre' | 'ocupada' | 'reservada' | 'por_cobrar';

export interface Mesa {
    id: number;
    area_id: number;
    numero: string;
    capacidad: number;
    forma: 'cuadrada' | 'redonda';
    posicion_x: number;
    posicion_y: number;
    estado: EstadoMesa;
}

export interface Area {
    id: number;
    nombre: string;
    orden: number;
    activo: boolean;
    mesas: Mesa[] | null;
}

// Mismas medidas que el servidor (mesaposiciones.AnchoPlano / AltoPlano). LADO incluye las sillas.
export const ANCHO = 1000;
export const ALTO = 600;
export const LADO = 90;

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
const SILLA = 15;

// Reparte las sillas alrededor de la mesa: por lados si es cuadrada, en círculo si es redonda.
function sillas(capacidad: number, forma: Mesa['forma']): CSSProperties[] {
    const n = Math.min(capacidad, MAX_SILLAS);
    const medio = SILLA / 2;

    if (forma === 'redonda') {
        return Array.from({ length: n }, (_, i) => {
            const angulo = (2 * Math.PI * i) / n - Math.PI / 2;
            return { left: `${50 + 42 * Math.cos(angulo) - medio}%`, top: `${50 + 42 * Math.sin(angulo) - medio}%` };
        });
    }

    const porLado = [0, 0, 0, 0];
    for (let i = 0; i < n; i++) porLado[[0, 2, 3, 1][i % 4]]++;

    return porLado.flatMap((cantidad, lado) =>
        Array.from({ length: cantidad }, (_, j) => {
            const t = `${((j + 1) / (cantidad + 1)) * 100 - medio}%`;
            const borde = `${100 - SILLA}%`;
            return [
                { left: t, top: 0 },
                { left: borde, top: t },
                { left: t, top: borde },
                { left: 0, top: t },
            ][lado];
        }),
    );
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

    return (
        <div
            className="absolute"
            style={{
                left: `${(x / ANCHO) * 100}%`,
                top: `${(y / ALTO) * 100}%`,
                width: `${(LADO / ANCHO) * 100}%`,
                height: `${(LADO / ALTO) * 100}%`,
            }}
        >
            {sillas(mesa.capacidad, mesa.forma).map((style, i) => (
                <span
                    key={i}
                    aria-hidden="true"
                    className={cn('pointer-events-none absolute rounded-[30%]', estado.silla)}
                    style={{ ...style, width: `${SILLA}%`, height: `${SILLA}%` }}
                />
            ))}
            <button
                type="button"
                {...eventos}
                aria-label={`Mesa ${mesa.numero}, ${estado.label}`}
                className={cn(
                    'absolute inset-[17%] flex flex-col items-center justify-center border-2 font-semibold shadow-sm transition-shadow',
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

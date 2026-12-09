import { usePage } from '@inertiajs/react';
import {
    Bell,
    CalendarClock,
    CalendarX,
    CircleAlert,
    CircleCheck,
    ClipboardCheck,
    ClipboardList,
    FileClock,
    FileX,
    Handshake,
    Info,
    PackageMinus,
    Receipt,
    ShieldAlert,
    Store,
    TriangleAlert,
    Wallet,
    Wrench,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { cn } from '@/components/ui/cn';

type Severidad = 'critica' | 'advertencia' | 'info';

export interface Alerta {
    tipo: string;
    severidad: Severidad;
    titulo: string;
    detalle: string;
    cantidad: number;
    link: string;
    sucursal_id: number | null;
    sucursal: string | null;
}

const SEVERIDADES: { id: Severidad; etiqueta: string; color: string; fondo: string }[] = [
    { id: 'critica', etiqueta: 'Críticas', color: 'text-red-600', fondo: 'bg-red-50' },
    { id: 'advertencia', etiqueta: 'Advertencias', color: 'text-amber-600', fondo: 'bg-amber-50' },
    { id: 'info', etiqueta: 'Por resolver', color: 'text-sky-600', fondo: 'bg-sky-50' },
];

const ICONOS: Record<string, LucideIcon> = {
    stock_bajo: PackageMinus,
    lotes_vencidos: CalendarX,
    lotes_por_vencer: CalendarClock,
    caja_sin_cerrar: Wallet,
    por_cobrar_vencidas: Handshake,
    por_pagar_vencidas: Receipt,
    por_pagar_por_vencer: CalendarClock,
    requerimientos: ClipboardCheck,
    toma_en_curso: ClipboardList,
    comprobantes_pendientes: FileClock,
    comprobantes_rechazados: FileX,
    certificado: ShieldAlert,
    mantenimiento_vencido: Wrench,
    mantenimiento_por_vencer: Wrench,
};

const ICONO_SEVERIDAD: Record<Severidad, LucideIcon> = { critica: CircleAlert, advertencia: TriangleAlert, info: Info };

const clave = (a: Alerta) => `${a.tipo}@${a.sucursal_id ?? ''}`;

/**
 * La campana de la barra de arriba: cuántas cosas esperan (en rojo si hay alguna crítica) y,
 * al tocarla, la lista agrupada por severidad con un acceso a la pantalla que lo resuelve.
 * Si con el refresco en vivo aparece algo nuevo, lo avisa una vez.
 */
export default function Alertas({ onIr }: { onIr: (to: string) => void }) {
    const alertas = (usePage().props.alertas as Alerta[] | undefined) ?? [];
    const [abierto, setAbierto] = useState(false);
    const ref = useRef<HTMLDivElement>(null);
    const anteriores = useRef<Map<string, number> | null>(null);

    const total = alertas.reduce((n, a) => n + a.cantidad, 0);
    const hayCritica = alertas.some((a) => a.severidad === 'critica');

    useEffect(() => {
        const previas = anteriores.current;
        anteriores.current = new Map(alertas.map((a) => [clave(a), a.cantidad]));
        if (!previas) return;
        const nueva = alertas.find((a) => a.cantidad > (previas.get(clave(a)) ?? 0));
        if (!nueva) return;
        const donde = nueva.sucursal ? ` · ${nueva.sucursal}` : '';
        window.dispatchEvent(new CustomEvent('toast', { detail: `Nueva alerta: ${nueva.titulo}${donde}` }));
    }, [alertas]);

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e: MouseEvent) => {
            if (!ref.current?.contains(e.target as Node)) setAbierto(false);
        };
        const escape = (e: KeyboardEvent) => {
            if (e.key === 'Escape') setAbierto(false);
        };
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
        };
    }, [abierto]);

    const ir = (to: string) => {
        setAbierto(false);
        onIr(to);
    };

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                onClick={() => setAbierto((v) => !v)}
                aria-haspopup="menu"
                aria-expanded={abierto}
                aria-label={total ? `Alertas: ${total}` : 'Alertas'}
                title="Alertas"
                className="relative flex size-7 cursor-pointer items-center justify-center rounded-full border border-slate-200 bg-white text-slate-500 shadow-sm transition-shadow hover:text-slate-900 hover:shadow-md"
            >
                <Bell size={15} />
                {total > 0 && (
                    <span
                        className={cn(
                            'absolute -top-1.5 -right-1.5 inline-flex h-4 min-w-4 items-center justify-center rounded-full px-1 text-[9px] font-bold text-white',
                            hayCritica ? 'bg-red-600' : 'bg-amber-500',
                        )}
                    >
                        {total > 99 ? '99+' : total}
                    </span>
                )}
            </button>

            {abierto && (
                <div
                    role="menu"
                    className="absolute right-0 top-full z-50 mt-2 w-[min(22rem,calc(100vw-1.5rem))] overflow-hidden rounded-[20px] border border-slate-200 bg-white shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]"
                >
                    <div className="flex items-center justify-between border-b border-slate-200 px-4 py-2.5">
                        <p className="text-sm font-semibold text-slate-900">Alertas</p>
                        {alertas.length > 0 && (
                            <span className="text-[11px] text-slate-500">
                                {alertas.length} {alertas.length === 1 ? 'aviso' : 'avisos'}
                            </span>
                        )}
                    </div>

                    {alertas.length === 0 ? (
                        <div className="flex flex-col items-center gap-2 px-4 py-8 text-center">
                            <CircleCheck size={28} className="text-emerald-500" />
                            <p className="text-sm font-medium text-slate-900">Sin alertas</p>
                        </div>
                    ) : (
                        <div className="max-h-[70vh] overflow-y-auto py-1">
                            {SEVERIDADES.map((s) => {
                                const grupo = alertas.filter((a) => a.severidad === s.id);
                                if (grupo.length === 0) return null;
                                const IconoGrupo = ICONO_SEVERIDAD[s.id];
                                return (
                                    <div key={s.id} className="py-1">
                                        <p
                                            className={cn(
                                                'flex items-center gap-1 px-4 pb-1 pt-1.5 text-[11px] font-semibold uppercase tracking-wide',
                                                s.color,
                                            )}
                                        >
                                            <IconoGrupo size={12} />
                                            {s.etiqueta}
                                        </p>
                                        {grupo.map((a) => (
                                            <FilaAlerta key={clave(a)} alerta={a} severidad={s} onIr={ir} />
                                        ))}
                                    </div>
                                );
                            })}
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

function FilaAlerta({
    alerta,
    severidad,
    onIr,
}: {
    alerta: Alerta;
    severidad: (typeof SEVERIDADES)[number];
    onIr: (to: string) => void;
}) {
    const Icono = ICONOS[alerta.tipo] ?? ICONO_SEVERIDAD[alerta.severidad];
    return (
        <button
            type="button"
            role="menuitem"
            onClick={() => onIr(alerta.link)}
            className="flex w-full cursor-pointer items-start gap-3 px-4 py-2 text-left hover:bg-slate-50"
        >
            <span
                className={cn(
                    'mt-0.5 inline-flex size-8 shrink-0 items-center justify-center rounded-full',
                    severidad.fondo,
                    severidad.color,
                )}
            >
                <Icono size={16} />
            </span>
            <span className="min-w-0 flex-1">
                <span className="flex items-center gap-2">
                    <span className="truncate text-sm font-medium text-slate-900">{alerta.titulo}</span>
                    <span className="ml-auto shrink-0 rounded-full bg-slate-100 px-1.5 text-[11px] font-semibold text-slate-700">
                        {alerta.cantidad}
                    </span>
                </span>
                <span className="block text-xs text-slate-500">{alerta.detalle}</span>
                {alerta.sucursal && (
                    <span className="mt-1 inline-flex max-w-full items-center gap-1 rounded-full bg-primary-600/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide text-primary-700">
                        <Store size={10} className="shrink-0" />
                        <span className="truncate">{alerta.sucursal}</span>
                    </span>
                )}
            </span>
        </button>
    );
}

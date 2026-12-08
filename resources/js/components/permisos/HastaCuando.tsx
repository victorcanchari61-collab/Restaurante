import { CalendarClock, Clock, Infinity as Siempre, Zap } from 'lucide-react';
import { useMemo } from 'react';
import { cn } from '@/components/ui/cn';
import { ALCANCES, type Alcance } from './catalogo';

const ICONOS = { una_vez: Zap, temporal: CalendarClock, permanente: Siempre };

/** "2026-12-08T20:00": hora local, como la de un input datetime-local. */
const aTexto = (d: Date) => {
    const dos = (n: number) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${dos(d.getMonth() + 1)}-${dos(d.getDate())}T${dos(d.getHours())}:${dos(d.getMinutes())}`;
};

const hora = (d: Date) => d.toLocaleTimeString('es-PE', { hour: 'numeric', minute: '2-digit', hour12: true });

/** Hoy a esa hora; si ya pasó, mañana. */
function proxima(h: number, m = 0) {
    const d = new Date();
    d.setHours(h, m, 0, 0);
    if (d.getTime() <= Date.now()) d.setDate(d.getDate() + 1);
    return d;
}

function dentroDe(minutos: number) {
    const d = new Date(Date.now() + minutos * 60_000);
    d.setSeconds(0, 0);
    return d;
}

export const vencida = (valor: string) => !valor || new Date(valor).getTime() <= Date.now();

/** "Vale hasta hoy a las 8:00 p. m. (dentro de 2 h 15 min)". */
function cuandoVence(d: Date) {
    const minutos = Math.round((d.getTime() - Date.now()) / 60_000);
    if (minutos <= 0) return 'Esa hora ya pasó';
    const hoy = new Date();
    const manana = new Date(hoy.getFullYear(), hoy.getMonth(), hoy.getDate() + 1);
    const dia =
        d.toDateString() === hoy.toDateString()
            ? 'hoy'
            : d.toDateString() === manana.toDateString()
              ? 'mañana'
              : d.toLocaleDateString('es-PE', { weekday: 'long', day: 'numeric', month: 'short' });
    const h = Math.floor(minutos / 60);
    const m = minutos % 60;
    const falta = h > 0 ? `${h} h${m ? ` ${m} min` : ''}` : `${m} min`;
    return `Vale hasta ${dia} a las ${hora(d)} (dentro de ${falta})`;
}

/** Una vez, hasta una hora o para siempre; con atajos de hora en un clic. */
export default function HastaCuando({
    alcance,
    onAlcance,
    expira,
    onExpira,
}: {
    alcance: Alcance;
    onAlcance: (a: Alcance) => void;
    expira: string;
    onExpira: (v: string) => void;
}) {
    // Se calculan al abrir: "1 hora" es desde ahora.
    const atajos = useMemo(
        () => [
            { etiqueta: '1 hora', fecha: dentroDe(60) },
            { etiqueta: '2 horas', fecha: dentroDe(120) },
            { etiqueta: `Hasta las ${hora(proxima(15))}`, fecha: proxima(15) },
            { etiqueta: `Hasta las ${hora(proxima(23))}`, fecha: proxima(23) },
            { etiqueta: 'Fin del día', fecha: proxima(23, 59) },
        ],
        [],
    );
    const ayuda = ALCANCES.find((a) => a.clave === alcance)?.ayuda;
    const fecha = expira ? new Date(expira) : null;

    return (
        <div className="space-y-3">
            <div>
                <p className="mb-1.5 text-sm font-semibold text-gray-700">¿Hasta cuándo?</p>
                <div className="grid gap-2 sm:grid-cols-3">
                    {ALCANCES.map((a) => {
                        const Icono = ICONOS[a.clave];
                        return (
                            <button
                                key={a.clave}
                                type="button"
                                onClick={() => onAlcance(a.clave)}
                                className={cn(
                                    'flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-sm transition-colors',
                                    alcance === a.clave
                                        ? 'border-primary-600 bg-primary-50 font-semibold text-primary-700'
                                        : 'border-gray-200 text-gray-600 hover:bg-gray-50',
                                )}
                            >
                                <Icono className="h-4 w-4" />
                                {a.nombre}
                            </button>
                        );
                    })}
                </div>
                <p className="mt-1.5 text-xs text-gray-500">{ayuda}</p>
            </div>

            {alcance === 'temporal' && (
                <div className="space-y-2">
                    <div className="flex flex-wrap gap-1.5">
                        {atajos.map((a) => (
                            <button
                                key={a.etiqueta}
                                type="button"
                                onClick={() => onExpira(aTexto(a.fecha))}
                                className={cn(
                                    'cursor-pointer rounded-full border px-3 py-1.5 text-xs font-semibold transition-colors',
                                    expira === aTexto(a.fecha)
                                        ? 'border-transparent bg-primary-600 text-white'
                                        : 'border-gray-200 bg-white text-gray-600 hover:bg-gray-50',
                                )}
                            >
                                {a.etiqueta}
                            </button>
                        ))}
                    </div>
                    <input
                        type="datetime-local"
                        value={expira}
                        min={aTexto(new Date())}
                        onChange={(e) => onExpira(e.target.value)}
                        className="h-9 rounded-lg border border-gray-200 px-3 text-sm"
                    />
                    {fecha && (
                        <p
                            className={cn(
                                'flex items-center gap-1.5 text-xs font-medium',
                                vencida(expira) ? 'text-red-600' : 'text-gray-500',
                            )}
                        >
                            <Clock className="h-3.5 w-3.5" />
                            {cuandoVence(fecha)}
                        </p>
                    )}
                </div>
            )}
        </div>
    );
}

/** El valor del input, como fecha ISO para el servidor. */
export const expiraISO = (alcance: Alcance, expira: string) =>
    alcance === 'temporal' && expira ? new Date(expira).toISOString() : null;

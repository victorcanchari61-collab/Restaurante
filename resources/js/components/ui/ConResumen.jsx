import { useState } from 'react';
import { cn } from './cn';
import { FiltroTarjetaContexto } from './filtroTarjeta';
import Reparto from './Reparto';

/**
 * Una tabla (o un reporte) con sus tarjetas informativas en una columna al
 * costado. En pantallas angostas las tarjetas pasan arriba, repartidas en filas.
 * Tocar una tarjeta filtra la tabla; tocarla otra vez quita el filtro.
 *
 *   cifras   — { tarjetas, reparto }, lo que devuelven las funciones de lib/resumenes
 *   cargando — mientras llegan los datos las cifras se muestran como "—"
 *   tarjetas — tarjetas propias, en vez de `cifras`
 *   ancho    — el de la columna, para tarjetas más cargadas
 */
export default function ConResumen({ cifras, cargando = false, tarjetas, ancho = 'xl:w-64', className, children }) {
    // Se recuerda por su nombre: el filtro sale siempre de las cifras de ahora.
    const [elegida, setElegida] = useState(null);
    const activa = cifras?.tarjetas.find((c) => c.filtro && c.label === elegida) ?? null;
    const filtro = activa
        ? { etiqueta: activa.label, aviso: activa.aviso, coincide: activa.filtro, quitar: () => setElegida(null) }
        : null;

    /** Qué pasa al tocar una tarjeta; nada si no tiene qué hacer. */
    const alPulsar = (c) => {
        if (cargando) return undefined;
        if (c.accion) return c.accion;
        if (c.filtro) return () => setElegida(c === activa ? null : c.label);
        if (c.todas && activa) return () => setElegida(null);
        return undefined;
    };

    return (
        <div className={cn('flex flex-col gap-4 xl:flex-row', className)}>
            <aside aria-label="Resumen" className={cn('xl:relative xl:order-last xl:shrink-0', ancho)}>
                {/* Suelta del flujo en pantallas anchas: el alto lo marca la tabla, no las tarjetas. */}
                <div className="grid grid-cols-2 gap-2.5 sm:grid-cols-[repeat(auto-fit,minmax(13rem,1fr))] xl:absolute xl:inset-0 xl:flex xl:flex-col xl:overflow-y-auto xl:pb-1 xl:[&>*]:shrink-0">
                    {tarjetas ?? (
                        <>
                            {cifras?.tarjetas.map((c) => (
                                <TarjetaResumen
                                    key={c.label}
                                    {...c}
                                    cargando={cargando}
                                    elegida={c.filtro ? c === activa : undefined}
                                    onClick={alPulsar(c)}
                                />
                            ))}
                            {cifras?.reparto && <Reparto {...cifras.reparto} cargando={cargando} />}
                        </>
                    )}
                </div>
            </aside>
            <div className="min-w-0 flex-1">
                <FiltroTarjetaContexto.Provider value={filtro}>{children}</FiltroTarjetaContexto.Provider>
            </div>
        </div>
    );
}

/** El color de una tarjeta según lo que cuenta. */
const TONOS = {
    neutro: { franja: 'bg-slate-400', chip: 'bg-slate-100 text-slate-600' },
    modulo: { franja: 'bg-primary-600', chip: 'bg-primary-600/10 text-primary-700' },
    verde: { franja: 'bg-emerald-500', chip: 'bg-emerald-50 text-emerald-700' },
    ambar: { franja: 'bg-amber-500', chip: 'bg-amber-50 text-amber-700' },
    rojo: { franja: 'bg-rose-500', chip: 'bg-rose-50 text-rose-700' },
};

/**
 * Una cifra con su icono. Con `parte` (de 0 a 1) dice además qué porcentaje del
 * total es, con una barra al pie. Con `onClick` es un botón; `elegida` marca la
 * que está filtrando la tabla.
 */
export function TarjetaResumen({
    label,
    valor,
    icono: Icono,
    tono = 'neutro',
    parte,
    cargando = false,
    elegida,
    /** Qué hace al tocarla, si no es filtrar la tabla. */
    ayuda,
    onClick,
}) {
    const estilo = TONOS[tono] ?? TONOS.neutro;
    const pct = parte === undefined || cargando ? null : Math.round(Math.min(1, Math.max(0, parte)) * 100);
    const Caja = onClick ? 'button' : 'div';

    return (
        <Caja
            {...(onClick && {
                type: 'button',
                onClick,
                'aria-pressed': elegida,
                title: ayuda ?? (elegida ? 'Quitar el filtro' : `Ver en la tabla: ${label}`),
            })}
            className={cn(
                'group relative block w-full overflow-hidden rounded-xl border bg-white text-left shadow-sm transition',
                elegida ? 'border-primary-600 ring-2 ring-primary-600' : 'border-edge',
                onClick &&
                    'cursor-pointer hover:-translate-y-px hover:shadow-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary-600',
            )}
        >
            <span aria-hidden="true" className={cn('absolute inset-y-0 left-0 w-1', estilo.franja)} />

            <span className="flex items-center gap-3 py-2.5 pl-4 pr-3">
                {Icono && (
                    <span
                        className={cn(
                            'grid h-10 w-10 shrink-0 place-items-center rounded-xl transition-transform group-hover:scale-105',
                            elegida ? 'bg-primary-600 text-white' : estilo.chip,
                        )}
                    >
                        <Icono aria-hidden="true" className="h-5 w-5" />
                    </span>
                )}
                <span className="block min-w-0 flex-1">
                    <span className="block truncate text-xs font-medium text-warm-500">{label}</span>
                    {/* Si la cifra no deja sitio, el porcentaje baja: nunca se recorta. */}
                    <span className="flex flex-wrap items-center justify-between gap-x-2">
                        <span className="truncate text-lg font-extrabold leading-tight tracking-tight text-warm-900 tabular-nums">
                            {cargando ? '—' : valor}
                        </span>
                        {pct !== null && (
                            <span
                                className={cn('shrink-0 rounded-full px-1.5 py-0.5 text-[10px] font-bold', estilo.chip)}
                            >
                                {pct}%
                            </span>
                        )}
                    </span>
                </span>
            </span>

            {pct !== null && (
                <span aria-hidden="true" className="block h-1 bg-slate-100">
                    <span
                        className={cn('block h-full transition-[width] duration-500', estilo.franja)}
                        style={{ width: `${pct}%` }}
                    />
                </span>
            )}
        </Caja>
    );
}

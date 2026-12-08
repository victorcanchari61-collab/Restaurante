import { ChevronLeft, ChevronRight } from 'lucide-react';
import { cn } from '../cn';
import { numerosDePagina } from './utilidades';

function Flecha({ onClick, disabled, etiqueta, children }) {
    return (
        <button
            type="button"
            onClick={onClick}
            disabled={disabled}
            aria-label={etiqueta}
            title={etiqueta}
            className={cn(
                'inline-flex size-8 cursor-pointer items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-500 transition-colors',
                'hover:border-slate-300 hover:text-slate-900',
                'disabled:cursor-not-allowed disabled:bg-transparent disabled:opacity-40 disabled:hover:border-slate-200 disabled:hover:text-slate-500',
            )}
        >
            {children}
        </button>
    );
}

/** Los números en una caja, como las pestañas: la página actual se marca en azul. */
export default function Paginacion({ pagina, total, onIr }) {
    return (
        <nav
            aria-label="Paginación"
            className="flex items-center gap-1 rounded-xl border border-slate-200 bg-slate-200/70 p-1"
        >
            <Flecha onClick={() => onIr(pagina - 1)} disabled={pagina === 1} etiqueta="Anterior">
                <ChevronLeft size={15} />
            </Flecha>

            {numerosDePagina(pagina, total).map((n, i) =>
                n === '...' ? (
                    <span
                        key={`puntos-${i}`}
                        className="inline-flex h-8 min-w-6 items-end justify-center pb-1.5 text-slate-400"
                    >
                        …
                    </span>
                ) : (
                    <button
                        key={n}
                        type="button"
                        onClick={() => onIr(n)}
                        aria-current={n === pagina ? 'page' : undefined}
                        className={cn(
                            'inline-flex h-8 min-w-8 cursor-pointer items-center justify-center rounded-lg border px-2 text-[13px] tabular-nums transition-colors',
                            n === pagina
                                ? 'border-primary-600 bg-primary-100 font-semibold text-primary-700 ring-1 ring-primary-600'
                                : 'border-slate-200 bg-white font-medium text-slate-500 hover:border-slate-300 hover:text-slate-900',
                        )}
                    >
                        {n}
                    </button>
                ),
            )}

            <Flecha onClick={() => onIr(pagina + 1)} disabled={pagina === total} etiqueta="Siguiente">
                <ChevronRight size={15} />
            </Flecha>
        </nav>
    );
}

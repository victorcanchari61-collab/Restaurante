import { cn } from './cn';

/**
 * Pestañas de la parte de arriba de un modal: botones juntos dentro de un recuadro, la elegida
 * resaltada. `badge` muestra un número o monto al lado de la etiqueta.
 */
export default function PestanasModal({ items = [], value, onChange, className }) {
    return (
        <div
            role="tablist"
            className={cn(
                'inline-flex max-w-full gap-1 overflow-x-auto rounded-xl border border-slate-200 bg-slate-50 p-1',
                className,
            )}
        >
            {items.map((item) => {
                const Icon = item.icon;
                const active = item.key === value;

                return (
                    <button
                        key={item.key}
                        type="button"
                        role="tab"
                        aria-selected={active}
                        onClick={() => onChange(item.key)}
                        className={cn(
                            'flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-lg px-3.5 text-sm font-medium transition',
                            active
                                ? 'bg-white font-semibold text-primary-700 shadow-sm ring-2 ring-primary-600/40'
                                : 'text-slate-500 hover:bg-white hover:text-slate-800',
                        )}
                    >
                        {Icon && <Icon className="h-4 w-4" />}
                        {item.label}
                        {item.badge ? (
                            <span
                                className={cn(
                                    'rounded-full px-1.5 text-xs font-semibold',
                                    active ? 'bg-primary-600/10 text-primary-700' : 'bg-slate-200 text-slate-600',
                                )}
                            >
                                {item.badge}
                            </span>
                        ) : null}
                    </button>
                );
            })}
        </div>
    );
}

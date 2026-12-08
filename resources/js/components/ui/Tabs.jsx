import { cn } from './cn';

/** Pestañas de una vista, como botones sueltos; `extra` va a la derecha, en la misma fila (el botón de crear, un buscador…). */
export default function Tabs({ items = [], value, onChange, color = 'primary', extra }) {
    const activeColor = {
        primary: 'border-primary-600/40 text-primary-700 ring-primary-600/15',
        amber: 'border-amber-500/50 text-amber-700 ring-amber-500/15',
        blue: 'border-blue-600/40 text-blue-700 ring-blue-600/15',
        green: 'border-green-600/40 text-green-700 ring-green-600/15',
        red: 'border-red-600/40 text-red-700 ring-red-600/15',
    }[color];

    return (
        <div className="flex flex-wrap items-center justify-between gap-3">
            <div role="tablist" className="flex min-w-0 gap-2 overflow-x-auto">
                {items.map((item) => {
                    const Icon = item.icon;
                    const active = item.key === value;

                    return (
                        <button
                            key={item.key}
                            type="button"
                            role="tab"
                            aria-selected={active}
                            data-pestana={item.label}
                            onClick={() => onChange(item.key)}
                            className={cn(
                                'flex h-9 shrink-0 cursor-pointer items-center gap-2 rounded-lg border bg-white px-3.5 text-sm font-medium transition',
                                active
                                    ? cn('font-semibold shadow-sm ring-2', activeColor)
                                    : 'border-slate-200 text-slate-500 hover:border-slate-300 hover:text-slate-800',
                            )}
                        >
                            {Icon && <Icon className="h-4 w-4" />}
                            {item.label}
                            {item.badge ? (
                                <span className="rounded-full bg-slate-100 px-1.5 text-xs font-semibold text-slate-600">
                                    {item.badge}
                                </span>
                            ) : null}
                        </button>
                    );
                })}
            </div>
            {extra && (
                <div data-acciones-cabecera className="flex shrink-0 items-center gap-2">
                    {extra}
                </div>
            )}
        </div>
    );
}

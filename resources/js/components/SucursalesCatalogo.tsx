import { router, usePage } from '@inertiajs/react';
import { ChevronDown, Store } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Badge, SearchSelect } from '@/components/ui';
import { cn } from '@/components/ui/cn';

// Insumos, proveedores y cupones son un catálogo de la empresa asignado a las sucursales que lo usan.

export interface SucursalCatalogo {
    id: number;
    nombre: string;
}

interface CampoProps {
    sucursales: SucursalCatalogo[];
    value: number[];
    onChange: (ids: number[]) => void;
    error?: string;
}

/** Marca a qué sucursales queda asignado el registro. */
export function SucursalesCampo({ sucursales, value, onChange, error }: CampoProps) {
    return (
        <div>
            <p className="mb-1.5 text-sm font-medium text-gray-700">Sucursales</p>
            <div className="flex flex-wrap gap-1.5">
                {sucursales.map((s) => {
                    const on = value.includes(s.id);
                    return (
                        <button
                            key={s.id}
                            type="button"
                            onClick={() => onChange(on ? value.filter((id) => id !== s.id) : [...value, s.id])}
                            className={cn(
                                'cursor-pointer rounded-lg border px-3 py-1.5 text-sm font-semibold transition',
                                on
                                    ? 'border-primary-600 bg-primary-50 text-primary-700'
                                    : 'border-slate-200 bg-white text-slate-600',
                            )}
                        >
                            {s.nombre}
                        </button>
                    );
                })}
            </div>
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}

/**
 * Las sucursales asignadas en una sola línea: "Todas", el nombre si es una, o "N sucursales";
 * al tocarlo se abre el listado.
 */
export function SucursalesChips({ sucursales }: { sucursales?: SucursalCatalogo[] }) {
    const total = (usePage().props.sucursales as SucursalCatalogo[] | undefined)?.length ?? 0;
    const [abierto, setAbierto] = useState<DOMRect | null>(null);
    const [activo, setActivo] = useState(0);
    const ref = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (!abierto) return undefined;
        const cerrar = (e: Event) => {
            if (!(e.target instanceof Node) || !ref.current?.contains(e.target)) setAbierto(null);
        };
        const escape = (e: KeyboardEvent) => e.key === 'Escape' && setAbierto(null);
        document.addEventListener('mousedown', cerrar);
        document.addEventListener('keydown', escape);
        window.addEventListener('scroll', cerrar, true);
        return () => {
            document.removeEventListener('mousedown', cerrar);
            document.removeEventListener('keydown', escape);
            window.removeEventListener('scroll', cerrar, true);
        };
    }, [abierto]);

    if (!sucursales?.length) return <span className="text-warm-400">—</span>;
    if (sucursales.length === 1 && total > 1) return <Badge variant="blue">{sucursales[0].nombre}</Badge>;

    const texto = total > 1 && sucursales.length >= total ? 'Todas' : `${sucursales.length} sucursales`;

    return (
        <>
            <button
                ref={ref}
                type="button"
                onClick={(e) => {
                    e.stopPropagation();
                    setActivo(0);
                    setAbierto(abierto ? null : e.currentTarget.getBoundingClientRect());
                }}
                aria-expanded={!!abierto}
                className="inline-flex cursor-pointer items-center gap-1 rounded-full border border-primary-600/20 bg-primary-50 px-2.5 py-0.5 text-xs font-semibold text-primary-700 hover:bg-primary-100"
            >
                {texto}
                <ChevronDown size={12} className={cn('transition-transform', abierto && 'rotate-180')} />
            </button>
            {abierto &&
                createPortal(
                    <ul
                        style={{ top: abierto.bottom + 6, left: abierto.left }}
                        className="fixed z-[60] max-h-64 min-w-48 overflow-y-auto rounded-xl border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]"
                    >
                        {sucursales.map((s, i) => (
                            <li
                                key={s.id}
                                onMouseEnter={() => setActivo(i)}
                                className={cn(
                                    'mx-1 flex items-center gap-2 rounded-lg px-3 py-1.5 text-sm',
                                    i === activo ? 'bg-primary-600 text-white' : 'text-slate-700',
                                )}
                            >
                                <Store
                                    size={14}
                                    className={cn('shrink-0', i === activo ? 'text-white' : 'text-slate-400')}
                                />
                                {s.nombre}
                            </li>
                        ))}
                    </ul>,
                    document.body,
                )}
        </>
    );
}

export const nombresSucursales = (sucursales?: SucursalCatalogo[]) => (sucursales ?? []).map((s) => s.nombre).join(' ');

/** Filtro por sucursal del panel de filtros: recarga la página con ?sucursal=. */
export function FiltroSucursal({
    ruta,
    sucursales,
    valor,
}: {
    ruta: string;
    sucursales: SucursalCatalogo[];
    valor: number;
}) {
    return (
        <SearchSelect
            label="Sucursal"
            clearable={false}
            value={valor}
            onChange={(id: number) => id !== valor && filtrarPorSucursal(ruta, id)}
            options={[{ value: 0, label: 'Todas' }, ...sucursales.map((s) => ({ value: s.id, label: s.nombre }))]}
        />
    );
}

export function filtrarPorSucursal(ruta: string, sucursal: number) {
    router.get(ruta, sucursal ? { sucursal } : {}, { preserveState: true, preserveScroll: true });
}

/** Al crear, la sucursal con la que se trabaja; al editar, las que ya tiene. */
export function sucursalesIniciales(registro: { sucursales?: SucursalCatalogo[] } | null, activa: number) {
    if (registro) return (registro.sucursales ?? []).map((s) => s.id);

    return activa ? [activa] : [];
}

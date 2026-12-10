import { useEffect, useRef, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import { Check, ChevronDown, Search, Settings, Store } from 'lucide-react';
import { useAuth } from '../lib/auth';
import { enOtraSucursal } from '../lib/sucursalRuta';
import { cn } from './ui';

/** Desde cuántas sucursales aparece el buscador. */
const CON_BUSCADOR = 6;

/**
 * La sucursal con la que se trabaja, en su propia pastilla de la cabecera. Quien tiene una sola
 * (o una fija) solo la ve; quien tiene varias la cambia desde aquí.
 */
export default function SelectorSucursal({ onIr }) {
    const { user } = useAuth();
    const { props, url } = usePage();
    const sucursales = props.sucursales ?? [];
    const activa = sucursales.find((s) => s.id === props.sucursal_activa);
    const puedeConfigurar = user?.permisos?.includes('sucursal.list');
    const [abierto, setAbierto] = useState(false);
    const [busqueda, setBusqueda] = useState('');
    const ref = useRef(null);
    const elegible = sucursales.length > 1;

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e) => {
            if (!ref.current?.contains(e.target)) setAbierto(false);
        };
        const escape = (e) => {
            if (e.key === 'Escape') setAbierto(false);
        };
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
        };
    }, [abierto]);

    if (!activa) return null;

    const texto = busqueda.trim().toLowerCase();
    const visibles = texto ? sucursales.filter((s) => s.nombre.toLowerCase().includes(texto)) : sucursales;

    const cerrar = () => {
        setAbierto(false);
        setBusqueda('');
    };

    const elegir = (id) => {
        cerrar();
        if (id !== activa.id) cambiarSucursal(id, url);
    };

    const pastilla = (
        <>
            <Store size={13} className="shrink-0" />
            <span className="hidden max-w-36 truncate sm:inline">{activa.nombre}</span>
        </>
    );

    if (!elegible) {
        return (
            <span
                title={activa.nombre}
                className="inline-flex h-7 items-center gap-1.5 rounded-full bg-primary-600/10 px-2.5 text-[11px] font-bold uppercase tracking-wide text-primary-700"
            >
                {pastilla}
            </span>
        );
    }

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                onClick={() => (abierto ? cerrar() : setAbierto(true))}
                aria-haspopup="listbox"
                aria-expanded={abierto}
                aria-label={`Sucursal: ${activa.nombre}`}
                title="Cambiar de sucursal"
                className="inline-flex h-7 cursor-pointer items-center gap-1.5 rounded-full bg-primary-600/10 px-2.5 text-[11px] font-bold uppercase tracking-wide text-primary-700 transition-colors hover:bg-primary-600/15"
            >
                {pastilla}
                <ChevronDown size={13} className={cn('shrink-0 transition-transform', abierto && 'rotate-180')} />
            </button>

            {abierto && (
                <div className="absolute right-0 top-full z-50 mt-2 w-64 overflow-hidden rounded-[20px] border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]">
                    {sucursales.length >= CON_BUSCADOR && (
                        <div className="border-b border-slate-200 px-3 py-2">
                            <label className="flex items-center gap-2 rounded-lg border border-slate-200 px-2.5 py-1.5 focus-within:border-primary-600">
                                <Search size={14} className="shrink-0 text-slate-400" />
                                <input
                                    autoFocus
                                    value={busqueda}
                                    onChange={(e) => setBusqueda(e.target.value)}
                                    onKeyDown={(e) => {
                                        if (e.key === 'Enter' && visibles.length === 1) elegir(visibles[0].id);
                                    }}
                                    placeholder="Buscar sucursal"
                                    aria-label="Buscar sucursal"
                                    className="w-full bg-transparent text-sm text-slate-900 outline-none placeholder:text-slate-400"
                                />
                            </label>
                        </div>
                    )}

                    <div role="listbox" aria-label="Sucursales" className="max-h-72 overflow-y-auto py-1">
                        {visibles.map((s) => (
                            <button
                                key={s.id}
                                type="button"
                                role="option"
                                aria-selected={activa.id === s.id}
                                onClick={() => elegir(s.id)}
                                className={cn(
                                    'flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50',
                                    activa.id === s.id
                                        ? 'bg-primary-600/5 font-semibold text-primary-700'
                                        : 'text-slate-900',
                                )}
                            >
                                <Store
                                    size={16}
                                    className={activa.id === s.id ? 'text-primary-600' : 'text-slate-400'}
                                />
                                <span className="flex-1 truncate">{s.nombre}</span>
                                {activa.id === s.id && <Check size={15} className="text-primary-600" />}
                            </button>
                        ))}
                        {visibles.length === 0 && (
                            <p className="px-4 py-3 text-sm text-slate-500">Ninguna sucursal coincide.</p>
                        )}
                    </div>

                    {puedeConfigurar && (
                        <button
                            type="button"
                            onClick={() => {
                                cerrar();
                                onIr('/sucursales');
                            }}
                            className="flex w-full cursor-pointer items-center gap-2 border-t border-slate-200 px-4 py-2.5 text-left text-sm text-slate-600 hover:bg-slate-50"
                        >
                            <Settings size={16} className="text-slate-400" />
                            Administrar sucursales
                        </button>
                    )}
                </div>
            )}
        </div>
    );
}

/**
 * Cambia la sucursal con la que se trabaja. Si la vista abierta es de otra sucursal, se abre la
 * misma vista en la nueva.
 */
function cambiarSucursal(id, url) {
    const destino = enOtraSucursal(url, id);
    router.put(
        '/sucursal-activa',
        { sucursal_id: id },
        {
            preserveScroll: true,
            onSuccess: () => {
                if (destino) router.visit(destino);
            },
        },
    );
}

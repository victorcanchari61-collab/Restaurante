import { useState } from 'react';
import { router } from '@inertiajs/react';
import { Check, Search, Store } from 'lucide-react';
import { enOtraSucursal } from '../lib/sucursalRuta';
import { cn } from './ui';

/** Desde cuántas sucursales aparece el buscador. */
const CON_BUSCADOR = 6;

/** La lista de sucursales del menú de la cuenta, con buscador cuando son muchas. */
export function ListaSucursales({ sucursales, activa, onElegida }) {
    const [busqueda, setBusqueda] = useState('');
    const texto = busqueda.trim().toLowerCase();
    const visibles = texto ? sucursales.filter((s) => s.nombre.toLowerCase().includes(texto)) : sucursales;

    return (
        <>
            {sucursales.length >= CON_BUSCADOR && (
                <div className="px-3 py-2">
                    <label className="flex items-center gap-2 rounded-lg border border-slate-200 px-2.5 py-1.5 focus-within:border-primary-600">
                        <Search size={14} className="shrink-0 text-slate-400" />
                        <input
                            autoFocus
                            value={busqueda}
                            onChange={(e) => setBusqueda(e.target.value)}
                            onKeyDown={(e) => {
                                if (e.key === 'Enter' && visibles.length === 1) onElegida(visibles[0].id);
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
                        aria-selected={activa?.id === s.id}
                        onClick={() => onElegida(s.id)}
                        className={cn(
                            'flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50',
                            activa?.id === s.id ? 'bg-primary-600/5 font-semibold text-primary-700' : 'text-slate-900',
                        )}
                    >
                        <Store size={16} className={activa?.id === s.id ? 'text-primary-600' : 'text-slate-400'} />
                        <span className="flex-1 truncate">{s.nombre}</span>
                        {activa?.id === s.id && <Check size={15} className="text-primary-600" />}
                    </button>
                ))}
                {visibles.length === 0 && (
                    <p className="px-4 py-3 text-sm text-slate-500">Ninguna sucursal coincide.</p>
                )}
            </div>
        </>
    );
}

/**
 * Cambia la sucursal con la que se trabaja. Si la vista abierta es de otra sucursal, se abre la
 * misma vista en la nueva.
 */
export function cambiarSucursal(id, url) {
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

import { useEffect, useRef, useState } from 'react';
import { usePage } from '@inertiajs/react';
import { ChevronDown, Home, Inbox, LogOut, Settings, ShieldQuestion, SlidersHorizontal } from 'lucide-react';
import { useAuth } from '../lib/auth';
import Preferencias from './Preferencias';
import { cn } from './ui';

/** Una opción del menú de la cuenta. */
function Opcion({ icono: Icono, onClick, className, children }) {
    return (
        <button
            type="button"
            role="menuitem"
            onClick={onClick}
            className={cn(
                'flex w-full cursor-pointer items-center gap-2 px-4 py-2.5 text-left text-sm text-slate-900 hover:bg-slate-50',
                className,
            )}
        >
            <Icono size={16} className="shrink-0 text-slate-400" />
            {children}
        </button>
    );
}

/**
 * La cuenta del usuario: una pastilla blanca con la inicial, el nombre y el correo. Al tocarla
 * se abre un menú corto; la apariencia (tema, navegación, pestañas) va en Preferencias y la
 * sucursal en su propia pastilla. En el celular solo va la inicial.
 */
export default function UserMenu({ onIr, ...vista }) {
    const { user, logout } = useAuth();
    const { props } = usePage();
    const puedeConfigurar = user?.permisos?.includes('sucursal.list');
    const pendientes = props.solicitudes_pendientes ?? 0;
    const [abierto, setAbierto] = useState(false);
    const [preferencias, setPreferencias] = useState(false);
    const ref = useRef(null);

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e) => {
            if (!ref.current?.contains(e.target)) setAbierto(false);
        };
        document.addEventListener('mousedown', fuera);
        return () => document.removeEventListener('mousedown', fuera);
    }, [abierto]);

    const elegir = (accion) => {
        setAbierto(false);
        accion();
    };

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                onClick={() => setAbierto((v) => !v)}
                aria-haspopup="menu"
                aria-expanded={abierto}
                aria-label="Mi cuenta"
                className="flex h-7 cursor-pointer items-center gap-1.5 rounded-full border border-slate-200 bg-white pl-0.5 pr-2 shadow-sm transition-shadow hover:shadow-md"
            >
                <span className="inline-flex size-[1.375rem] shrink-0 items-center justify-center rounded-full bg-primary-600 text-[11px] font-bold text-white">
                    {(user?.name ?? '?').charAt(0).toUpperCase()}
                </span>
                <span className="hidden min-w-0 text-left sm:block">
                    <span className="block max-w-44 truncate text-[11px] font-semibold leading-[1.15] text-slate-900">
                        {user?.name}
                    </span>
                    <span className="block max-w-44 truncate text-[10px] leading-[1.15] text-slate-500">
                        {user?.email}
                    </span>
                </span>
                <ChevronDown
                    size={13}
                    className={cn('shrink-0 text-slate-400 transition-transform', abierto && 'rotate-180')}
                />
            </button>

            {abierto && (
                <div
                    role="menu"
                    className="absolute right-0 top-full z-50 mt-2 w-60 overflow-hidden rounded-[20px] border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]"
                >
                    <div className="border-b border-slate-200 px-4 py-2.5">
                        <p className="truncate text-sm font-semibold text-slate-900">{user?.name}</p>
                        <p className="truncate text-[11px] text-slate-500">{user?.email}</p>
                    </div>

                    <div className="py-1">
                        <Opcion icono={Home} onClick={() => elegir(() => onIr('/dashboard'))}>
                            Inicio
                        </Opcion>
                        <Opcion icono={SlidersHorizontal} onClick={() => elegir(() => setPreferencias(true))}>
                            Preferencias
                        </Opcion>
                        {pendientes > 0 && (
                            <button
                                type="button"
                                role="menuitem"
                                onClick={() => elegir(() => onIr('/accesos?tab=solicitudes'))}
                                className="flex w-full cursor-pointer items-center gap-2 bg-amber-50 px-4 py-2.5 text-left text-sm text-amber-800 hover:bg-amber-100"
                            >
                                <Inbox size={16} className="text-amber-500" />
                                <span className="flex-1">Solicitudes de permiso</span>
                                <span className="rounded-full bg-amber-500 px-1.5 text-xs font-semibold text-white">
                                    {pendientes}
                                </span>
                            </button>
                        )}
                        <Opcion
                            icono={ShieldQuestion}
                            onClick={() => elegir(() => window.dispatchEvent(new Event('solicitar-permiso')))}
                        >
                            Solicitar un permiso
                        </Opcion>
                        {puedeConfigurar && (
                            <Opcion icono={Settings} onClick={() => elegir(() => onIr('/sucursales'))}>
                                Configuraciones
                            </Opcion>
                        )}
                    </div>

                    <button
                        type="button"
                        role="menuitem"
                        onClick={() => elegir(logout)}
                        className="flex w-full cursor-pointer items-center gap-2 border-t border-slate-200 px-4 py-2.5 text-left text-sm font-medium text-red-600 hover:bg-red-50"
                    >
                        <LogOut size={16} />
                        Cerrar sesión
                    </button>
                </div>
            )}

            <Preferencias open={preferencias} onClose={() => setPreferencias(false)} {...vista} />
        </div>
    );
}

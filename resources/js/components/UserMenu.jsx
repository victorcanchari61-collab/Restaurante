import { useEffect, useRef, useState } from 'react';
import { usePage } from '@inertiajs/react';
import {
    ChevronDown,
    ChevronLeft,
    ChevronRight,
    Home,
    Inbox,
    LogOut,
    Settings,
    ShieldQuestion,
    SlidersHorizontal,
    Store,
} from 'lucide-react';
import { useAuth } from '../lib/auth';
import SolicitudesModal from './permisos/SolicitudesModal';
import Preferencias from './Preferencias';
import { ListaSucursales, cambiarSucursal } from './SelectorSucursal';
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
 * La cuenta del usuario: una pastilla blanca con la inicial, el nombre y la sucursal con la que
 * trabaja. Al tocarla se abre un menú corto: la sucursal se cambia en el mismo menú y la
 * apariencia (tema, navegación, pestañas) va en Preferencias. En el celular solo va la inicial.
 */
export default function UserMenu({ onIr, ...vista }) {
    const { user, logout } = useAuth();
    const { props, url } = usePage();
    const sucursales = props.sucursales ?? [];
    const activa = sucursales.find((s) => s.id === props.sucursal_activa);
    const elegible = sucursales.length > 1;
    const puedeConfigurar = user?.permisos?.includes('sucursal.list');
    const pendientes = props.solicitudes_pendientes ?? 0;
    const [abierto, setAbierto] = useState(false);
    const [preferencias, setPreferencias] = useState(false);
    const [solicitudes, setSolicitudes] = useState(false);
    const [viendoSucursales, setViendoSucursales] = useState(false);
    const ref = useRef(null);

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e) => {
            if (!ref.current?.contains(e.target)) cerrar();
        };
        const escape = (e) => {
            if (e.key === 'Escape') cerrar();
        };
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
        };
    }, [abierto]);

    function cerrar() {
        setAbierto(false);
        setViendoSucursales(false);
    }

    const elegir = (accion) => {
        cerrar();
        accion();
    };

    return (
        <div ref={ref} className="relative">
            <button
                type="button"
                onClick={() => (abierto ? cerrar() : setAbierto(true))}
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
                    {activa ? (
                        <span className="flex max-w-44 items-center gap-1 text-[10px] font-semibold leading-[1.15] text-primary-700">
                            <Store size={10} className="shrink-0" />
                            <span className="truncate">{activa.nombre}</span>
                        </span>
                    ) : (
                        <span className="block max-w-44 truncate text-[10px] leading-[1.15] text-slate-500">
                            {user?.email}
                        </span>
                    )}
                </span>
                <ChevronDown
                    size={13}
                    className={cn('shrink-0 text-slate-400 transition-transform', abierto && 'rotate-180')}
                />
            </button>

            {abierto && viendoSucursales && (
                <div className="absolute right-0 top-full z-50 mt-2 w-64 overflow-hidden rounded-[20px] border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]">
                    <button
                        type="button"
                        onClick={() => setViendoSucursales(false)}
                        className="flex w-full cursor-pointer items-center gap-2 border-b border-slate-200 px-3 py-2.5 text-left text-sm font-semibold text-slate-900 hover:bg-slate-50"
                    >
                        <ChevronLeft size={16} className="text-slate-400" />
                        Sucursales
                    </button>
                    <ListaSucursales
                        sucursales={sucursales}
                        activa={activa}
                        onElegida={(id) => elegir(() => id !== activa?.id && cambiarSucursal(id, url))}
                    />
                    {puedeConfigurar && (
                        <Opcion
                            icono={Settings}
                            onClick={() => elegir(() => onIr('/sucursales'))}
                            className="border-t border-slate-200 text-slate-600"
                        >
                            Administrar sucursales
                        </Opcion>
                    )}
                </div>
            )}

            {abierto && !viendoSucursales && (
                <div
                    role="menu"
                    className="absolute right-0 top-full z-50 mt-2 w-60 overflow-hidden rounded-[20px] border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]"
                >
                    <div className="border-b border-slate-200 px-4 py-2.5">
                        <p className="truncate text-sm font-semibold text-slate-900">{user?.name}</p>
                        <p className="truncate text-[11px] text-slate-500">{user?.email}</p>
                    </div>

                    {activa && (
                        <div className="border-b border-slate-200 py-1">
                            {elegible ? (
                                <button
                                    type="button"
                                    role="menuitem"
                                    onClick={() => setViendoSucursales(true)}
                                    className="flex w-full cursor-pointer items-center gap-2 px-4 py-2.5 text-left text-sm hover:bg-slate-50"
                                >
                                    <Store size={16} className="shrink-0 text-primary-600" />
                                    <span className="min-w-0 flex-1">
                                        <span className="block text-[11px] text-slate-500">Sucursal</span>
                                        <span className="block truncate font-semibold text-primary-700">
                                            {activa.nombre}
                                        </span>
                                    </span>
                                    <ChevronRight size={16} className="shrink-0 text-slate-400" />
                                </button>
                            ) : (
                                <div className="flex items-center gap-2 px-4 py-2.5 text-sm">
                                    <Store size={16} className="shrink-0 text-primary-600" />
                                    <span className="min-w-0 flex-1">
                                        <span className="block text-[11px] text-slate-500">Sucursal</span>
                                        <span className="block truncate font-semibold text-primary-700">
                                            {activa.nombre}
                                        </span>
                                    </span>
                                </div>
                            )}
                        </div>
                    )}

                    <div className="py-1">
                        <Opcion icono={Home} onClick={() => elegir(() => onIr('/dashboard'))}>
                            Dashboard
                        </Opcion>
                        <Opcion icono={SlidersHorizontal} onClick={() => elegir(() => setPreferencias(true))}>
                            Preferencias
                        </Opcion>
                        {pendientes > 0 && (
                            <button
                                type="button"
                                role="menuitem"
                                onClick={() => elegir(() => setSolicitudes(true))}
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
            <SolicitudesModal open={solicitudes} onClose={() => setSolicitudes(false)} />
        </div>
    );
}

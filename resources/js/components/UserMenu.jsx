import { useEffect, useRef, useState } from 'react';
import { router, usePage } from '@inertiajs/react';
import {
    Check,
    ChevronDown,
    EyeOff,
    Home,
    Inbox,
    LogOut,
    Monitor,
    Moon,
    PanelBottom,
    PanelLeft,
    PanelRight,
    PanelTop,
    Settings,
    ShieldQuestion,
    Store,
    Sun,
} from 'lucide-react';
import { useAuth } from '../lib/auth';
import { useTema } from '../lib/tema';
import { cn } from './ui';

const FORMATOS = [
    { id: 'lateral', etiqueta: 'Menú lateral', icono: PanelLeft },
    { id: 'barra', etiqueta: 'Barra inferior', icono: PanelBottom },
    { id: 'superior', etiqueta: 'Barra superior', icono: PanelTop },
];

const TEMAS = [
    { id: 'claro', etiqueta: 'Claro', icono: Sun },
    { id: 'oscuro', etiqueta: 'Oscuro', icono: Moon },
    { id: 'sistema', etiqueta: 'Sistema', icono: Monitor },
];

const LADOS = [
    { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
    { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
];

/**
 * La cuenta del usuario: una pastilla blanca con la inicial, el nombre y el
 * correo. Al tocarla se elige la navegación y se cierra la sesión. En el
 * celular solo va la inicial.
 */
const POSICIONES_PESTANAS = [
    { id: 'arriba', etiqueta: 'Arriba', icono: PanelTop },
    { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
    { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
];

/** Un interruptor de sí/no dentro del menú. */
function Interruptor({ activo, onCambiar, children }) {
    return (
        <button
            type="button"
            role="menuitemcheckbox"
            aria-checked={activo}
            onClick={() => onCambiar(!activo)}
            className="flex w-full cursor-pointer items-center gap-2 px-4 py-1.5 text-left text-sm text-slate-900 hover:bg-slate-50"
        >
            <EyeOff size={16} className={activo ? 'text-primary-600' : 'text-slate-400'} />
            <span className="flex-1">{children}</span>
            <span
                aria-hidden="true"
                className={cn(
                    'relative h-4 w-7 shrink-0 rounded-full transition-colors',
                    activo ? 'bg-primary-600' : 'bg-slate-300',
                )}
            >
                <span
                    className={cn(
                        'absolute top-0.5 size-3 rounded-full bg-white shadow transition-[left]',
                        activo ? 'left-3.5' : 'left-0.5',
                    )}
                />
            </span>
        </button>
    );
}

/** Opciones de a cuál lado va algo, en botones uno al lado del otro. */
function Lados({ opciones, valor, onElegir }) {
    return (
        <div className="flex gap-1 px-3 pb-1">
            {opciones.map((l) => (
                <button
                    key={l.id}
                    type="button"
                    role="menuitemradio"
                    aria-checked={valor === l.id}
                    onClick={() => onElegir(l.id)}
                    className={cn(
                        'flex min-w-0 flex-1 cursor-pointer items-center justify-center gap-1 rounded-md border px-1 py-1.5 text-[11px] font-medium transition-colors',
                        valor === l.id
                            ? 'border-primary-600/35 bg-primary-600/10 text-primary-700'
                            : 'border-slate-200 text-slate-500 hover:bg-slate-50 hover:text-slate-900',
                    )}
                >
                    <l.icono size={14} />
                    {l.etiqueta}
                </button>
            ))}
        </div>
    );
}

export default function UserMenu({
    formato,
    onFormato,
    lado,
    onLado,
    ocultarBarra,
    onOcultarBarra,
    posPestanas,
    onPosPestanas,
    ocultarPestanas,
    onOcultarPestanas,
    onIr,
}) {
    const { user, logout } = useAuth();
    const { props, url } = usePage();
    const sucursales = props.sucursales ?? [];
    const activa = sucursales.find((s) => s.id === props.sucursal_activa);
    const puedeConfigurar = user?.permisos?.includes('sucursal.list');
    const pendientes = props.solicitudes_pendientes ?? 0;
    const [tema, setTema] = useTema();
    const [abierto, setAbierto] = useState(false);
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
                {activa && (
                    <span className="hidden items-center gap-1 rounded-full bg-primary-600/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide text-primary-700 md:inline-flex">
                        <Store size={11} />
                        <span className="max-w-32 truncate">{activa.nombre}</span>
                    </span>
                )}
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
                        {activa && (
                            <span className="mt-1.5 inline-flex max-w-full items-center gap-1 rounded-full bg-primary-600/10 px-2 py-0.5 text-[10px] font-bold uppercase tracking-wide text-primary-700">
                                <Store size={11} className="shrink-0" />
                                <span className="truncate">{activa.nombre}</span>
                            </span>
                        )}
                    </div>

                    <div className="border-b border-slate-200 py-1">
                        <button
                            type="button"
                            role="menuitem"
                            onClick={() => elegir(() => onIr('/dashboard'))}
                            className="flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm text-slate-900 hover:bg-slate-50"
                        >
                            <Home size={16} className="text-slate-400" />
                            Inicio
                        </button>
                    </div>

                    {sucursales.length > 0 && (
                        <div className="max-h-56 overflow-y-auto border-b border-slate-200 py-1">
                            <p className="px-4 pb-1 pt-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                                Sucursales
                            </p>
                            {sucursales.map((s) => (
                                <button
                                    key={s.id}
                                    type="button"
                                    role="menuitemradio"
                                    aria-checked={activa?.id === s.id}
                                    onClick={() => elegir(() => cambiarSucursal(s.id, url))}
                                    className={cn(
                                        'flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50',
                                        activa?.id === s.id
                                            ? 'bg-primary-600/5 font-semibold text-primary-700'
                                            : 'text-slate-900',
                                    )}
                                >
                                    <Store
                                        size={16}
                                        className={activa?.id === s.id ? 'text-primary-600' : 'text-slate-400'}
                                    />
                                    <span className="flex-1 truncate">{s.nombre}</span>
                                    {activa?.id === s.id && <Check size={15} className="text-primary-600" />}
                                </button>
                            ))}
                        </div>
                    )}

                    <div className="border-b border-slate-200 py-1">
                        <p className="px-4 pb-1 pt-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                            Navegación
                        </p>
                        {FORMATOS.map((f) => (
                            <button
                                key={f.id}
                                type="button"
                                role="menuitemradio"
                                aria-checked={formato === f.id}
                                onClick={() => elegir(() => onFormato(f.id))}
                                className={cn(
                                    'flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50',
                                    formato === f.id ? 'font-semibold text-primary-700' : 'text-slate-900',
                                )}
                            >
                                <f.icono
                                    size={16}
                                    className={formato === f.id ? 'text-primary-600' : 'text-slate-400'}
                                />
                                <span className="flex-1">{f.etiqueta}</span>
                                {formato === f.id && <Check size={15} className="text-primary-600" />}
                            </button>
                        ))}

                        {formato === 'barra' && (
                            <div className="mt-1 border-t border-slate-200 pt-1">
                                <Interruptor activo={ocultarBarra} onCambiar={onOcultarBarra}>
                                    Ocultar barra automáticamente
                                </Interruptor>
                                <p className="hidden px-4 pb-1 pt-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-400 lg:block">
                                    Pestañas
                                </p>
                                <div className="hidden lg:block">
                                    <Lados
                                        opciones={POSICIONES_PESTANAS}
                                        valor={posPestanas}
                                        onElegir={(id) => elegir(() => onPosPestanas(id))}
                                    />
                                    {posPestanas !== 'arriba' && (
                                        <Interruptor activo={ocultarPestanas} onCambiar={onOcultarPestanas}>
                                            Ocultar pestañas automáticamente
                                        </Interruptor>
                                    )}
                                </div>
                            </div>
                        )}

                        {formato === 'lateral' && (
                            <div className="mt-1 border-t border-slate-200 pt-1">
                                <p className="px-4 pb-1 pt-1 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                                    Lado del menú
                                </p>
                                <Lados opciones={LADOS} valor={lado} onElegir={(id) => elegir(() => onLado(id))} />
                            </div>
                        )}
                    </div>

                    <div className="border-b border-slate-200 py-1">
                        <p className="px-4 pb-1 pt-1.5 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                            Tema
                        </p>
                        {TEMAS.map((t) => (
                            <button
                                key={t.id}
                                type="button"
                                role="menuitemradio"
                                aria-checked={tema === t.id}
                                onClick={() => setTema(t.id)}
                                className={cn(
                                    'flex w-full cursor-pointer items-center gap-2 px-4 py-2 text-left text-sm hover:bg-slate-50',
                                    tema === t.id ? 'font-semibold text-primary-700' : 'text-slate-900',
                                )}
                            >
                                <t.icono size={16} className={tema === t.id ? 'text-primary-600' : 'text-slate-400'} />
                                <span className="flex-1">{t.etiqueta}</span>
                                {tema === t.id && <Check size={15} className="text-primary-600" />}
                            </button>
                        ))}
                    </div>

                    {pendientes > 0 && (
                        <button
                            type="button"
                            role="menuitem"
                            onClick={() => elegir(() => onIr('/accesos?tab=solicitudes'))}
                            className="flex w-full cursor-pointer items-center gap-2 border-b border-slate-200 bg-amber-50 px-4 py-2.5 text-left text-sm text-amber-800 hover:bg-amber-100"
                        >
                            <Inbox size={16} className="text-amber-500" />
                            <span className="flex-1">Solicitudes de permiso</span>
                            <span className="rounded-full bg-amber-500 px-1.5 text-xs font-semibold text-white">
                                {pendientes}
                            </span>
                        </button>
                    )}

                    <button
                        type="button"
                        role="menuitem"
                        onClick={() => elegir(() => window.dispatchEvent(new Event('solicitar-permiso')))}
                        className="flex w-full cursor-pointer items-center gap-2 border-b border-slate-200 px-4 py-2.5 text-left text-sm text-slate-900 hover:bg-slate-50"
                    >
                        <ShieldQuestion size={16} className="text-slate-400" />
                        Solicitar un permiso
                    </button>

                    {puedeConfigurar && (
                        <button
                            type="button"
                            role="menuitem"
                            onClick={() => elegir(() => onIr('/sucursales'))}
                            className="flex w-full cursor-pointer items-center gap-2 border-b border-slate-200 px-4 py-2.5 text-left text-sm text-slate-900 hover:bg-slate-50"
                        >
                            <Settings size={16} className="text-slate-400" />
                            Configuraciones
                        </button>
                    )}

                    <button
                        type="button"
                        role="menuitem"
                        onClick={() => elegir(logout)}
                        className="flex w-full cursor-pointer items-center gap-2 px-4 py-2.5 text-left text-sm font-medium text-red-600 hover:bg-red-50"
                    >
                        <LogOut size={16} />
                        Cerrar sesión
                    </button>
                </div>
            )}
        </div>
    );
}

/**
 * Cambia la sucursal con la que se trabaja. Si la vista abierta es el plano de otra
 * sucursal (mesas o salón), se abre el de la nueva.
 */
function cambiarSucursal(id, url) {
    const plano = url.match(/^\/sucursales\/\d+\/(mesas|pedidos)/);
    router.put(
        '/sucursal-activa',
        { sucursal_id: id },
        {
            preserveScroll: true,
            onSuccess: () => {
                if (plano) router.visit(`/sucursales/${id}/${plano[1]}`);
            },
        },
    );
}

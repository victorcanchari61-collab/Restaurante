import { useEffect, useRef, useState } from 'react';
import { Check, ChevronDown, LogOut, Monitor, Moon, PanelBottom, PanelLeft, PanelRight, PanelTop, Sun } from 'lucide-react';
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
export default function UserMenu({ formato, onFormato, lado, onLado }) {
    const { user, logout } = useAuth();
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
                <ChevronDown
                    size={13}
                    className={cn('shrink-0 text-slate-400 transition-transform', abierto && 'rotate-180')}
                />
            </button>

            {abierto && (
                <div
                    role="menu"
                    className="absolute right-0 top-full z-50 mt-2 w-52 overflow-hidden rounded-[20px] border border-slate-200 bg-white py-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]"
                >
                    {/* En el celular la pastilla no dice quién es: el menú sí. */}
                    <div className="border-b border-slate-200 px-4 py-2 sm:hidden">
                        <p className="truncate text-sm font-semibold text-slate-900">{user?.name}</p>
                        <p className="truncate text-[11px] text-slate-500">{user?.email}</p>
                    </div>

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
                                <f.icono size={16} className={formato === f.id ? 'text-primary-600' : 'text-slate-400'} />
                                <span className="flex-1">{f.etiqueta}</span>
                                {formato === f.id && <Check size={15} className="text-primary-600" />}
                            </button>
                        ))}

                        {formato === 'lateral' && (
                            <div className="mt-1 border-t border-slate-200 pt-1">
                                <p className="px-4 pb-1 pt-1 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                                    Lado del menú
                                </p>
                                <div className="flex gap-1 px-3 pb-1">
                                    {LADOS.map((l) => (
                                        <button
                                            key={l.id}
                                            type="button"
                                            role="menuitemradio"
                                            aria-checked={lado === l.id}
                                            onClick={() => elegir(() => onLado(l.id))}
                                            className={cn(
                                                'flex flex-1 cursor-pointer items-center justify-center gap-1.5 rounded-md border px-2 py-1.5 text-xs font-medium transition-colors',
                                                lado === l.id
                                                    ? 'border-primary-600/35 bg-primary-600/10 text-primary-700'
                                                    : 'border-slate-200 text-slate-500 hover:bg-slate-50 hover:text-slate-900',
                                            )}
                                        >
                                            <l.icono size={14} />
                                            {l.etiqueta}
                                        </button>
                                    ))}
                                </div>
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

                    <button
                        type="button"
                        role="menuitem"
                        onClick={() => elegir(logout)}
                        className="flex w-full cursor-pointer items-center gap-2 px-4 py-2.5 text-left text-sm text-slate-900 hover:bg-slate-50"
                    >
                        <LogOut size={16} className="text-slate-400" />
                        Cerrar sesión
                    </button>
                </div>
            )}
        </div>
    );
}

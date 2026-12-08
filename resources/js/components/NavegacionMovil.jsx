import { useEffect, useMemo, useRef, useState } from 'react';
import { Armchair, ChefHat, ConciergeBell, Grip, Home, Search, X } from 'lucide-react';
import { coincideRuta, gruposPara } from '../config/navigation';
import { useAuth } from '../lib/auth';
import { IconoModulo } from './iconos';
import { cn } from './ui';

/** Los accesos que siempre están a mano en el celular. */
const FIJOS = [
    { to: '/dashboard', label: 'Inicio', icon: Home, sys: 'brand' },
    { to: '/pos', label: 'Salón', icon: ConciergeBell, sys: 'ventas', permiso: 'pedido.list' },
    { to: '/productos', label: 'Carta', icon: ChefHat, sys: 'catalogo', permiso: 'producto.list' },
    { to: '/mesas', label: 'Mesas', icon: Armchair, sys: 'gestion', permiso: 'mesa.list' },
];

const normalizar = (texto) =>
    String(texto ?? '')
        .normalize('NFD')
        .replace(/\p{M}/gu, '')
        .toLowerCase();

/**
 * Navegación del celular: una barra fija abajo con lo más usado y «Más», que
 * abre todas las pantallas como aplicaciones (un icono de color por vista,
 * agrupadas por módulo).
 */
export default function NavegacionMovil({ ruta, onIr }) {
    const { user } = useAuth();
    const [abierto, setAbierto] = useState(false);
    const [busqueda, setBusqueda] = useState('');
    const entrada = useRef(null);

    const grupos = useMemo(() => gruposPara(user), [user]);
    const fijos = FIJOS.filter((f) => !f.permiso || user?.permisos?.includes(f.permiso));
    const enFijo = fijos.find((f) => coincideRuta(ruta, f.to));

    const secciones = useMemo(() => {
        const q = normalizar(busqueda.trim());
        const todas = [
            {
                id: 'inicio',
                label: 'General',
                sys: 'brand',
                items: [{ to: '/dashboard', label: 'Inicio', icon: Home }],
            },
            ...grupos,
        ];
        if (!q) return todas;
        return todas
            .map((g) => ({
                ...g,
                items: g.items.filter((i) => normalizar(i.label).includes(q) || normalizar(g.label).includes(q)),
            }))
            .filter((g) => g.items.length > 0);
    }, [grupos, busqueda]);

    // Con las aplicaciones abiertas la página de atrás no se mueve, y Esc las cierra.
    useEffect(() => {
        if (!abierto) return undefined;
        const antes = document.body.style.overflow;
        document.body.style.overflow = 'hidden';
        const esc = (e) => e.key === 'Escape' && setAbierto(false);
        document.addEventListener('keydown', esc);
        return () => {
            document.body.style.overflow = antes;
            document.removeEventListener('keydown', esc);
        };
    }, [abierto]);

    const ir = (to) => {
        setAbierto(false);
        setBusqueda('');
        onIr(to);
    };

    return (
        <>
            <nav
                aria-label="Navegación"
                className="fixed inset-x-0 bottom-0 z-40 border-t border-edge bg-white/95 pb-[env(safe-area-inset-bottom)] shadow-[0_-8px_24px_-16px_rgb(15_23_42/0.35)] backdrop-blur lg:hidden"
            >
                <ul className="mx-auto grid max-w-md grid-cols-5">
                    {fijos.map((f) => {
                        const activo = !abierto && enFijo?.to === f.to;
                        return (
                            <li key={f.to} data-sys={f.sys}>
                                <button
                                    type="button"
                                    onClick={() => ir(f.to)}
                                    aria-current={activo ? 'page' : undefined}
                                    className="flex w-full cursor-pointer flex-col items-center gap-0.5 pb-1.5 pt-2"
                                >
                                    <span
                                        className={cn(
                                            'grid h-7 w-12 place-items-center rounded-full transition-colors',
                                            activo && 'bg-primary-600/15',
                                        )}
                                    >
                                        <IconoModulo
                                            icon={f.icon}
                                            sys={f.sys}
                                            size={20}
                                            strokeWidth={activo ? 2.4 : 2}
                                        />
                                    </span>
                                    <span
                                        className={cn(
                                            'text-[11px]',
                                            activo ? 'font-bold text-primary-700' : 'font-medium text-slate-500',
                                        )}
                                    >
                                        {f.label}
                                    </span>
                                </button>
                            </li>
                        );
                    })}
                    <li>
                        <button
                            type="button"
                            onClick={() => {
                                setAbierto((v) => !v);
                                setBusqueda('');
                            }}
                            aria-expanded={abierto}
                            className="flex w-full cursor-pointer flex-col items-center gap-0.5 pb-1.5 pt-2"
                        >
                            <span
                                className={cn(
                                    'grid h-7 w-12 place-items-center rounded-full transition-colors',
                                    abierto || !enFijo ? 'bg-primary-600 text-white' : 'text-slate-600',
                                )}
                            >
                                {abierto ? <X size={18} /> : <Grip size={18} />}
                            </span>
                            <span
                                className={cn(
                                    'text-[11px]',
                                    abierto || !enFijo ? 'font-bold text-primary-700' : 'font-medium text-slate-500',
                                )}
                            >
                                Más
                            </span>
                        </button>
                    </li>
                </ul>
            </nav>

            {abierto && (
                <div
                    role="dialog"
                    aria-modal="true"
                    aria-label="Aplicaciones"
                    className="fixed inset-x-0 bottom-[calc(3.6rem+env(safe-area-inset-bottom))] top-0 z-50 flex flex-col bg-cream motion-safe:animate-[sheet-in_0.25s_cubic-bezier(0.22,1,0.36,1)] lg:hidden"
                >
                    <header className="flex items-center gap-2 px-4 pb-2 pt-4">
                        <h2 className="flex-1 text-lg font-extrabold text-warm-900">Aplicaciones</h2>
                        <button
                            type="button"
                            onClick={() => setAbierto(false)}
                            aria-label="Cerrar"
                            className="grid size-9 cursor-pointer place-items-center rounded-full bg-white text-slate-500 shadow-sm"
                        >
                            <X size={18} />
                        </button>
                    </header>
                    <div className="px-4 pb-3">
                        <label className="flex items-center gap-2 rounded-xl border border-edge bg-white px-3 py-2 shadow-sm focus-within:border-primary-600">
                            <Search size={16} className="text-slate-400" aria-hidden="true" />
                            <input
                                ref={entrada}
                                value={busqueda}
                                onChange={(e) => setBusqueda(e.target.value)}
                                placeholder="Buscar pantalla…"
                                aria-label="Buscar pantalla"
                                className="w-full bg-transparent text-sm text-warm-900 outline-none placeholder:text-slate-400"
                            />
                        </label>
                    </div>

                    <div className="flex-1 space-y-5 overflow-y-auto px-4 pb-6">
                        {secciones.length === 0 && (
                            <p className="py-10 text-center text-sm text-warm-500">Ninguna pantalla se llama así</p>
                        )}
                        {secciones.map((g) => (
                            <section key={g.id} data-sys={g.sys} aria-label={g.label}>
                                <h3 className="mb-2.5 text-[11px] font-bold uppercase tracking-wider text-slate-400">
                                    {g.label}
                                </h3>
                                <ul className="grid grid-cols-4 gap-x-2 gap-y-4">
                                    {g.items.map((item, i) => {
                                        const actual = coincideRuta(ruta, item.to);
                                        return (
                                            <li key={item.to}>
                                                <button
                                                    type="button"
                                                    onClick={() => ir(item.to)}
                                                    aria-current={actual ? 'page' : undefined}
                                                    className="group flex w-full cursor-pointer flex-col items-center gap-1.5"
                                                    style={{ animationDelay: `${i * 25}ms` }}
                                                >
                                                    <span
                                                        className={cn(
                                                            'sys-gradient grid size-14 place-items-center rounded-2xl text-white shadow-[0_8px_18px_-8px_var(--grad-start)] transition-transform group-active:scale-95',
                                                            actual &&
                                                                'ring-2 ring-primary-600 ring-offset-2 ring-offset-cream',
                                                        )}
                                                    >
                                                        <item.icon size={26} strokeWidth={1.9} aria-hidden="true" />
                                                    </span>
                                                    <span className="line-clamp-2 text-center text-[11px] font-medium leading-tight text-warm-900">
                                                        {item.label}
                                                    </span>
                                                </button>
                                            </li>
                                        );
                                    })}
                                </ul>
                            </section>
                        ))}
                    </div>
                </div>
            )}
        </>
    );
}

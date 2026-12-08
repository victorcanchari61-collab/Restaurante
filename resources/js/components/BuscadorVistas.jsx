import { useEffect, useId, useMemo, useRef, useState } from 'react';
import { LayoutDashboard, Search, X } from 'lucide-react';
import { useAuth } from '../lib/auth';
import { gruposPara } from '../config/navigation';
import { cn } from './ui';

/** Minúsculas y sin tildes: "configuracion" encuentra "Configuración". */
const normalizar = (texto) =>
    String(texto ?? '')
        .normalize('NFD')
        .replace(/\p{M}/gu, '')
        .toLowerCase();

const MAXIMO = 8;

/**
 * Buscar una pantalla por su nombre y abrirla. Busca en el menú de la persona
 * (respeta lo que puede ver), por el nombre de la vista o de su módulo.
 * Ctrl+K o "/" lo enfocan desde cualquier pantalla.
 */
export default function BuscadorVistas({ onIr }) {
    const { user } = useAuth();
    const [texto, setTexto] = useState('');
    const [abierto, setAbierto] = useState(false);
    const [activo, setActivo] = useState(0);
    const [enCelular, setEnCelular] = useState(false);
    const entrada = useRef(null);
    const caja = useRef(null);
    const idLista = useId();

    const vistas = useMemo(
        () => [
            { to: '/dashboard', label: 'Inicio', modulo: 'Escritorio', icon: LayoutDashboard, sys: 'brand' },
            ...gruposPara(user).flatMap((g) => g.items.map((i) => ({ ...i, modulo: g.label, sys: g.sys }))),
        ],
        [user],
    );

    const resultados = useMemo(() => {
        const q = normalizar(texto.trim());
        if (!q) return vistas.slice(0, MAXIMO);
        // Primero las que empiezan con lo escrito, después las que lo contienen.
        const puntaje = (v) => {
            const nombre = normalizar(v.label);
            if (nombre.startsWith(q)) return 0;
            if (nombre.split(/\s+/).some((p) => p.startsWith(q))) return 1;
            if (nombre.includes(q)) return 2;
            if (normalizar(v.modulo).includes(q)) return 3;
            return null;
        };
        return vistas
            .map((v) => ({ v, p: puntaje(v) }))
            .filter((x) => x.p !== null)
            .sort((a, b) => a.p - b.p)
            .slice(0, MAXIMO)
            .map((x) => x.v);
    }, [texto, vistas]);

    const cerrar = () => {
        setAbierto(false);
        setEnCelular(false);
        setTexto('');
        setActivo(0);
    };

    useEffect(() => {
        const atajo = (e) => {
            const escribiendo =
                /input|textarea|select/i.test(document.activeElement?.tagName ?? '') ||
                document.activeElement?.isContentEditable;
            if ((e.key.toLowerCase() === 'k' && (e.ctrlKey || e.metaKey)) || (e.key === '/' && !escribiendo)) {
                e.preventDefault();
                setEnCelular(true);
                setAbierto(true);
                requestAnimationFrame(() => entrada.current?.focus());
            }
        };
        document.addEventListener('keydown', atajo);
        return () => document.removeEventListener('keydown', atajo);
    }, []);

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e) => {
            if (!caja.current?.contains(e.target)) cerrar();
        };
        document.addEventListener('mousedown', fuera);
        return () => document.removeEventListener('mousedown', fuera);
    }, [abierto]);

    const ir = (vista) => {
        cerrar();
        entrada.current?.blur();
        onIr(vista.to);
    };

    const teclas = (e) => {
        if (e.key === 'ArrowDown') {
            e.preventDefault();
            setActivo((i) => Math.min(i + 1, resultados.length - 1));
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            setActivo((i) => Math.max(i - 1, 0));
        } else if (e.key === 'Enter' && resultados[activo]) {
            e.preventDefault();
            ir(resultados[activo]);
        } else if (e.key === 'Escape') {
            cerrar();
            entrada.current?.blur();
        }
    };

    return (
        <div ref={caja} className="relative">
            {/* En el celular solo va la lupa: al tocarla se despliega el buscador. */}
            <button
                type="button"
                aria-label="Buscar pantalla"
                onClick={() => {
                    setEnCelular(true);
                    setAbierto(true);
                    requestAnimationFrame(() => entrada.current?.focus());
                }}
                className={cn(
                    'inline-flex size-7 cursor-pointer items-center justify-center rounded-full border border-slate-200 bg-white text-slate-500 shadow-sm sm:hidden',
                    enCelular && 'hidden',
                )}
            >
                <Search size={14} />
            </button>

            <div
                className={cn(
                    'items-center gap-1.5 rounded-full border border-slate-200 bg-white pl-2.5 pr-1.5 shadow-sm transition focus-within:border-primary-600 focus-within:ring-2 focus-within:ring-primary-600/20',
                    enCelular ? 'fixed inset-x-3 top-2 z-50 flex h-9 sm:static sm:h-7' : 'hidden h-7 sm:flex',
                )}
            >
                <Search size={14} className="shrink-0 text-slate-400" aria-hidden="true" />
                <input
                    ref={entrada}
                    type="search"
                    role="combobox"
                    aria-expanded={abierto}
                    aria-controls={idLista}
                    aria-activedescendant={abierto && resultados[activo] ? `${idLista}-${activo}` : undefined}
                    aria-label="Buscar pantalla"
                    placeholder="Buscar pantalla…"
                    value={texto}
                    onFocus={() => setAbierto(true)}
                    onChange={(e) => {
                        setTexto(e.target.value);
                        setActivo(0);
                        setAbierto(true);
                    }}
                    onKeyDown={teclas}
                    className="w-full min-w-0 bg-transparent text-xs text-slate-900 outline-none placeholder:text-slate-400 sm:w-40 lg:w-52 [&::-webkit-search-cancel-button]:hidden"
                />
                {enCelular ? (
                    <button
                        type="button"
                        aria-label="Cerrar búsqueda"
                        onClick={cerrar}
                        className="cursor-pointer p-0.5 text-slate-400 sm:hidden"
                    >
                        <X size={14} />
                    </button>
                ) : (
                    <kbd className="hidden shrink-0 rounded border border-slate-200 px-1 font-sans text-[10px] text-slate-400 lg:block">
                        Ctrl K
                    </kbd>
                )}
            </div>

            {abierto && (
                <ul
                    id={idLista}
                    role="listbox"
                    aria-label="Pantallas"
                    className={cn(
                        'z-50 max-h-80 overflow-y-auto rounded-2xl border border-slate-200 bg-white p-1.5 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.3)]',
                        enCelular
                            ? 'fixed inset-x-3 top-12 sm:absolute sm:inset-x-auto sm:right-0 sm:top-full sm:mt-2 sm:w-72'
                            : 'absolute right-0 top-full mt-2 w-72',
                    )}
                >
                    {resultados.length === 0 ? (
                        <li className="px-3 py-6 text-center text-xs text-slate-500">Ninguna pantalla se llama así</li>
                    ) : (
                        resultados.map((v, i) => (
                            <li
                                key={v.to}
                                id={`${idLista}-${i}`}
                                role="option"
                                aria-selected={i === activo}
                                data-sys={v.sys}
                                onMouseEnter={() => setActivo(i)}
                                onMouseDown={(e) => e.preventDefault()}
                                onClick={() => ir(v)}
                                className={cn(
                                    'flex cursor-pointer items-center gap-3 rounded-xl px-2.5 py-2',
                                    i === activo ? 'bg-primary-600/10' : 'hover:bg-slate-50',
                                )}
                            >
                                <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-primary-600/10 text-primary-700">
                                    <v.icon size={16} aria-hidden="true" />
                                </span>
                                <span className="min-w-0">
                                    <span className="block truncate text-sm font-semibold text-slate-900">
                                        {v.label}
                                    </span>
                                    <span className="block truncate text-[11px] text-slate-500">{v.modulo}</span>
                                </span>
                            </li>
                        ))
                    )}
                </ul>
            )}
        </div>
    );
}

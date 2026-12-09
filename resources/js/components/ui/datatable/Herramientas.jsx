import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { Columns3, Funnel, RotateCcw, Search, X } from 'lucide-react';
import Button from '../Button';
import Modal from '../Modal';
import { cn } from '../cn';

const CAMPO =
    'w-full rounded-lg border border-slate-200 bg-white px-2 py-1.5 text-[13px] text-slate-900 outline-none focus:border-primary-600';

/**
 * Botón de icono de las herramientas de una tabla: una píldora azul con el icono
 * en blanco y una burbuja oscura con su nombre al pasar el mouse.
 */
function BotonHerramienta({ etiqueta, activo = false, contador = 0, onClick, children }) {
    return (
        <span className="group/herr relative inline-flex">
            <button
                type="button"
                aria-label={etiqueta}
                aria-expanded={activo}
                onClick={onClick}
                className={cn(
                    'relative inline-flex h-6 w-9 cursor-pointer items-center justify-center rounded-full text-white [&_svg]:size-3.5',
                    activo ? 'bg-primary-800' : 'bg-primary-600 hover:bg-primary-800',
                    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 focus-visible:ring-offset-1',
                )}
            >
                {children}
                {contador > 0 && (
                    <span className="absolute -right-1.5 -top-1.5 flex h-4 min-w-4 items-center justify-center rounded-full bg-white px-1 text-[10px] font-bold leading-none text-primary-700 shadow-sm ring-1 ring-primary-600/35">
                        {contador}
                    </span>
                )}
            </button>

            {/* Alineada a la derecha del botón: centrada, la mitad se salía de la pantalla. */}
            <span
                role="presentation"
                className={cn(
                    'pointer-events-none absolute bottom-full right-0 z-40 mb-2 rounded-md bg-black/85 px-2.5 py-1.5',
                    'whitespace-nowrap text-[11px] font-semibold uppercase leading-none tracking-wide text-white opacity-0 shadow-lg',
                    !activo && 'group-focus-within/herr:opacity-100 group-hover/herr:opacity-100',
                    'after:absolute after:right-[13px] after:top-full after:border-[5px] after:border-transparent after:border-t-slate-800',
                )}
            >
                {etiqueta}
            </span>
        </span>
    );
}

/**
 * El panel de filtros, a la derecha: uno por columna (de lista o de texto), todos
 * a la vista, con Restablecer y Aplicar. `extra` son filtros de la página (fechas,
 * estado) que se aplican al cambiarlos; van arriba y Restablecer también los limpia.
 */
export function BotonFiltros({
    campos,
    aplicados,
    onAplicar,
    extra = null,
    extraActivos = 0,
    onRestablecerExtra = null,
}) {
    const [abierto, setAbierto] = useState(false);
    const [borrador, setBorrador] = useState({});

    // Se arma de nuevo cada vez que se abre, a partir de lo ya aplicado.
    const abrir = () => {
        setBorrador(aplicados);
        setAbierto(true);
    };

    const aplicar = (valores) => {
        onAplicar(Object.fromEntries(Object.entries(valores).filter(([, valor]) => valor?.trim())));
        setAbierto(false);
    };

    return (
        <>
            <BotonHerramienta
                etiqueta="Filtros"
                activo={abierto}
                contador={Object.keys(aplicados).length + extraActivos}
                onClick={abrir}
            >
                <Funnel />
            </BotonHerramienta>
            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title="Filtros"
                size="sm"
                lado="derecha"
                footer={
                    <>
                        <Button
                            variant="secondary"
                            onClick={() => {
                                onRestablecerExtra?.();
                                aplicar({});
                            }}
                        >
                            <RotateCcw size={13} />
                            Restablecer
                        </Button>
                        <Button className="flex-1" onClick={() => aplicar(borrador)}>
                            Aplicar filtros
                        </Button>
                    </>
                }
            >
                <div className="flex flex-col gap-3.5">
                    {extra && <div className="flex flex-col gap-3 border-b border-slate-200 pb-4">{extra}</div>}
                    {campos.map((campo) => {
                        const valor = borrador[campo.key] ?? '';
                        const cambiar = (e) => setBorrador((previo) => ({ ...previo, [campo.key]: e.target.value }));
                        return (
                            <label key={campo.key} className="flex flex-col gap-1">
                                <span className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                                    {campo.label}
                                </span>
                                {campo.opciones ? (
                                    <select value={valor} onChange={cambiar} className={CAMPO}>
                                        <option value="">Todos</option>
                                        {campo.opciones.map((o) => (
                                            <option key={o.value} value={o.value}>
                                                {o.label}
                                            </option>
                                        ))}
                                    </select>
                                ) : (
                                    <input
                                        value={valor}
                                        onChange={cambiar}
                                        onKeyDown={(e) => e.key === 'Enter' && aplicar(borrador)}
                                        placeholder={`Buscar ${String(campo.label).toLowerCase()}...`}
                                        className={CAMPO}
                                    />
                                )}
                            </label>
                        );
                    })}
                </div>
            </Modal>
        </>
    );
}

export function BotonColumnas({ columnas, ocultas, onAlternar, onTodas }) {
    const [abierto, setAbierto] = useState(false);
    const ref = useRef(null);

    useEffect(() => {
        if (!abierto) return undefined;
        const fuera = (e) => {
            if (!ref.current?.contains(e.target)) setAbierto(false);
        };
        const escape = (e) => e.key === 'Escape' && setAbierto(false);
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
        };
    }, [abierto]);

    return (
        <div ref={ref} className="relative">
            <BotonHerramienta
                etiqueta="Ver columnas"
                activo={abierto}
                contador={ocultas.length}
                onClick={() => setAbierto((v) => !v)}
            >
                <Columns3 />
            </BotonHerramienta>

            {abierto && (
                // z-40: la franja de la cabecera sobre la barra de desplazamiento es z-30.
                <div className="absolute right-0 z-40 mt-2 w-[min(15rem,calc(100vw-2rem))] animate-[dropdown-in_0.15s_ease-out] rounded-xl bg-white shadow-xl ring-1 ring-slate-200">
                    <div className="flex items-center justify-between border-b border-slate-100 px-3 py-2">
                        <p className="text-xs font-semibold text-slate-900">Mostrar columnas</p>
                        <button
                            type="button"
                            onClick={onTodas}
                            className="cursor-pointer text-[11px] font-medium text-primary-700 hover:underline"
                        >
                            Todas
                        </button>
                    </div>
                    <div className="max-h-72 overflow-y-auto p-1">
                        {columnas.map((col) => (
                            <label
                                key={col.key}
                                className="flex cursor-pointer select-none items-center gap-2.5 rounded-lg px-2 py-1.5 text-[13px] text-slate-700 hover:bg-slate-50"
                            >
                                <input
                                    type="checkbox"
                                    checked={!ocultas.includes(col.key)}
                                    onChange={() => onAlternar(col.key)}
                                    className="h-3.5 w-3.5 rounded border-slate-300 accent-primary-600"
                                />
                                <span className="truncate">{col.label}</span>
                            </label>
                        ))}
                    </div>
                    <p className="border-t border-slate-100 px-3 py-2 text-[10px] leading-relaxed text-slate-400">
                        Arrastra las cabeceras de la tabla para cambiar su orden.
                    </p>
                </div>
            )}
        </div>
    );
}

/**
 * Buscador de una columna. Se pinta en un portal bajo su cabecera: dentro de
 * ella quedaría recortado.
 */
export function BuscadorColumna({ columna, ancla, valor, onCambiar, onCerrar }) {
    const ref = useRef(null);
    const [pos, setPos] = useState(null);

    useEffect(() => {
        const colocar = () => {
            const r = ancla.getBoundingClientRect();
            const ancho = Math.min(224, window.innerWidth - 32);
            setPos({ top: r.bottom + 4, left: Math.min(Math.max(8, r.left), window.innerWidth - ancho - 8) });
        };
        const fuera = (e) => {
            if (!ref.current?.contains(e.target) && !ancla.contains(e.target)) onCerrar();
        };
        const escape = (e) => e.key === 'Escape' && onCerrar();

        colocar();
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        window.addEventListener('resize', colocar);
        window.addEventListener('scroll', colocar, true);
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
            window.removeEventListener('resize', colocar);
            window.removeEventListener('scroll', colocar, true);
        };
    }, [ancla, onCerrar]);

    if (!pos) return null;

    return createPortal(
        <div
            ref={ref}
            style={pos}
            className="fixed z-[120] w-[min(14rem,calc(100vw-2rem))] animate-[dropdown-in_0.15s_ease-out] rounded-lg bg-white p-2 shadow-xl ring-1 ring-slate-200"
        >
            <div className="relative">
                <Search
                    size={13}
                    className="pointer-events-none absolute left-2 top-1/2 -translate-y-1/2 text-slate-400"
                />
                <input
                    autoFocus
                    value={valor}
                    onChange={(e) => onCambiar(e.target.value)}
                    onKeyDown={(e) => e.key === 'Enter' && onCerrar()}
                    placeholder={`Buscar ${String(columna.label).toLowerCase()}`}
                    className="w-full rounded-md border border-primary-600/55 bg-white py-1.5 pl-7 pr-6 text-xs text-slate-900 outline-none focus:border-primary-600"
                />
                {valor && (
                    <button
                        type="button"
                        onClick={() => onCambiar('')}
                        aria-label="Limpiar"
                        className="absolute right-1.5 top-1/2 -translate-y-1/2 cursor-pointer rounded p-0.5 text-slate-400 hover:text-slate-700"
                    >
                        <X size={12} />
                    </button>
                )}
            </div>
        </div>,
        document.body,
    );
}

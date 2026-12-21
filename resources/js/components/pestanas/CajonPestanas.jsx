import { useEffect, useRef, useState } from 'react';
import { X } from 'lucide-react';
import { cn } from '../ui';
import { IconoModulo } from '../iconos';

// Cuánto hay que deslizar el dedo para que el cajón se abra o se cierre.
const UMBRAL = 60;
const ANCHO_BORDE = 18;

/**
 * Las pestañas abiertas en el celular: en vez de la franja de arriba, un cajón
 * que sale por la izquierda al deslizar el dedo desde el borde (o con el botón
 * de la cabecera) y se va deslizándolo de vuelta o tocando afuera.
 */
export default function CajonPestanas({
    abierto,
    onAbrir,
    onCerrarCajon,
    pestanas,
    activa,
    onElegir,
    onCerrar,
    onCerrarOtras,
}) {
    const cajon = useRef(null);
    // Mientras el dedo arrastra: cuánto se ha corrido el cajón (null = sin arrastre).
    const [corrido, setCorrido] = useState(/** @type {number | null} */ (null));
    const cerrable = pestanas.length > 1;

    useEffect(() => {
        if (!abierto) return;
        const alTeclear = (e) => e.key === 'Escape' && onCerrarCajon();
        window.addEventListener('keydown', alTeclear);
        return () => window.removeEventListener('keydown', alTeclear);
    }, [abierto, onCerrarCajon]);

    /** Sigue al dedo; al soltar decide si queda abierto o cerrado. */
    const arrastrar = (desdeAbierto) => (e) => {
        if (e.button !== undefined && e.button !== 0) return;
        if (desdeAbierto && e.target.closest('button, [role="tab"]') && e.pointerType === 'mouse') return;
        const x0 = e.clientX;
        const y0 = e.clientY;
        const ancho = cajon.current?.offsetWidth ?? 288;
        let horizontal = null;
        let dx = 0;

        const alMover = (ev) => {
            dx = ev.clientX - x0;
            if (horizontal === null) {
                if (Math.abs(dx) < 6 && Math.abs(ev.clientY - y0) < 6) return;
                horizontal = Math.abs(dx) > Math.abs(ev.clientY - y0);
            }
            if (!horizontal) return;
            setCorrido(desdeAbierto ? Math.min(0, dx) : Math.max(-ancho, Math.min(0, dx - ancho)));
        };
        const alSoltar = () => {
            window.removeEventListener('pointermove', alMover);
            window.removeEventListener('pointerup', alSoltar);
            window.removeEventListener('pointercancel', alSoltar);
            setCorrido(null);
            if (!horizontal) return;
            if (desdeAbierto && dx < -UMBRAL) onCerrarCajon();
            if (!desdeAbierto && dx > UMBRAL) onAbrir();
        };

        window.addEventListener('pointermove', alMover);
        window.addEventListener('pointerup', alSoltar);
        window.addEventListener('pointercancel', alSoltar);
    };

    const visible = abierto || corrido !== null;
    const ancho = cajon.current?.offsetWidth ?? 288;
    const opacidad = corrido === null ? (abierto ? 1 : 0) : 1 + corrido / ancho;

    return (
        <>
            {/* El borde izquierdo de la pantalla: desde aquí se desliza el dedo para abrirlo. */}
            {!abierto && (
                <div
                    aria-hidden="true"
                    onPointerDown={arrastrar(false)}
                    style={{ width: ANCHO_BORDE }}
                    className="fixed inset-y-0 left-0 z-40 touch-pan-y lg:hidden"
                />
            )}

            <div
                aria-hidden="true"
                onClick={onCerrarCajon}
                style={{ opacity: opacidad }}
                className={cn(
                    'fixed inset-0 z-[60] bg-slate-900/40 lg:hidden',
                    corrido === null && 'transition-opacity duration-200',
                    !visible && 'pointer-events-none',
                )}
            />

            <nav
                ref={cajon}
                aria-label="Pestañas abiertas"
                aria-hidden={!visible}
                inert={!visible || undefined}
                onPointerDown={arrastrar(true)}
                style={corrido !== null ? { transform: `translateX(${corrido}px)` } : undefined}
                className={cn(
                    'fixed inset-y-0 left-0 z-[61] flex w-72 max-w-[85vw] touch-pan-y flex-col bg-white pt-[env(safe-area-inset-top)] shadow-2xl lg:hidden',
                    corrido === null && 'transition-transform duration-200 ease-out',
                    corrido === null && (abierto ? 'translate-x-0' : '-translate-x-full'),
                )}
            >
                <div className="flex items-center justify-between border-b border-slate-100 px-4 py-3">
                    <p className="text-sm font-semibold text-slate-900">
                        Pestañas abiertas <span className="text-slate-400">· {pestanas.length}</span>
                    </p>
                    <button
                        type="button"
                        onClick={onCerrarCajon}
                        aria-label="Cerrar"
                        className="inline-flex size-8 cursor-pointer items-center justify-center rounded-full text-slate-500 hover:bg-slate-100"
                    >
                        <X size={18} aria-hidden />
                    </button>
                </div>

                <div
                    role="tablist"
                    aria-orientation="vertical"
                    className="flex-1 touch-pan-y space-y-1 overflow-y-auto p-2"
                >
                    {pestanas.map((p) => {
                        const esActiva = p.clave === activa;
                        return (
                            <div
                                key={p.clave}
                                role="tab"
                                data-sys={p.sys}
                                aria-selected={esActiva}
                                tabIndex={0}
                                onClick={() => {
                                    onElegir(p.clave);
                                    onCerrarCajon();
                                }}
                                onKeyDown={(e) => {
                                    if (e.key === 'Enter' || e.key === ' ') {
                                        e.preventDefault();
                                        onElegir(p.clave);
                                        onCerrarCajon();
                                    }
                                }}
                                className={cn(
                                    'relative flex h-11 cursor-pointer select-none items-center gap-3 rounded-xl pl-3 pr-1 text-sm text-primary-700 outline-none',
                                    'focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary-600',
                                    esActiva ? 'bg-primary-600/10 font-semibold' : 'font-medium active:bg-slate-100',
                                )}
                            >
                                {esActiva && (
                                    <span
                                        aria-hidden="true"
                                        className="absolute inset-y-2 left-0 w-1 rounded-full sys-gradient"
                                    />
                                )}
                                <IconoModulo icon={p.icono} sys={p.sys} size={18} className="shrink-0" />
                                <span className="flex-1 truncate">
                                    <span className="text-grad">{p.etiqueta}</span>
                                </span>
                                {cerrable && (
                                    <button
                                        type="button"
                                        aria-label={`Cerrar ${p.etiqueta}`}
                                        onClick={(e) => {
                                            e.stopPropagation();
                                            onCerrar(p.clave);
                                        }}
                                        className="inline-flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-full text-slate-400 hover:bg-black/5 hover:text-slate-900"
                                    >
                                        <X size={16} aria-hidden />
                                    </button>
                                )}
                            </div>
                        );
                    })}
                </div>

                {cerrable && (
                    <div className="border-t border-slate-100 p-3 pb-[calc(0.75rem+env(safe-area-inset-bottom))]">
                        <button
                            type="button"
                            onClick={() => onCerrarOtras(activa)}
                            className="w-full cursor-pointer rounded-xl border border-slate-200 py-2.5 text-sm font-semibold text-slate-700 hover:bg-slate-50"
                        >
                            Cerrar las demás
                        </button>
                    </div>
                )}
            </nav>
        </>
    );
}

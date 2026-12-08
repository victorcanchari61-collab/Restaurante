import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import { X } from 'lucide-react';
import { cn } from '../ui';
import { IconoModulo } from '../iconos';
import MenuContextual from './MenuContextual';
import { idPestana } from './estadoPestanas';
import { useMenuContextual } from './useMenuContextual';

const UMBRAL_ARRASTRE = 5;
const DURACION = 160;
const CURVA = 'cubic-bezier(0.2, 0, 0, 1)';
// Pausa antes de esconderla: evita que parpadee si el cursor se desvía un instante.
const PAUSA_OCULTAR = 400;
// Al abrir una pestaña nueva la columna se asoma este rato para mostrar dónde quedó.
const ASOMO = 1500;

const sinMovimiento = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches;

/**
 * Las pestañas de trabajo en una columna flotante a un costado (para cuando la
 * navegación es la barra inferior). Mismo comportamiento que la barra de
 * arriba: arrastrar para ordenar, clic derecho, clic central y teclado.
 *
 * Con `autoOcultar` se esconde fuera de la pantalla y vuelve al acercar el
 * mouse al borde; sigue a la vista mientras se arrastra o hay un menú abierto.
 */
export default function ColumnaPestanas({
    pestanas,
    activa,
    onElegir,
    onCerrar,
    onMover,
    opcionesDe,
    lado,
    autoOcultar,
}) {
    const derecha = lado === 'derecha';
    const cerrable = pestanas.length > 1;
    const lista = useRef(null);
    const menu = useMenuContextual();
    const [arrastre, setArrastre] = useState(null);

    const [cerca, setCerca] = useState(false);
    const pausa = useRef(undefined);
    const visible = !autoOcultar || cerca || menu.estado !== null || arrastre !== null;
    const mostrar = () => {
        window.clearTimeout(pausa.current);
        setCerca(true);
    };
    const ocultar = (espera = PAUSA_OCULTAR) => {
        window.clearTimeout(pausa.current);
        pausa.current = window.setTimeout(() => setCerca(false), espera);
    };
    useEffect(() => () => window.clearTimeout(pausa.current), []);

    useEffect(() => {
        lista.current?.querySelector('[aria-selected="true"]')?.scrollIntoView({ block: 'nearest' });
    }, [activa, pestanas.length]);

    const soltada = useRef(null);
    const anteriores = useRef(null);
    useLayoutEffect(() => {
        const claves = pestanas.map((p) => p.clave);
        const antes = anteriores.current;
        anteriores.current = claves;
        const nuevas = antes && claves.length > antes.length ? claves.filter((c) => !antes.includes(c)) : [];

        if (nuevas.length > 0 && autoOcultar && !cerca) {
            setCerca(true);
            ocultar(ASOMO);
        }
        if (sinMovimiento()) {
            soltada.current = null;
            return;
        }

        const s = soltada.current;
        soltada.current = null;
        if (s) {
            const el = document.getElementById(idPestana(s.clave));
            const delta = el ? s.top - el.getBoundingClientRect().top : 0;
            if (el && Math.abs(delta) > 0.5) {
                el.animate([{ transform: `translateY(${delta}px)` }, { transform: 'none' }], {
                    duration: DURACION,
                    easing: CURVA,
                });
            }
        }

        for (const clave of nuevas) {
            document
                .getElementById(idPestana(clave))
                ?.animate(
                    [{ offset: 0, maxHeight: '0px', opacity: 0, transform: `translateX(${derecha ? 16 : -16}px)` }],
                    { duration: 200, easing: 'ease-out' },
                );
        }
    }, [pestanas]);

    const alApretar = (i) => (e) => {
        if (e.button !== 0 || e.target.closest('button')) return;
        const clave = pestanas[i].clave;
        const y0 = e.clientY;
        let actual = null;

        const alMover = (ev) => {
            const movido = ev.clientY - y0;
            if (!actual) {
                if (Math.abs(movido) < UMBRAL_ARRASTRE || !lista.current) return;
                const cajas = [...lista.current.querySelectorAll('[role="tab"]')].map((el) => {
                    const r = el.getBoundingClientRect();
                    return { top: r.top, height: r.height };
                });
                actual = { clave, desde: i, cajas, dy: 0, hacia: i };
            }
            const { cajas } = actual;
            const propia = cajas[i];
            const ultima = cajas[cajas.length - 1];
            const dy = Math.max(
                cajas[0].top - propia.top,
                Math.min(ultima.top + ultima.height - propia.top - propia.height, movido),
            );
            const centro = propia.top + dy + propia.height / 2;
            const hacia = cajas.filter((c, j) => j !== i && c.top + c.height / 2 < centro).length;
            actual = { ...actual, dy, hacia };
            setArrastre(actual);
        };

        const alSoltar = () => {
            window.removeEventListener('pointermove', alMover);
            window.removeEventListener('pointerup', alSoltar);
            window.removeEventListener('pointercancel', alSoltar);
            if (!actual) return;
            soltada.current = { clave, top: actual.cajas[i].top + actual.dy };
            setArrastre(null);
            if (actual.hacia !== actual.desde) onMover(clave, actual.hacia);
        };

        window.addEventListener('pointermove', alMover);
        window.addEventListener('pointerup', alSoltar);
        window.addEventListener('pointercancel', alSoltar);
    };

    const estiloDe = (i) => {
        if (!arrastre) return undefined;
        if (i === arrastre.desde) return { transform: `translateY(${arrastre.dy}px)`, zIndex: 20 };
        const { desde, hacia } = arrastre;
        const alto = arrastre.cajas[desde].height + 2;
        const corrida =
            desde < hacia && i > desde && i <= hacia ? -alto : hacia < desde && i >= hacia && i < desde ? alto : 0;
        return {
            transform: corrida ? `translateY(${corrida}px)` : undefined,
            transition: `transform ${DURACION}ms ${CURVA}`,
        };
    };

    const ir = (a) => {
        const siguiente = pestanas[(a + pestanas.length) % pestanas.length];
        onElegir(siguiente.clave);
        requestAnimationFrame(() => document.getElementById(idPestana(siguiente.clave))?.focus());
    };

    const correr = (i, a) => {
        if (a < 0 || a >= pestanas.length) return;
        const { clave } = pestanas[i];
        onMover(clave, a);
        requestAnimationFrame(() => document.getElementById(idPestana(clave))?.focus());
    };

    const alTeclear = (i) => (e) => {
        const correrla = e.ctrlKey && e.shiftKey;
        switch (e.key) {
            case 'ArrowDown':
                e.preventDefault();
                return correrla ? correr(i, i + 1) : ir(i + 1);
            case 'ArrowUp':
                e.preventDefault();
                return correrla ? correr(i, i - 1) : ir(i - 1);
            case 'Home':
                e.preventDefault();
                return ir(0);
            case 'End':
                e.preventDefault();
                return ir(pestanas.length - 1);
            case 'Delete':
                if (cerrable) onCerrar(pestanas[i].clave);
        }
    };

    return (
        <>
            {autoOcultar && (
                <div
                    aria-hidden="true"
                    onMouseEnter={mostrar}
                    onMouseLeave={() => ocultar()}
                    className={cn(
                        'fixed inset-y-0 z-40 hidden w-3 [@media(hover:hover)]:block',
                        derecha ? 'right-0' : 'left-0',
                    )}
                >
                    <span
                        className={cn(
                            'absolute top-1/2 h-24 w-1 -translate-y-1/2 rounded-full bg-slate-300 transition-opacity duration-200',
                            derecha ? 'right-1' : 'left-1',
                            visible && 'opacity-0',
                        )}
                    />
                </div>
            )}

            <nav
                aria-label="Pestañas abiertas"
                onMouseEnter={autoOcultar ? mostrar : undefined}
                onMouseLeave={autoOcultar ? () => ocultar() : undefined}
                onFocus={autoOcultar ? (e) => e.target.matches(':focus-visible') && mostrar() : undefined}
                onBlur={autoOcultar ? () => ocultar() : undefined}
                className={cn(
                    'fixed top-14 z-40 flex max-h-[calc(100vh-8.5rem)] w-56 flex-col rounded-2xl border border-slate-200 bg-white p-1.5',
                    'shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)] transition-transform duration-200 ease-out',
                    derecha ? 'right-3' : 'left-3',
                    !visible &&
                        (derecha
                            ? '[@media(hover:hover)]:translate-x-[calc(100%+1.5rem)]'
                            : '[@media(hover:hover)]:-translate-x-[calc(100%+1.5rem)]'),
                )}
            >
                <p className="px-2.5 pb-1 pt-0.5 text-[11px] font-semibold uppercase tracking-wide text-slate-400">
                    Pestañas · {pestanas.length}
                </p>
                <div
                    ref={lista}
                    role="tablist"
                    aria-orientation="vertical"
                    className={cn(
                        'flex min-h-0 flex-col gap-0.5 overflow-y-auto [scrollbar-width:thin]',
                        arrastre && 'cursor-grabbing [&_[role=tab]]:cursor-grabbing',
                    )}
                >
                    {pestanas.map((p, i) => {
                        const esActiva = p.clave === activa;
                        return (
                            <div
                                key={p.clave}
                                role="tab"
                                data-sys={p.sys}
                                id={idPestana(p.clave)}
                                aria-selected={esActiva}
                                tabIndex={esActiva ? 0 : -1}
                                title={p.titulo ?? p.etiqueta}
                                style={estiloDe(i)}
                                onClick={() => onElegir(p.clave)}
                                onKeyDown={alTeclear(i)}
                                onContextMenu={(e) => menu.abrir(e, p.clave)}
                                onPointerDown={alApretar(i)}
                                onMouseDown={(e) => e.preventDefault()}
                                onAuxClick={(e) => {
                                    if (e.button === 1 && cerrable) onCerrar(p.clave);
                                }}
                                className={cn(
                                    'group relative flex h-8 shrink-0 cursor-pointer items-center gap-2 overflow-hidden rounded-lg pl-3 pr-1',
                                    'select-none text-xs text-primary-700 outline-none',
                                    'focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-primary-600',
                                    esActiva ? 'bg-primary-600/10 font-semibold' : 'font-medium hover:bg-slate-100',
                                )}
                            >
                                {esActiva && (
                                    <span
                                        aria-hidden="true"
                                        className={cn(
                                            'absolute inset-y-1.5 w-0.5 rounded-full sys-gradient',
                                            derecha ? 'right-0' : 'left-0',
                                        )}
                                    />
                                )}
                                <IconoModulo icon={p.icono} sys={p.sys} size={15} className="shrink-0" />
                                <span className="flex-1 truncate">
                                    <span className="text-grad">{p.etiqueta}</span>
                                </span>
                                {cerrable && (
                                    <button
                                        type="button"
                                        tabIndex={-1}
                                        aria-label={`Cerrar ${p.etiqueta}`}
                                        onClick={(e) => {
                                            e.stopPropagation();
                                            onCerrar(p.clave);
                                        }}
                                        className={cn(
                                            'inline-flex size-5 shrink-0 cursor-pointer items-center justify-center rounded-full text-slate-400',
                                            'hover:bg-black/10 hover:text-slate-900',
                                            esActiva
                                                ? 'opacity-100'
                                                : 'opacity-0 group-hover:opacity-100 [@media(hover:none)]:opacity-100',
                                        )}
                                    >
                                        <X size={12} aria-hidden />
                                    </button>
                                )}
                            </div>
                        );
                    })}
                </div>
            </nav>

            {menu.estado && (
                <MenuContextual
                    x={menu.estado.x}
                    y={menu.estado.y}
                    opciones={opcionesDe(menu.estado.dato)}
                    onCerrar={menu.cerrar}
                />
            )}
        </>
    );
}

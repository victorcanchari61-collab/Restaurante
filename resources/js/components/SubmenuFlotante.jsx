import { useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ChevronRight } from 'lucide-react';
import { useAccesosAlPasar } from './accesos/useAccesosAlPasar';
import { cn } from './ui';
import { IconoModulo } from './iconos';
import { Contador, useAvisos } from '../lib/avisos';

const ANCHO = 224; // w-56

function coincide(pathname, to) {
    return pathname === to || pathname.startsWith(`${to}/`);
}

/**
 * Las vistas de un módulo en un panel flotante, anclado a su botón:
 * al costado del sider contraído, encima de la barra inferior o debajo de la
 * barra superior. Se pinta en un portal porque dentro de la barra o del sider
 * quedaría recortado.
 */
export default function SubmenuFlotante({
    group,
    ancla,
    activePath,
    onSelect,
    onCerrar,
    colocacion = 'abajo',
    lado = 'izquierda',
}) {
    const aviso = useAvisos();
    const ref = useRef(null);
    const [visible, setVisible] = useState(false);
    const [pos, setPos] = useState(null);
    const arriba = colocacion === 'arriba';
    const costado = colocacion === 'derecha';
    const siderDerecha = lado === 'derecha';
    const accesos = useAccesosAlPasar({ onAbrirVista: onSelect, onElegido: onCerrar });
    const refAccesos = accesos.refPanel;

    useEffect(() => {
        const colocar = () => {
            const r = ancla.getBoundingClientRect();
            const alto = 52 + group.items.length * 36;

            if (costado) {
                // Se ancla al borde del sider, no al del icono: si no, el panel
                // se monta sobre la propia barra porque el botón está centrado.
                const barra = ancla.closest('aside')?.getBoundingClientRect();
                const borde = siderDerecha ? (barra?.left ?? r.left) : (barra?.right ?? r.right);
                setPos({
                    top: Math.min(r.top, Math.max(8, window.innerHeight - alto - 8)),
                    left: siderDerecha ? Math.max(8, borde - 8 - ANCHO) : borde + 8,
                });
                return;
            }

            // Centrado sobre el botón, sin salirse de la pantalla.
            const centro = r.left + r.width / 2 - ANCHO / 2;
            const left = Math.min(Math.max(8, centro), window.innerWidth - ANCHO - 8);

            if (arriba) {
                setPos({ bottom: window.innerHeight - r.top + 8, left });
            } else {
                setPos({
                    top: Math.min(r.bottom + 8, Math.max(8, window.innerHeight - alto - 8)),
                    left,
                });
            }
        };

        colocar();
        const id = requestAnimationFrame(() => setVisible(true));

        const fuera = (e) => {
            const dentro = [ref.current, refAccesos.current, ancla].some((caja) => caja?.contains(e.target));
            if (!dentro) onCerrar();
        };
        const escape = (e) => e.key === 'Escape' && onCerrar();

        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        window.addEventListener('resize', colocar);
        window.addEventListener('scroll', colocar, true);

        return () => {
            cancelAnimationFrame(id);
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
            window.removeEventListener('resize', colocar);
            window.removeEventListener('scroll', colocar, true);
        };
    }, [ancla, arriba, costado, group.items.length, onCerrar, refAccesos, siderDerecha]);

    if (!pos) return null;

    return createPortal(
        <>
            <div
                ref={ref}
                role="menu"
                onMouseLeave={accesos.salir}
                data-sys={group.sys}
                style={{ top: pos.top, bottom: pos.bottom, left: pos.left }}
                className={cn(
                    'fixed z-50 max-h-[70vh] w-56 overflow-y-auto rounded-[20px] border border-slate-200 bg-white p-1.5 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)] transition-all duration-150',
                    arriba ? 'origin-bottom' : costado ? (siderDerecha ? 'origin-right' : 'origin-left') : 'origin-top',
                    visible
                        ? 'translate-x-0 translate-y-0 scale-100 opacity-100'
                        : arriba
                          ? 'translate-y-2 scale-95 opacity-0'
                          : costado
                            ? siderDerecha
                                ? 'translate-x-2 scale-95 opacity-0'
                                : '-translate-x-2 scale-95 opacity-0'
                            : '-translate-y-2 scale-95 opacity-0',
                )}
            >
                <p className="px-2.5 pb-2 pt-1 text-[11px] font-semibold uppercase tracking-wider text-primary-700">
                    {group.label}
                </p>

                {group.items.map((item) => {
                    const activo = coincide(activePath, item.to);
                    const mostrando = accesos.mostrando(item.to);
                    return (
                        <button
                            key={item.to}
                            type="button"
                            role="menuitem"
                            aria-current={activo ? 'page' : undefined}
                            onClick={() => onSelect(item.to)}
                            onMouseEnter={(e) => {
                                const lista = ref.current?.getBoundingClientRect();
                                if (lista)
                                    accesos.entrar(item, group.sys, e.currentTarget.getBoundingClientRect(), lista);
                            }}
                            className={cn(
                                // Todas llevan el borde (transparente) para que el texto no salte
                                // al marcarse la activa. La activa: borde fino alrededor y uno
                                // grueso a la izquierda.
                                'flex w-full cursor-pointer items-center gap-2.5 rounded-lg border border-l-[3px] px-2.5 py-1.5 text-[13px] transition-colors',
                                activo
                                    ? 'border-primary-600/30 border-l-primary-600 bg-primary-600/10 font-semibold text-primary-700'
                                    : 'border-transparent text-slate-500 hover:bg-slate-50 hover:text-slate-900',
                                !activo && mostrando && 'bg-slate-50 text-slate-900',
                            )}
                        >
                            <IconoModulo icon={item.icon} sys={group.sys} size={15} className="shrink-0" />
                            <span className="flex-1 truncate text-left">{item.label}</span>
                            <Contador n={aviso(item.to)} />
                            {/* Avisa que al lado hay más: los botones de esa vista. */}
                            {accesos.tieneAccesos(item.to) && (
                                <ChevronRight
                                    size={14}
                                    aria-hidden="true"
                                    className={cn(
                                        'shrink-0 transition-opacity',
                                        mostrando ? 'opacity-100' : 'opacity-40',
                                    )}
                                />
                            )}
                        </button>
                    );
                })}
            </div>
            {accesos.panel}
        </>,
        document.body,
    );
}

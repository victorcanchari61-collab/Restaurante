import { ArrowUpRight, Download, Plus, Upload } from 'lucide-react';
import { cn } from '../ui';

const ANCHO = 208; // w-52

/** El icono de un acceso, según lo que hace el botón. */
function IconoAcceso({ etiqueta }) {
    const props = { size: 12, strokeWidth: 2.5 };
    if (/^(Nuev|Crear|Agregar)/.test(etiqueta)) return <Plus {...props} />;
    if (etiqueta.startsWith('Importar')) return <Upload {...props} />;
    if (/^(Exportar|Descargar)/.test(etiqueta)) return <Download {...props} />;
    return <ArrowUpRight {...props} />;
}

/**
 * El panel con los botones de una vista, pegado a la lista del menú a la altura
 * del renglón de esa vista. Va a la derecha y, si no entra, a la izquierda.
 *
 *   abierto — { item, sys, fila, borde }: la vista, su color, el renglón y la lista
 */
export default function PanelAccesos({
    refPanel,
    abierto: { item, sys, fila, borde },
    accesos,
    onEntrar,
    onSalir,
    onElegir,
}) {
    const aLaDerecha = borde.right + 6 + ANCHO <= window.innerWidth - 8;
    const left = aLaDerecha ? borde.right + 6 : Math.max(8, borde.left - 6 - ANCHO);
    // Arriba va el título (unos 30px): se sube para que el primer botón quede a la altura del renglón.
    const alto = Math.min(40 + accesos.length * 34, window.innerHeight * 0.7);
    const top = Math.max(8, Math.min(fila.top - 34, window.innerHeight - alto - 8));

    return (
        <div
            ref={refPanel}
            data-sys={sys}
            role="menu"
            aria-label={`Acciones de ${item.label}`}
            style={{ top, left }}
            onMouseEnter={onEntrar}
            onMouseLeave={onSalir}
            className={cn(
                'fixed z-50 max-h-[70vh] w-52 overflow-y-auto rounded-[20px] border border-slate-200 bg-white p-1.5',
                'shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]',
                'transition-[opacity,translate] duration-100 starting:opacity-0',
                aLaDerecha ? 'starting:-translate-x-1' : 'starting:translate-x-1',
            )}
        >
            <p className="truncate px-2.5 pb-2 pt-1 text-[11px] font-semibold uppercase tracking-wider text-primary-700">
                {item.label}
            </p>

            {accesos.map((acceso) => (
                <button
                    key={acceso.etiqueta}
                    type="button"
                    role="menuitem"
                    onClick={() => onElegir(acceso)}
                    className="flex w-full cursor-pointer items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-[13px] text-slate-500 transition-colors hover:bg-primary-600/10 hover:text-primary-700"
                >
                    <span className="inline-flex size-5 shrink-0 items-center justify-center rounded-md bg-primary-600/10 text-primary-600">
                        <IconoAcceso etiqueta={acceso.etiqueta} />
                    </span>
                    <span className="flex-1 truncate text-left">{acceso.etiqueta}</span>
                </button>
            ))}
        </div>
    );
}

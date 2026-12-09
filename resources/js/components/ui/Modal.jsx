import { useContext, useEffect } from 'react';
import { createPortal } from 'react-dom';
import { X } from 'lucide-react';
import { VistaEnFondoContexto } from '../accesos/contextos';
import { cn } from './cn';

/** El ancho máximo solo aplica desde `sm`: en el celular el modal ocupa todo el ancho. */
const sizes = {
    sm: 'sm:max-w-sm',
    md: 'sm:max-w-md',
    lg: 'sm:max-w-lg',
    xl: 'sm:max-w-2xl',
    '2xl': 'sm:max-w-4xl',
    '3xl': 'sm:max-w-6xl',
};

/**
 * Ventana modal: una franja con el degradado del módulo y el título, el contenido
 * y los botones al pie. En pantallas chicas es una hoja inferior: sube desde
 * abajo, ocupa todo el ancho y se desplaza por dentro.
 *
 * La franja lleva solo el título. `mensaje` es para lo que la persona necesita
 * leer antes de decidir (qué se va a eliminar, qué pasa con el stock): va al
 * inicio del contenido.
 *
 * `lado="derecha"` lo vuelve un panel pegado al borde derecho, de todo el alto (los filtros).
 */
export default function Modal({ open, onClose, title, mensaje, footer, size = 'md', lado = 'centro', children }) {
    const panel = lado === 'derecha';
    const sys = useContext(VistaEnFondoContexto)?.sys;

    useEffect(() => {
        if (!open) return;

        const handler = (e) => {
            if (e.key === 'Escape') onClose();
        };
        document.addEventListener('keydown', handler);
        document.body.style.overflow = 'hidden';

        return () => {
            document.removeEventListener('keydown', handler);
            document.body.style.overflow = '';
        };
    }, [open, onClose]);

    if (!open) return null;

    return createPortal(
        <div
            data-sys={sys}
            className={cn(
                'fixed inset-0 z-[100] flex',
                panel ? 'justify-end' : 'items-end justify-center sm:items-center sm:p-4',
            )}
        >
            <div
                className="fixed inset-0 animate-[fade-in_0.2s_ease-out] bg-black/45 backdrop-blur-[2px] motion-reduce:animate-none"
                onClick={onClose}
                aria-hidden="true"
            />
            <div
                role="dialog"
                aria-modal="true"
                aria-label={title}
                className={cn(
                    'relative z-10 flex w-full flex-col overflow-hidden bg-white shadow-2xl motion-reduce:animate-none',
                    panel
                        ? 'h-dvh animate-[panel-in_0.28s_cubic-bezier(0.22,1,0.36,1)] sm:rounded-l-[20px]'
                        : cn(
                              'max-h-[92dvh] animate-[sheet-in_0.28s_cubic-bezier(0.22,1,0.36,1)] rounded-t-[20px]',
                              'sm:max-h-[90vh] sm:animate-none sm:rounded-[20px]',
                          ),
                    sizes[size],
                )}
            >
                <div className="sys-gradient flex shrink-0 items-center justify-between gap-3 px-4 py-2.5 text-white">
                    <h2 className="min-w-0 truncate text-sm font-bold leading-6">{title}</h2>

                    {/* Con botones al pie ya hay cómo cerrar; en el celular la X se queda. */}
                    <button
                        type="button"
                        onClick={onClose}
                        aria-label="Cerrar"
                        className={cn(
                            'shrink-0 cursor-pointer rounded-lg p-1 text-white/80 transition hover:bg-white/15 hover:text-white',
                            footer && 'sm:hidden',
                        )}
                    >
                        <X size={16} />
                    </button>
                </div>

                <div className="flex-1 overflow-y-auto overscroll-contain px-5 py-4">
                    {mensaje && <p className={cn('text-sm text-slate-700', children && 'mb-3')}>{mensaje}</p>}
                    {children}
                </div>

                {footer && (
                    <div className="flex shrink-0 flex-wrap items-center justify-end gap-2 border-t border-slate-200 px-5 pb-[max(0.75rem,env(safe-area-inset-bottom))] pt-3 max-sm:[&>*]:flex-1">
                        {footer}
                    </div>
                )}
            </div>
        </div>,
        document.body,
    );
}

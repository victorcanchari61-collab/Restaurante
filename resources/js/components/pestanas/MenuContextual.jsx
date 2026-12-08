import { useEffect, useLayoutEffect, useRef } from 'react';
import { createPortal } from 'react-dom';
import { cn } from '../ui';

/**
 * Menú de clic derecho. Se abre en el puntero, no se sale de la pantalla y se
 * cierra con un clic fuera, Escape, scroll o al cambiar el tamaño.
 */
export default function MenuContextual({ x, y, opciones, onCerrar }) {
    const ref = useRef(null);

    // Se mide ya pintado y se corrige directo en el DOM: sin estado extra ni parpadeo.
    useLayoutEffect(() => {
        const el = ref.current;
        if (!el) return;
        const { width, height } = el.getBoundingClientRect();
        el.style.left = `${Math.max(8, Math.min(x, window.innerWidth - width - 8))}px`;
        el.style.top = `${Math.max(8, Math.min(y, window.innerHeight - height - 8))}px`;
    }, [x, y, opciones.length]);

    useEffect(() => {
        const fuera = (e) => {
            if (!ref.current?.contains(e.target)) onCerrar();
        };
        const escape = (e) => e.key === 'Escape' && onCerrar();
        document.addEventListener('mousedown', fuera);
        document.addEventListener('keydown', escape);
        window.addEventListener('resize', onCerrar);
        window.addEventListener('blur', onCerrar);
        window.addEventListener('scroll', onCerrar, true);
        ref.current?.querySelector('button:not(:disabled)')?.focus();
        return () => {
            document.removeEventListener('mousedown', fuera);
            document.removeEventListener('keydown', escape);
            window.removeEventListener('resize', onCerrar);
            window.removeEventListener('blur', onCerrar);
            window.removeEventListener('scroll', onCerrar, true);
        };
    }, [onCerrar]);

    // Flechas arriba/abajo recorren las opciones habilitadas.
    const alTeclear = (e) => {
        if (e.key !== 'ArrowDown' && e.key !== 'ArrowUp') return;
        e.preventDefault();
        const botones = [...e.currentTarget.querySelectorAll('button:not(:disabled)')];
        if (!botones.length) return;
        const en = botones.indexOf(document.activeElement);
        const siguiente = e.key === 'ArrowDown' ? en + 1 : en - 1;
        botones[(siguiente + botones.length) % botones.length].focus();
    };

    return createPortal(
        <div
            ref={ref}
            role="menu"
            onKeyDown={alTeclear}
            onContextMenu={(e) => e.preventDefault()}
            style={{ left: x, top: y }}
            className="fixed z-[70] min-w-48 rounded-xl border border-edge bg-white p-1 shadow-xl"
        >
            {opciones.map((o) => (
                <button
                    key={o.etiqueta}
                    type="button"
                    role="menuitem"
                    disabled={o.desactivada}
                    onClick={() => {
                        onCerrar();
                        o.onElegir();
                    }}
                    className={cn(
                        'flex w-full cursor-pointer items-center gap-2 rounded-lg px-2.5 py-1.5 text-left text-[13px] text-gray-900 outline-none',
                        'hover:bg-gray-50 focus-visible:bg-gray-50 disabled:cursor-not-allowed disabled:opacity-45',
                    )}
                >
                    {o.icono && <o.icono size={15} className="shrink-0 text-gray-400" />}
                    <span className="flex-1">{o.etiqueta}</span>
                    {o.nota && <span className="text-[11px] text-gray-400">{o.nota}</span>}
                </button>
            ))}
        </div>,
        document.body,
    );
}

import { useEffect, type ReactNode } from 'react';

/**
 * La carta pública que abre el cliente desde el QR de su mesa: sin menú del personal ni sesión,
 * pensada para el celular.
 */
export default function CartaLayout({ children }: { children: ReactNode }) {
    // El cliente no eligió el tema oscuro del panel: la carta siempre va en claro.
    useEffect(() => {
        document.documentElement.dataset.tema = 'claro';
    }, []);

    return (
        <div className="min-h-screen bg-stone-50 text-slate-900">
            <div className="mx-auto min-h-screen max-w-xl bg-white shadow-sm">{children}</div>
        </div>
    );
}

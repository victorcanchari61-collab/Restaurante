import { usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import Layout from '@/components/Layout';
import SolicitarPermiso, { type PermisoNegado } from '@/components/permisos/SolicitarPermiso';
import { useEnVivo } from '@/hooks/useEnVivo';
import type { SharedProps } from '@/types';

/**
 * La estructura de brother (pestañas, menú lateral o barras, cuenta y tema) alrededor
 * de cada página, más el aviso flotante que dejan las acciones, el pedido de permiso
 * cuando el servidor niega algo y el refresco en vivo cuando otro cambia datos.
 */
export default function AppLayout({ children }: { title?: string; children: ReactNode }) {
    const { flash } = usePage<SharedProps>();
    const [toast, setToast] = useState<string | null>(null);
    const [solicitud, setSolicitud] = useState<{ negado: PermisoNegado | null } | null>(null);
    useEnVivo();

    useEffect(() => {
        const negado = flash.permiso_negado as PermisoNegado | undefined;
        if (negado?.permiso) setSolicitud({ negado });
        if (typeof flash.toast !== 'string') return;
        setToast(flash.toast);
        const t = setTimeout(() => setToast(null), 3000);
        return () => clearTimeout(t);
    }, [flash]);

    useEffect(() => {
        const abrir = () => setSolicitud({ negado: null });
        window.addEventListener('solicitar-permiso', abrir);
        return () => window.removeEventListener('solicitar-permiso', abrir);
    }, []);

    return (
        <>
            <Layout>{children}</Layout>
            {solicitud && <SolicitarPermiso negado={solicitud.negado} onCerrar={() => setSolicitud(null)} />}
            {toast && (
                <div className="fixed right-4 bottom-20 z-[110] animate-[toast-in_0.25s_ease-out] rounded-lg bg-slate-900 px-4 py-2.5 text-sm text-white shadow-lg lg:bottom-4">
                    {toast}
                </div>
            )}
        </>
    );
}

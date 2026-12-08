import { usePage } from '@inertiajs/react';
import { useEffect, useState, type ReactNode } from 'react';
import Layout from '@/components/Layout';
import type { SharedProps } from '@/types';

/**
 * La estructura de brother (pestañas, menú lateral o barras, cuenta y tema) alrededor
 * de cada página, más el aviso flotante que dejan las acciones.
 */
export default function AppLayout({ children }: { title?: string; children: ReactNode }) {
    const { flash } = usePage<SharedProps>();
    const [toast, setToast] = useState<string | null>(null);

    useEffect(() => {
        if (typeof flash.toast !== 'string') return;
        setToast(flash.toast);
        const t = setTimeout(() => setToast(null), 3000);
        return () => clearTimeout(t);
    }, [flash]);

    return (
        <>
            <Layout>{children}</Layout>
            {toast && (
                <div className="fixed right-4 bottom-20 z-[110] animate-[toast-in_0.25s_ease-out] rounded-lg bg-slate-900 px-4 py-2.5 text-sm text-white shadow-lg lg:bottom-4">
                    {toast}
                </div>
            )}
        </>
    );
}

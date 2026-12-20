import { Head } from '@inertiajs/react';
import { BarChart3, LayoutDashboard, ShieldQuestion } from 'lucide-react';
import { Encabezado, General, type Tablero } from '@/components/graficos/Tableros';
import AppLayout from '@/layouts/AppLayout';

/**
 * Dashboard general: las cifras del negocio. Las demás vistas (Ventas, Finanzas, Equipo y En vivo)
 * van aparte en el menú; los permisos se piden desde el menú de la cuenta.
 */
export default function Dashboard({ tablero }: { tablero: Tablero | null }) {
    return (
        <AppLayout title="Dashboard">
            <Head title="Dashboard" />

            {tablero ? (
                <>
                    <Encabezado
                        tablero={tablero}
                        titulo="Dashboard general"
                        icono={<LayoutDashboard className="h-5 w-5" />}
                    />
                    <div key={tablero.rango}>
                        <General tablero={tablero} />
                    </div>
                </>
            ) : (
                <div className="animate-subir grid place-items-center rounded-2xl border border-dashed border-slate-300 bg-white px-6 py-14 text-center">
                    <span
                        data-sys="reportes"
                        className="sys-gradient mb-3 grid size-14 place-items-center rounded-2xl text-white"
                    >
                        <BarChart3 className="h-7 w-7" />
                    </span>
                    <p className="font-display text-lg font-bold text-warm-900">
                        Los gráficos del negocio son para quien ve reportes
                    </p>
                    <p className="mt-1 max-w-md text-sm text-warm-500">
                        Si los necesitas, pide el permiso «Reportes · Ver» y un administrador te lo concede.
                    </p>
                    <button
                        type="button"
                        onClick={() => window.dispatchEvent(new Event('solicitar-permiso'))}
                        className="mt-4 inline-flex cursor-pointer items-center gap-1.5 rounded-lg bg-primary-600 px-4 py-2 text-sm font-semibold text-white hover:bg-primary-700"
                    >
                        <ShieldQuestion className="h-4 w-4" />
                        Solicitar un permiso
                    </button>
                </div>
            )}
        </AppLayout>
    );
}

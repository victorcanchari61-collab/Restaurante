import { Head, router, usePage } from '@inertiajs/react';
import { BarChart3, Fingerprint, LayoutDashboard, ShieldQuestion } from 'lucide-react';
import { Badge } from '@/components/ui';
import { Encabezado, General, type Tablero } from '@/components/graficos/Tableros';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

interface Props {
    roles: string[];
    marca: { entrada: string | null; salida: string | null } | null;
    tablero: Tablero | null;
}

/**
 * Dashboard general: el saludo con la marca de asistencia y las cifras del negocio. Las demás
 * vistas (Ventas, Finanzas, Equipo y En vivo) van aparte en el menú; los permisos se piden desde el
 * menú de la cuenta.
 */
export default function Dashboard({ roles, marca, tablero }: Props) {
    const { auth } = usePage<SharedProps>().props;

    return (
        <AppLayout title="Dashboard">
            <Head title="Dashboard" />

            <div className="animate-subir mb-5 flex flex-wrap items-center gap-4 rounded-2xl border border-slate-200 bg-white p-5 shadow-sm">
                <span
                    data-sys="brand"
                    className="sys-gradient grid size-12 place-items-center rounded-full text-lg font-bold text-white"
                >
                    {auth.user?.name.charAt(0).toUpperCase()}
                </span>
                <div>
                    <p className="text-sm text-warm-500">Hola,</p>
                    <p className="font-display text-xl font-bold text-warm-900">{auth.user?.name}</p>
                </div>
                <div className="ml-auto flex flex-wrap items-center gap-1.5">
                    {marca &&
                        (marca.salida ? (
                            <span className="mr-2 text-sm text-warm-500">
                                Hoy: {marca.entrada} – {marca.salida}
                            </span>
                        ) : (
                            <button
                                type="button"
                                onClick={() => router.post('/mi-asistencia', {}, { preserveScroll: true })}
                                className="mr-2 inline-flex cursor-pointer items-center gap-1.5 rounded-lg bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700"
                            >
                                <Fingerprint className="h-4 w-4" />
                                {marca.entrada ? `Marcar salida · entraste ${marca.entrada}` : 'Marcar entrada'}
                            </button>
                        ))}
                    {roles.map((r) => (
                        <Badge key={r} variant="blue">
                            {r}
                        </Badge>
                    ))}
                </div>
            </div>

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

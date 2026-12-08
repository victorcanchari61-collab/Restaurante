import { Head } from '@inertiajs/react';
import { Building2, ShieldCheck, Users } from 'lucide-react';
import AppLayout from '@/layouts/AppLayout';

interface Props {
    stats: { sucursales: number; usuarios: number; roles: number };
}

export default function Dashboard({ stats }: Props) {
    const tarjetas = [
        { label: 'Sucursales activas', valor: stats.sucursales, icon: Building2 },
        { label: 'Usuarios activos', valor: stats.usuarios, icon: Users },
        { label: 'Roles', valor: stats.roles, icon: ShieldCheck },
    ];

    return (
        <AppLayout title="Inicio">
            <Head title="Inicio" />
            <div className="grid gap-4 sm:grid-cols-3">
                {tarjetas.map(({ label, valor, icon: Icon }, i) => (
                    <div
                        key={label}
                        style={{ animationDelay: `${i * 80}ms` }}
                        className="animate-subir rounded-xl border border-slate-200 bg-white p-5 shadow-sm"
                    >
                        <div className="flex items-center justify-between">
                            <p className="text-sm text-warm-500">{label}</p>
                            <span className="sys-gradient flex h-9 w-9 items-center justify-center rounded-lg text-white">
                                <Icon size={18} />
                            </span>
                        </div>
                        <p className="mt-3 text-3xl font-bold text-warm-900">{valor}</p>
                    </div>
                ))}
            </div>
        </AppLayout>
    );
}

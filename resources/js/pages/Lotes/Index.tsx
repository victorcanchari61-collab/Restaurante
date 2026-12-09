import { Head, router } from '@inertiajs/react';
import { type ChangeEvent } from 'react';
import Lotes, { diasParaVencer, type Lote } from '@/components/inventario/Lotes';
import PageHeader from '@/components/PageHeader';
import { Badge, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    lotes: Lote[];
    hoy: string;
    por_vencer: number;
}

export default function LotesIndex({ sucursal, sucursales, lotes, hoy, por_vencer }: Props) {
    const vencidos = lotes.filter((l) => (diasParaVencer(l, hoy) ?? 1) < 0).length;
    const porVencer = lotes.filter((l) => {
        const d = diasParaVencer(l, hoy);
        return d !== null && d >= 0 && d <= por_vencer;
    }).length;

    return (
        <AppLayout title="Lotes y vencimientos">
            <Head title="Lotes y vencimientos" />
            <PageHeader
                title={`Lotes y vencimientos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {vencidos > 0 && <Badge variant="red">{vencidos} vencidos</Badge>}
                        {porVencer > 0 && <Badge variant="amber">{porVencer} por vencer</Badge>}
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/lotes`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                    </div>
                }
            />
            <Lotes lotes={lotes} hoy={hoy} porVencer={por_vencer} />
        </AppLayout>
    );
}

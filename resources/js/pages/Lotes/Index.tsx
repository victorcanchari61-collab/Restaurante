import { Head, router } from '@inertiajs/react';
import { CalendarCheck, CalendarClock, CalendarX, Infinity as SinFecha, Layers } from 'lucide-react';
import { type ChangeEvent } from 'react';
import Lotes, { diasParaVencer, type Lote } from '@/components/inventario/Lotes';
import PageHeader from '@/components/PageHeader';
import { ConResumen, Select } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    lotes: Lote[];
    hoy: string;
    por_vencer: number;
}

export default function LotesIndex({ sucursal, sucursales, lotes, hoy, por_vencer }: Props) {
    const dias = (l: Lote) => diasParaVencer(l, hoy);
    const vencido = (l: Lote) => (dias(l) ?? 1) < 0;
    const porVencer = (l: Lote) => {
        const d = dias(l);
        return d !== null && d >= 0 && d <= por_vencer;
    };
    const vigente = (l: Lote) => {
        const d = dias(l);
        return d !== null && d > por_vencer;
    };
    const sinFecha = (l: Lote) => dias(l) === null;
    const total = lotes.length;
    const grupo = (label: string, icono: unknown, tono: string, filtro: (l: Lote) => boolean) => {
        const n = lotes.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Lotes', valor: total, icono: Layers, tono: 'modulo', todas: true },
            grupo('Vencidos', CalendarX, 'rojo', vencido),
            grupo('Por vencer', CalendarClock, 'ambar', porVencer),
            grupo('Vigentes', CalendarCheck, 'verde', vigente),
            grupo('Sin vencimiento', SinFecha, 'neutro', sinFecha),
        ],
        reparto: {
            titulo: 'Por estado',
            formato: String,
            partes: [
                { nombre: 'Vencidos', valor: lotes.filter(vencido).length, color: '#d03b3b' },
                { nombre: 'Por vencer', valor: lotes.filter(porVencer).length, color: '#eda100' },
                { nombre: 'Vigentes', valor: lotes.filter(vigente).length, color: '#0ca30c' },
                { nombre: 'Sin vencimiento', valor: lotes.filter(sinFecha).length, color: '#94a3b8' },
            ],
        },
    };

    return (
        <AppLayout title="Lotes y vencimientos">
            <Head title="Lotes y vencimientos" />
            <PageHeader
                title={`Lotes y vencimientos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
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
            <ConResumen cifras={cifras}>
                <Lotes lotes={lotes} hoy={hoy} porVencer={por_vencer} />
            </ConResumen>
        </AppLayout>
    );
}

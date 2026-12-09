import { Head, router } from '@inertiajs/react';
import { ExternalLink, Power, Printer, QrCode, RefreshCw } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Button, Modal, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Codigo {
    url: string;
    qr: string;
}

interface MesaQR extends Codigo {
    id: number;
    numero: string;
    activo: boolean;
}

interface AreaQR {
    id: number;
    nombre: string;
    activo: boolean;
    mesas: MesaQR[];
}

interface Props {
    sucursal: { id: number; nombre: string; carta_pedidos: boolean };
    sucursales: { id: number; nombre: string }[];
    areas: AreaQR[];
    general: Codigo;
}

const opciones = { preserveScroll: true };

export default function Index({ sucursal, sucursales, areas, general }: Props) {
    const puede = usePermisos();
    const editar = puede('cartaqr.edit');
    const [regenerar, setRegenerar] = useState<MesaQR | null>(null);

    const hoja = (area?: number) =>
        window.open(`/sucursales/${sucursal.id}/carta-qr/hoja${area ? `?area=${area}` : ''}`, '_blank', 'noopener');

    function confirmarRegenerar() {
        if (!regenerar) return;
        router.post(`/mesas/${regenerar.id}/qr`, {}, { ...opciones, onSuccess: () => setRegenerar(null) });
    }

    return (
        <AppLayout title="Carta QR">
            <Head title="Carta QR" />
            <PageHeader
                title={`Carta QR · ${sucursal.nombre}`}
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/carta-qr`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                    aria-label="Sucursal"
                                />
                            </div>
                        )}
                        <Button variant="secondary" onClick={() => hoja()}>
                            <Printer className="h-4 w-4" /> Imprimir todo
                        </Button>
                    </div>
                }
            />

            <div className="mb-4 flex flex-col gap-4 rounded-xl border border-slate-200 bg-white p-4 shadow-sm sm:flex-row sm:items-center">
                <img src={general.qr} alt="QR de la carta" className="h-28 w-28 shrink-0 rounded-lg border" />
                <div className="min-w-0 flex-1 space-y-1">
                    <p className="flex items-center gap-2 font-semibold text-warm-900">
                        <QrCode className="h-4 w-4 text-primary-600" /> Carta general (solo ver)
                    </p>
                    <a
                        href={general.url}
                        target="_blank"
                        rel="noopener noreferrer"
                        className="block truncate text-sm text-primary-700 hover:underline"
                    >
                        {general.url}
                    </a>
                </div>
                <label
                    className={cn(
                        'flex items-center gap-2 rounded-lg border px-3 py-2 text-sm font-medium',
                        sucursal.carta_pedidos
                            ? 'border-emerald-200 bg-emerald-50 text-emerald-800'
                            : 'border-slate-200 bg-slate-50 text-slate-600',
                        editar ? 'cursor-pointer' : 'cursor-not-allowed opacity-75',
                    )}
                >
                    <input
                        type="checkbox"
                        className="h-4 w-4 rounded border-gray-300"
                        checked={sucursal.carta_pedidos}
                        disabled={!editar}
                        onChange={(e) =>
                            router.put(
                                `/sucursales/${sucursal.id}/carta-qr`,
                                { carta_pedidos: e.target.checked },
                                opciones,
                            )
                        }
                    />
                    Las mesas pueden pedir
                </label>
            </div>

            {areas.length === 0 && (
                <div className="rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center text-sm text-warm-500">
                    Esta sucursal aún no tiene mesas.
                </div>
            )}

            {areas.map((a) => (
                <section key={a.id} className="mb-6">
                    <div className="mb-2 flex items-center justify-between gap-3">
                        <h2 className={cn('font-semibold text-warm-900', !a.activo && 'opacity-60')}>
                            {a.nombre} <span className="text-sm font-normal text-warm-500">· {a.mesas.length}</span>
                        </h2>
                        {a.mesas.length > 0 && (
                            <Button variant="ghost" size="sm" onClick={() => hoja(a.id)}>
                                <Printer className="h-4 w-4" /> Imprimir
                            </Button>
                        )}
                    </div>
                    <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-4 xl:grid-cols-6">
                        {a.mesas.map((m) => (
                            <div
                                key={m.id}
                                className={cn(
                                    'flex flex-col items-center gap-2 rounded-xl border bg-white p-3 shadow-sm',
                                    m.activo ? 'border-slate-200' : 'border-dashed border-slate-300',
                                )}
                            >
                                <div className="relative">
                                    <img
                                        src={m.qr}
                                        alt={`QR de la mesa ${m.numero}`}
                                        className={cn('h-32 w-32', !m.activo && 'opacity-25 grayscale')}
                                    />
                                    {!m.activo && (
                                        <span className="absolute inset-0 flex items-center justify-center text-xs font-bold text-slate-700">
                                            Apagado
                                        </span>
                                    )}
                                </div>
                                <p className="font-bold text-warm-900">Mesa {m.numero}</p>
                                <div className="flex items-center gap-1">
                                    <a
                                        href={m.url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        title="Abrir la carta"
                                        className="rounded-md p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900"
                                    >
                                        <ExternalLink className="h-4 w-4" />
                                    </a>
                                    {editar && (
                                        <>
                                            <button
                                                type="button"
                                                title="Regenerar código"
                                                onClick={() => setRegenerar(m)}
                                                className="cursor-pointer rounded-md p-1.5 text-slate-500 hover:bg-slate-100 hover:text-slate-900"
                                            >
                                                <RefreshCw className="h-4 w-4" />
                                            </button>
                                            <button
                                                type="button"
                                                title={m.activo ? 'Apagar código' : 'Encender código'}
                                                onClick={() =>
                                                    router.put(`/mesas/${m.id}/qr`, { qr_activo: !m.activo }, opciones)
                                                }
                                                className={cn(
                                                    'cursor-pointer rounded-md p-1.5 hover:bg-slate-100',
                                                    m.activo ? 'text-emerald-600' : 'text-slate-400',
                                                )}
                                            >
                                                <Power className="h-4 w-4" />
                                            </button>
                                        </>
                                    )}
                                </div>
                            </div>
                        ))}
                    </div>
                </section>
            ))}

            <Modal
                open={regenerar !== null}
                onClose={() => setRegenerar(null)}
                title="Regenerar código QR"
                size="sm"
                mensaje={`El código impreso de la mesa ${regenerar?.numero ?? ''} dejará de funcionar: tendrás que imprimir el nuevo.`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setRegenerar(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={confirmarRegenerar}>
                            Regenerar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

import { Head, router, usePoll } from '@inertiajs/react';
import { Clock, Users } from 'lucide-react';
import { useState } from 'react';
import PageHeader from '@/components/PageHeader';
import { ALTO, ANCHO, LeyendaEstados, MesaEnPlano, type Area, type Mesa } from '@/components/Salon';
import { Badge, Button, Input, Modal } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Pedido {
    id: number;
    mesa_id: number | null;
    estado: 'abierto' | 'por_cobrar';
    personas: number;
    total: string;
    rondas: number;
    created_at: string;
    user?: { name: string };
}

interface Props {
    sucursal: { id: number; nombre: string };
    areas: Area[];
    pedidos: Pedido[];
}

const hora = (fecha: string) => new Date(fecha).toLocaleTimeString('es-PE', { hour: '2-digit', minute: '2-digit' });

export default function Index({ sucursal, areas, pedidos }: Props) {
    const puede = usePermisos();
    const [areaId, setAreaId] = useState<number | null>(areas[0]?.id ?? null);
    const [abriendo, setAbriendo] = useState<Mesa | null>(null);
    const [personas, setPersonas] = useState(2);
    const [enviando, setEnviando] = useState(false);

    // Otros meseros abren y cierran mesas: el salón se actualiza solo.
    usePoll(15000, { only: ['areas', 'pedidos'] });

    const area = areas.find((a) => a.id === areaId) ?? areas[0] ?? null;
    const mesas = area?.mesas ?? [];
    const pedidoDe = new Map(pedidos.filter((p) => p.mesa_id).map((p) => [p.mesa_id as number, p]));
    const mesaPorId = new Map(
        areas.flatMap((a) => (a.mesas ?? []).map((m) => [m.id, { mesa: m, area: a.nombre }] as const)),
    );

    function tocar(mesa: Mesa) {
        const pedido = pedidoDe.get(mesa.id);
        if (pedido) {
            router.visit(`/pedidos/${pedido.id}`);
            return;
        }
        if (!puede('pedido.create')) return;
        setPersonas(Math.min(2, mesa.capacidad));
        setAbriendo(mesa);
    }

    function abrir() {
        if (!abriendo) return;
        router.post(
            `/mesas/${abriendo.id}/pedidos`,
            { personas },
            { onStart: () => setEnviando(true), onFinish: () => setEnviando(false) },
        );
    }

    return (
        <AppLayout title="Salón">
            <Head title="Salón" />
            <PageHeader title={`Salón · ${sucursal.nombre}`} />

            {areas.length === 0 ? (
                <div className="rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center text-sm text-warm-500">
                    Esta sucursal aún no tiene áreas con mesas. Créalas en Configuración › Áreas y mesas.
                </div>
            ) : (
                <>
                    <div className="mb-3 flex flex-wrap items-center gap-2">
                        {areas.map((a) => (
                            <button
                                key={a.id}
                                type="button"
                                onClick={() => setAreaId(a.id)}
                                className={cn(
                                    'cursor-pointer rounded-full border px-4 py-1.5 text-sm font-medium transition',
                                    a.id === area?.id
                                        ? 'border-primary-600 bg-primary-600 text-white'
                                        : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                                )}
                            >
                                {a.nombre}
                                <span className="ml-1.5 opacity-75">
                                    {(a.mesas ?? []).filter((m) => pedidoDe.has(m.id)).length}/{a.mesas?.length ?? 0}
                                </span>
                            </button>
                        ))}
                    </div>

                    <div className="mb-3 flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-warm-700">
                        <LeyendaEstados mesas={mesas} />
                    </div>

                    <div
                        className="relative w-full overflow-hidden rounded-xl border border-slate-200 bg-white shadow-sm select-none"
                        style={{ aspectRatio: `${ANCHO} / ${ALTO}` }}
                    >
                        {mesas.length === 0 && (
                            <p className="absolute inset-0 flex items-center justify-center text-sm text-warm-500">
                                Sin mesas en esta área
                            </p>
                        )}
                        {mesas.map((m) => {
                            const pedido = pedidoDe.get(m.id);
                            return (
                                <MesaEnPlano
                                    key={m.id}
                                    mesa={m}
                                    onClick={() => tocar(m)}
                                    className="cursor-pointer hover:shadow-md"
                                    detalle={pedido ? `S/ ${pedido.total}` : undefined}
                                />
                            );
                        })}
                    </div>
                </>
            )}

            {pedidos.length > 0 && (
                <section className="mt-5">
                    <h2 className="mb-2 text-sm font-semibold text-warm-900">Mesas atendiéndose ({pedidos.length})</h2>
                    <div className="grid gap-2 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
                        {pedidos.map((p) => {
                            const lugar = p.mesa_id ? mesaPorId.get(p.mesa_id) : undefined;
                            return (
                                <button
                                    key={p.id}
                                    type="button"
                                    onClick={() => router.visit(`/pedidos/${p.id}`)}
                                    className="flex cursor-pointer items-center justify-between gap-3 rounded-xl border border-slate-200 bg-white px-4 py-3 text-left shadow-sm transition hover:shadow-md"
                                >
                                    <span className="min-w-0">
                                        <span className="block font-semibold text-warm-900">
                                            Mesa {lugar?.mesa.numero ?? '—'}
                                            <span className="ml-1.5 text-xs font-normal text-warm-500">
                                                {lugar?.area}
                                            </span>
                                        </span>
                                        <span className="mt-0.5 flex items-center gap-2 text-xs text-warm-500">
                                            <Users className="h-3 w-3" /> {p.personas}
                                            <Clock className="ml-1 h-3 w-3" /> {hora(p.created_at)}
                                            <span className="truncate">· {p.user?.name}</span>
                                        </span>
                                    </span>
                                    <span className="shrink-0 text-right">
                                        <span className="block font-semibold tabular-nums text-warm-900">
                                            S/ {p.total}
                                        </span>
                                        <Badge variant={p.estado === 'por_cobrar' ? 'blue' : 'red'}>
                                            {p.estado === 'por_cobrar' ? 'Por cobrar' : 'Ocupada'}
                                        </Badge>
                                    </span>
                                </button>
                            );
                        })}
                    </div>
                </section>
            )}

            <Modal
                open={abriendo !== null}
                onClose={() => setAbriendo(null)}
                title={`Abrir mesa ${abriendo?.numero ?? ''}`}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbriendo(null)}>
                            Cancelar
                        </Button>
                        <Button onClick={abrir} loading={enviando}>
                            Abrir y tomar pedido
                        </Button>
                    </>
                }
            >
                {abriendo && (
                    <div className="space-y-3">
                        <p className="text-sm text-warm-700">¿Cuántas personas se sientan?</p>
                        <div className="grid grid-cols-4 gap-2">
                            {Array.from({ length: Math.min(abriendo.capacidad, 12) }, (_, i) => i + 1).map((n) => (
                                <button
                                    key={n}
                                    type="button"
                                    onClick={() => setPersonas(n)}
                                    className={cn(
                                        'cursor-pointer rounded-lg border-2 py-2.5 text-lg font-semibold transition',
                                        personas === n
                                            ? 'border-primary-600 bg-primary-600/10 text-primary-700'
                                            : 'border-slate-200 text-slate-700 hover:border-slate-300',
                                    )}
                                >
                                    {n}
                                </button>
                            ))}
                        </div>
                        <Input
                            label="Otra cantidad"
                            type="number"
                            min={1}
                            max={50}
                            value={personas}
                            onChange={(e) => setPersonas(Number(e.target.value) || 1)}
                        />
                    </div>
                )}
            </Modal>
        </AppLayout>
    );
}

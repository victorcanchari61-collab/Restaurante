import { Head, Link, router, useForm } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import { Bike, Clock, MapPin, Phone, Plus, ShoppingBag, User as UserIcon } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Button, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Item {
    id: number;
    cantidad: number;
    estado: 'enviado' | 'preparando' | 'listo' | 'entregado' | 'anulado';
}

interface Pedido {
    id: number;
    tipo: 'llevar' | 'delivery';
    estado: 'abierto' | 'por_cobrar';
    total: string;
    rondas: number;
    cliente_nombre: string | null;
    telefono: string | null;
    direccion: string | null;
    envio: string;
    zona?: { nombre: string } | null;
    created_at: string;
    user?: { name: string } | null;
    items?: Item[] | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    pedidos: Pedido[];
    clientes: {
        id: number;
        nombre: string;
        telefono: string | null;
        direccion: string | null;
        num_doc: string | null;
    }[];
    zonas: { id: number; nombre: string; tarifa: string; minutos: number }[];
}

const ESTILO_TIPO = {
    llevar: { label: 'Para llevar', icono: ShoppingBag, clase: 'bg-amber-100 text-amber-800' },
    delivery: { label: 'Delivery', icono: Bike, clase: 'bg-violet-100 text-violet-700' },
};

const minutos = (desde: string) => Math.max(0, Math.floor((Date.now() - Date.parse(desde)) / 60000));

/** Cuánto de lo pedido ya salió de cocina: listo o entregado. */
function avance(items: Item[]) {
    const vivos = items.filter((i) => i.estado !== 'anulado');
    const total = vivos.reduce((s, i) => s + i.cantidad, 0);
    const listos = vivos
        .filter((i) => i.estado === 'listo' || i.estado === 'entregado')
        .reduce((s, i) => s + i.cantidad, 0);
    return { total, listos };
}

export default function LlevarIndex({ sucursal, sucursales, pedidos, clientes, zonas }: Props) {
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const form = useForm({
        tipo: 'llevar' as Pedido['tipo'],
        cliente_id: null as number | null,
        cliente_nombre: '',
        telefono: '',
        direccion: '',
        zona_id: '' as number | '',
    });
    const delivery = form.data.tipo === 'delivery';

    useRespaldo(10000, { only: ['pedidos'] });

    function crear(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({ ...d, zona_id: d.tipo === 'delivery' && d.zona_id ? d.zona_id : null }));
        form.post(`/sucursales/${sucursal.id}/llevar`, { onSuccess: () => form.reset() });
    }

    return (
        <AppLayout title="Para llevar y delivery">
            <Head title="Para llevar y delivery" />
            <PageHeader
                title={`Para llevar y delivery · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/llevar`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('pedido.create') && (
                            <Button onClick={() => setAbierto(true)}>
                                <Plus className="h-4 w-4" />
                                Nuevo pedido
                            </Button>
                        )}
                    </div>
                }
            />

            {pedidos.length === 0 ? (
                <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-300 bg-white py-16 text-center">
                    <ShoppingBag className="mb-3 h-10 w-10 text-slate-300" />
                    <p className="font-semibold text-slate-700">No hay pedidos para llevar en curso</p>
                    <p className="text-sm text-slate-500">Crea uno con «Nuevo pedido».</p>
                </div>
            ) : (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
                    {pedidos.map((p) => {
                        const tipo = ESTILO_TIPO[p.tipo];
                        const { total, listos } = avance(p.items ?? []);
                        return (
                            <Link
                                key={p.id}
                                href={`/pedidos/${p.id}`}
                                className="flex flex-col gap-3 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm transition hover:border-primary-300 hover:shadow"
                            >
                                <div className="flex items-start justify-between gap-2">
                                    <div className="min-w-0">
                                        <span
                                            className={cn(
                                                'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-bold',
                                                tipo.clase,
                                            )}
                                        >
                                            <tipo.icono className="h-3.5 w-3.5" />
                                            {tipo.label}
                                        </span>
                                        <p className="mt-1.5 truncate text-lg font-bold text-slate-900">
                                            {p.cliente_nombre}
                                        </p>
                                    </div>
                                    <span
                                        className={cn(
                                            'shrink-0 rounded-full px-2 py-0.5 text-[11px] font-bold',
                                            p.estado === 'por_cobrar'
                                                ? 'bg-sky-100 text-sky-700'
                                                : 'bg-emerald-100 text-emerald-700',
                                        )}
                                    >
                                        {p.estado === 'por_cobrar' ? 'Por cobrar' : 'Abierto'}
                                    </span>
                                </div>

                                {(p.telefono || p.direccion) && (
                                    <div className="space-y-1 text-sm text-slate-600">
                                        {p.telefono && (
                                            <p className="flex items-center gap-1.5">
                                                <Phone className="h-4 w-4 shrink-0 text-slate-400" />
                                                {p.telefono}
                                            </p>
                                        )}
                                        {p.direccion && (
                                            <p className="flex items-center gap-1.5">
                                                <MapPin className="h-4 w-4 shrink-0 text-slate-400" />
                                                <span className="truncate">{p.direccion}</span>
                                                {p.zona && (
                                                    <span className="shrink-0 rounded-full bg-violet-50 px-1.5 text-[11px] font-semibold text-violet-700">
                                                        {p.zona.nombre}
                                                    </span>
                                                )}
                                            </p>
                                        )}
                                    </div>
                                )}

                                <div className="mt-auto flex items-center justify-between border-t border-slate-100 pt-3 text-sm">
                                    <span className="flex items-center gap-1.5 text-slate-500">
                                        <Clock className="h-4 w-4" />
                                        {minutos(p.created_at)} min · {p.user?.name}
                                    </span>
                                    <span className="font-bold text-slate-900">
                                        S/ {(Number(p.total) + Number(p.envio)).toFixed(2)}
                                    </span>
                                </div>
                                <div>
                                    <div className="mb-1 flex justify-between text-xs text-slate-500">
                                        <span>{total === 0 ? 'Sin platos todavía' : 'Cocina'}</span>
                                        {total > 0 && (
                                            <span>
                                                {listos} de {total} listos
                                            </span>
                                        )}
                                    </div>
                                    <div className="h-1.5 overflow-hidden rounded-full bg-slate-100">
                                        <div
                                            className="h-full rounded-full bg-emerald-500 transition-all"
                                            style={{ width: `${total ? (listos / total) * 100 : 0}%` }}
                                        />
                                    </div>
                                </div>
                            </Link>
                        );
                    })}
                </div>
            )}

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title="Nuevo pedido"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="nuevo-llevar" loading={form.processing}>
                            Crear y tomar pedido
                        </Button>
                    </>
                }
            >
                <form id="nuevo-llevar" onSubmit={crear} className="space-y-4">
                    <div className="grid grid-cols-2 gap-2">
                        {(['llevar', 'delivery'] as const).map((t) => {
                            const estilo = ESTILO_TIPO[t];
                            return (
                                <button
                                    key={t}
                                    type="button"
                                    aria-pressed={form.data.tipo === t}
                                    onClick={() => form.setData('tipo', t)}
                                    className={cn(
                                        'flex cursor-pointer items-center justify-center gap-2 rounded-xl border py-3 text-sm font-semibold transition',
                                        form.data.tipo === t
                                            ? 'border-primary-600 bg-primary-50 text-primary-700 ring-2 ring-primary-600/15'
                                            : 'border-slate-200 text-slate-600 hover:border-slate-300',
                                    )}
                                >
                                    <estilo.icono className="h-4 w-4" />
                                    {estilo.label}
                                </button>
                            );
                        })}
                    </div>
                    {clientes.length > 0 && (
                        <SearchSelect
                            label="Cliente que vuelve"
                            value={form.data.cliente_id ?? ''}
                            placeholder="Busca por nombre o teléfono…"
                            onChange={(id: number) => {
                                const c = clientes.find((x) => x.id === Number(id));
                                form.setData((d) => ({
                                    ...d,
                                    cliente_id: c?.id ?? null,
                                    cliente_nombre: c?.nombre ?? d.cliente_nombre,
                                    telefono: c?.telefono ?? d.telefono,
                                    direccion: c?.direccion ?? d.direccion,
                                }));
                            }}
                            options={clientes.map((c) => ({
                                value: c.id,
                                label: c.nombre,
                                detalle: [c.telefono, c.direccion].filter(Boolean).join(' · ') || undefined,
                            }))}
                        />
                    )}
                    <Input
                        label="Cliente"
                        icon={UserIcon}
                        value={form.data.cliente_nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('cliente_nombre', e.target.value)}
                        error={form.errors.cliente_nombre}
                        placeholder="Nombre de quien recoge o recibe"
                        autoFocus
                    />
                    <Input
                        label="Teléfono"
                        icon={Phone}
                        type="tel"
                        opcional={!delivery}
                        value={form.data.telefono}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('telefono', e.target.value)}
                        error={form.errors.telefono}
                        placeholder="987 654 321"
                    />
                    {delivery && (
                        <Input
                            label="Dirección"
                            icon={MapPin}
                            value={form.data.direccion}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('direccion', e.target.value)}
                            error={form.errors.direccion}
                            placeholder="Av. Larco 345, dpto. 502 · ref. frente al parque"
                        />
                    )}
                    {delivery && zonas.length > 0 && (
                        <Select
                            label="Zona"
                            icon={null}
                            value={form.data.zona_id}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                form.setData('zona_id', e.target.value ? Number(e.target.value) : '')
                            }
                            error={form.errors.zona_id}
                            options={[
                                { value: '', label: 'Sin zona (envío gratis)' },
                                ...zonas.map((z) => ({
                                    value: z.id,
                                    label: `${z.nombre} · S/ ${Number(z.tarifa).toFixed(2)}`,
                                })),
                            ]}
                        />
                    )}
                </form>
            </Modal>
        </AppLayout>
    );
}

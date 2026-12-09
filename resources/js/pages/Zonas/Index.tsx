import { Head, router, useForm } from '@inertiajs/react';
import { Ban, Clock, Edit, MapPinned, Trash2, Truck } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Zona {
    id: number;
    nombre: string;
    tarifa: string;
    minutos: number;
    activo: boolean;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    zonas: Zona[];
    pedidos: Record<string, number>;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#e11d48', '#0891b2', '#94a3b8'];

export default function ZonasIndex({ sucursal, sucursales, zonas, pedidos }: Props) {
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const [editando, setEditando] = useState<Zona | null>(null);
    const [eliminando, setEliminando] = useState<Zona | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const vacia = { nombre: '', tarifa: '', minutos: '30', activo: true };
    const form = useForm(vacia);

    function abrir(z: Zona | null) {
        setEditando(z);
        form.clearErrors();
        form.setData(z ? { nombre: z.nombre, tarifa: z.tarifa, minutos: String(z.minutos), activo: z.activo } : vacia);
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({ ...d, tarifa: d.tarifa || '0', minutos: Number(d.minutos) || 0 }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/zonas/${editando.id}`, opciones);
        else form.post(`/sucursales/${sucursal.id}/zonas`, opciones);
    }

    const activas = zonas.filter((z) => z.activo);
    const n = zonas.length;
    const promedio = activas.length ? activas.reduce((t, z) => t + Number(z.tarifa), 0) / activas.length : 0;
    const usadas = zonas.filter((z) => (pedidos[z.id] ?? 0) > 0);
    const cifras = {
        tarjetas: [
            { label: 'Zonas', valor: String(n), icono: MapPinned, tono: 'modulo', todas: true },
            {
                label: 'Tarifa promedio',
                valor: soles(promedio),
                icono: Truck,
                tono: 'verde',
                filtro: (z: Zona) => z.activo,
                parte: n ? activas.length / n : 0,
            },
            {
                label: 'Con pedidos (30 días)',
                valor: String(usadas.length),
                icono: Clock,
                tono: 'ambar',
                filtro: (z: Zona) => (pedidos[z.id] ?? 0) > 0,
                parte: n ? usadas.length / n : 0,
            },
            {
                label: 'Desactivadas',
                valor: String(n - activas.length),
                icono: Ban,
                tono: 'neutro',
                filtro: (z: Zona) => !z.activo,
                parte: n ? (n - activas.length) / n : 0,
            },
        ],
        reparto: {
            titulo: 'Pedidos por zona (30 días)',
            partes: usadas
                .map((z) => ({ nombre: z.nombre, valor: pedidos[z.id] }))
                .sort((a, b) => b.valor - a.valor)
                .map((p, i) => ({ ...p, color: COLORES[i % COLORES.length] })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Zona',
            render: (z: Zona) => <span className="font-medium text-warm-900">{z.nombre}</span>,
        },
        {
            key: 'tarifa',
            label: 'Envío',
            align: 'right',
            getSortValue: (z: Zona) => Number(z.tarifa),
            render: (z: Zona) => soles(z.tarifa),
        },
        { key: 'minutos', label: 'Demora', align: 'right', render: (z: Zona) => `${z.minutos} min` },
        {
            key: 'pedidos',
            label: 'Pedidos (30 días)',
            align: 'right',
            getSortValue: (z: Zona) => pedidos[z.id] ?? 0,
            render: (z: Zona) => pedidos[z.id] ?? 0,
        },
        {
            key: 'activo',
            label: 'Estado',
            render: (z: Zona) =>
                z.activo ? <Badge variant="green">Activa</Badge> : <Badge variant="gray">Desactivada</Badge>,
        },
        {
            type: 'actions',
            width: '100px',
            key: 'actions',
            label: 'Acciones',
            actions: (z: Zona) => (
                <>
                    {puede('zona.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(z)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('zona.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(z);
                            }}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    return (
        <AppLayout title="Zonas de reparto">
            <Head title="Zonas de reparto" />
            <PageHeader
                title={`Zonas de reparto · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/zonas`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('zona.create') && <CreateButton onClick={() => abrir(null)}>Nueva zona</CreateButton>}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={zonas} searchPlaceholder="Buscar zona..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar zona' : 'Nueva zona'}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-zona" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-zona" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <Input
                            label="Nombre"
                            placeholder="Miraflores, San Isidro…"
                            autoFocus
                            value={form.data.nombre}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                            error={form.errors.nombre}
                        />
                    </div>
                    <Input
                        label="Costo de envío"
                        type="number"
                        step="0.10"
                        min="0"
                        placeholder="0.00"
                        value={form.data.tarifa}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('tarifa', e.target.value)}
                        error={form.errors.tarifa}
                    />
                    <Input
                        label="Demora (minutos)"
                        type="number"
                        min="0"
                        value={form.data.minutos}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('minutos', e.target.value)}
                        error={form.errors.minutos}
                    />
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Zona activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar zona"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar la zona "{eliminando?.nombre}"?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/zonas/${eliminando.id}`, {
                                    preserveScroll: true,
                                    onSuccess: () => setEliminando(null),
                                    onError: (e) => setErrorEliminar(e.zona ?? 'No se pudo eliminar.'),
                                })
                            }
                        >
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

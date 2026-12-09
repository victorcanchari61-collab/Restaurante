import { Head, router, useForm } from '@inertiajs/react';
import { Building2, Clock, Edit, Hash, MapPin, Percent, Phone, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Sucursal {
    id: number;
    nombre: string;
    direccion: string;
    ubigeo: string | null;
    codigo_establecimiento: string | null;
    telefono: string | null;
    horarios: string | null;
    impuesto: string;
    activo: boolean;
    users_count?: number;
}

const vacia = {
    nombre: '',
    direccion: '',
    ubigeo: '',
    codigo_establecimiento: '',
    telefono: '',
    horarios: '',
    impuesto: '18.00',
    activo: true,
};

export default function Index({ sucursales }: { sucursales: Sucursal[] }) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Sucursal | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Sucursal | null>(null);
    const form = useForm(vacia);

    function abrir(sucursal: Sucursal | null) {
        setEditando(sucursal);
        form.clearErrors();
        form.setData(
            sucursal
                ? {
                      nombre: sucursal.nombre,
                      direccion: sucursal.direccion,
                      ubigeo: sucursal.ubigeo ?? '',
                      codigo_establecimiento: sucursal.codigo_establecimiento ?? '',
                      telefono: sucursal.telefono ?? '',
                      horarios: sucursal.horarios ?? '',
                      impuesto: sucursal.impuesto,
                      activo: sucursal.activo,
                  }
                : vacia,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((data) => ({
            ...data,
            ubigeo: data.ubigeo.trim() || null,
            codigo_establecimiento: data.codigo_establecimiento.trim() || null,
            telefono: data.telefono.trim() || null,
            horarios: data.horarios.trim() || null,
        }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/sucursales/${editando.id}`, opciones);
        else form.post('/sucursales', opciones);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/sucursales/${eliminando.id}`, {
            preserveScroll: true,
            onFinish: () => setEliminando(null),
        });
    }

    const campo = (
        key: 'nombre' | 'direccion' | 'ubigeo' | 'codigo_establecimiento' | 'telefono' | 'horarios' | 'impuesto',
    ) => ({
        value: form.data[key],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
        error: form.errors[key],
    });

    const columnas = [
        {
            key: 'nombre',
            label: 'Nombre',
            render: (s: Sucursal) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <Building2 className="h-4 w-4 text-primary-600" />
                    {s.nombre}
                </span>
            ),
        },
        { key: 'direccion', label: 'Dirección' },
        {
            key: 'telefono',
            label: 'Teléfono',
            render: (s: Sucursal) => s.telefono ?? <span className="text-gray-400">—</span>,
        },
        { key: 'impuesto', label: 'Impuesto', align: 'right', render: (s: Sucursal) => `${s.impuesto}%` },
        { key: 'users_count', label: 'Usuarios', align: 'right', render: (s: Sucursal) => s.users_count ?? 0 },
        {
            key: 'activo',
            label: 'Estado',
            render: (s: Sucursal) =>
                s.activo ? <Badge variant="green">Activa</Badge> : <Badge variant="red">Inactiva</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (s: Sucursal) => (
                <>
                    {puede('sucursal.edit') && (
                        <button aria-label="Editar" onClick={() => abrir(s)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('sucursal.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => setEliminando(s)}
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
        <AppLayout title="Sucursales">
            <Head title="Sucursales" />
            <PageHeader
                title="Sucursales"
                actions={
                    puede('sucursal.create') && <CreateButton onClick={() => abrir(null)}>Nueva sucursal</CreateButton>
                }
            />

            <ConResumen cifras={cifrasDe.sucursales(sucursales)}>
                <DataTable columns={columnas} rows={sucursales} searchPlaceholder="Buscar sucursales..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar sucursal' : 'Nueva sucursal'}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-sucursal" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-sucursal" onSubmit={guardar} className="space-y-3">
                    <Input label="Nombre" icon={Building2} {...campo('nombre')} autoFocus />
                    <Input label="Dirección" icon={MapPin} {...campo('direccion')} />
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Input
                            label="Ubigeo"
                            icon={MapPin}
                            opcional
                            inputMode="numeric"
                            maxLength={6}
                            placeholder="150122"
                            {...campo('ubigeo')}
                        />
                        <Input
                            label="Cód. establecimiento SUNAT"
                            icon={Hash}
                            opcional
                            inputMode="numeric"
                            maxLength={4}
                            placeholder="0000"
                            {...campo('codigo_establecimiento')}
                        />
                    </div>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Input label="Teléfono" icon={Phone} {...campo('telefono')} />
                        <Input label="Impuesto (%)" icon={Percent} inputMode="decimal" {...campo('impuesto')} />
                    </div>
                    <Input label="Horarios" icon={Clock} placeholder="Lun–Dom 12:00–23:00" {...campo('horarios')} />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Sucursal activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar sucursal"
                size="sm"
                mensaje={`¿Eliminar la sucursal "${eliminando?.nombre}"? Sus usuarios quedarán sin sucursal asignada.`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={eliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

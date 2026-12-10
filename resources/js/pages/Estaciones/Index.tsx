import { Head, router, useForm } from '@inertiajs/react';
import { ChefHat, Edit, Trash2 } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Estacion {
    id: number;
    nombre: string;
    activo: boolean;
    productos_count?: number;
}

interface Sucursal {
    id: number;
    nombre: string;
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    estaciones: Estacion[];
}

const vacia = { nombre: '', activo: true };
const opciones = { preserveScroll: true };

export default function Index({ sucursal, sucursales, estaciones }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Estacion | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Estacion | null>(null);
    const form = useForm(vacia);

    function abrir(estacion: Estacion | null) {
        setEditando(estacion);
        form.clearErrors();
        form.setData(estacion ? { nombre: estacion.nombre, activo: estacion.activo } : vacia);
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        const cerrar = { ...opciones, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/estaciones/${editando.id}`, cerrar);
        else form.post(`/sucursales/${sucursal.id}/estaciones`, cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/estaciones/${eliminando.id}`, { ...opciones, onFinish: () => setEliminando(null) });
    }

    const columnas = [
        {
            key: 'nombre',
            label: 'Nombre',
            render: (e: Estacion) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <ChefHat className="h-4 w-4 text-primary-600" />
                    {e.nombre}
                </span>
            ),
        },
        { key: 'productos_count', label: 'Productos', align: 'right', render: (e: Estacion) => e.productos_count ?? 0 },
        {
            key: 'activo',
            label: 'Estado',
            render: (e: Estacion) =>
                e.activo ? <Badge variant="green">Activa</Badge> : <Badge variant="red">Inactiva</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (e: Estacion) => (
                <>
                    {puede('estacion.edit') && (
                        <button aria-label="Editar" onClick={() => abrir(e)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('estacion.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => setEliminando(e)}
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
        <AppLayout title="Estaciones">
            <Head title="Estaciones" />
            <PageHeader
                title={`Estaciones · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/estaciones`)}
                            />
                        )}
                        {puede('estacion.create') && (
                            <CreateButton onClick={() => abrir(null)}>Nueva estación</CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifrasDe.estaciones(estaciones)}>
                <DataTable columns={columnas} rows={estaciones} searchPlaceholder="Buscar estaciones..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar estación' : 'Nueva estación'}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-estacion" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-estacion" onSubmit={guardar} className="space-y-3">
                    <Input
                        label="Nombre"
                        icon={ChefHat}
                        placeholder="Cocina caliente, Bar, Parrilla…"
                        value={form.data.nombre}
                        onChange={(e) => form.setData('nombre', e.target.value)}
                        error={form.errors.nombre}
                        autoFocus
                    />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Estación activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar estación"
                size="sm"
                mensaje={`¿Eliminar "${eliminando?.nombre}"? Sus productos quedarán sin estación.`}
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

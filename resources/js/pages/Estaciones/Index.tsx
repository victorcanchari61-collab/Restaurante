import { Head, router, useForm } from '@inertiajs/react';
import { Pencil, Trash2 } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, Input, Modal, Table, TBody, TD, TH, THead, TR, TableEmpty } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Estacion {
    id: number;
    nombre: string;
    activo: boolean;
    productos_count?: number;
}

const vacia = { nombre: '', activo: true };
const opciones = { preserveScroll: true };

export default function Index({ estaciones }: { estaciones: Estacion[] }) {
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
        else form.post('/estaciones', cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/estaciones/${eliminando.id}`, { ...opciones, onFinish: () => setEliminando(null) });
    }

    return (
        <AppLayout title="Estaciones">
            <Head title="Estaciones" />
            <PageHeader
                title="Estaciones de preparación"
                actions={
                    puede('estacion.create') && <CreateButton onClick={() => abrir(null)}>Nueva estación</CreateButton>
                }
            />
            <p className="mb-4 text-sm text-warm-500">
                Cada producto se prepara en una estación: cocina caliente, cocina fría, parrilla, bar… La cocina de cada
                sucursal verá sus pedidos separados por estación.
            </p>

            <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
                <Table>
                    <THead>
                        <tr>
                            <TH>Nombre</TH>
                            <TH className="text-right">Productos</TH>
                            <TH>Estado</TH>
                            <TH className="w-24" />
                        </tr>
                    </THead>
                    <TBody>
                        {estaciones.length === 0 && <TableEmpty colSpan={4} message="Aún no hay estaciones" />}
                        {estaciones.map((e) => (
                            <TR key={e.id}>
                                <TD className="font-medium text-warm-900">{e.nombre}</TD>
                                <TD className="text-right">{e.productos_count ?? 0}</TD>
                                <TD>
                                    <Badge variant={e.activo ? 'green' : 'gray'}>
                                        {e.activo ? 'Activa' : 'Inactiva'}
                                    </Badge>
                                </TD>
                                <TD>
                                    <div className="flex justify-end gap-1">
                                        {puede('estacion.edit') && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => abrir(e)}
                                                aria-label="Editar"
                                            >
                                                <Pencil className="h-4 w-4" />
                                            </Button>
                                        )}
                                        {puede('estacion.delete') && (
                                            <Button
                                                variant="ghost"
                                                size="sm"
                                                onClick={() => setEliminando(e)}
                                                aria-label="Eliminar"
                                            >
                                                <Trash2 className="h-4 w-4 text-red-600" />
                                            </Button>
                                        )}
                                    </div>
                                </TD>
                            </TR>
                        ))}
                    </TBody>
                </Table>
            </div>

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
                            className="h-4 w-4 rounded border-gray-300"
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

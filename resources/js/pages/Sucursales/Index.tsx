import { Head, router, useForm } from '@inertiajs/react';
import { Pencil, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, Input, Modal, Table, TBody, TD, TH, THead, TR, TableEmpty } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Sucursal {
    id: number;
    nombre: string;
    direccion: string;
    telefono: string | null;
    horarios: string | null;
    impuesto: string;
    activo: boolean;
    users_count?: number;
}

const vacia = { nombre: '', direccion: '', telefono: '', horarios: '', impuesto: '18.00', activo: true };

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

    const campo = (key: 'nombre' | 'direccion' | 'telefono' | 'horarios' | 'impuesto') => ({
        value: form.data[key],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
        error: form.errors[key],
    });

    return (
        <AppLayout title="Sucursales">
            <Head title="Sucursales" />
            <PageHeader
                title="Sucursales"
                actions={puede('sucursal.create') && <CreateButton onClick={() => abrir(null)}>Nueva sucursal</CreateButton>}
            />

            <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
                <Table>
                    <THead>
                        <tr>
                            <TH>Nombre</TH>
                            <TH>Dirección</TH>
                            <TH>Teléfono</TH>
                            <TH className="text-right">Impuesto</TH>
                            <TH className="text-right">Usuarios</TH>
                            <TH>Estado</TH>
                            <TH className="w-24" />
                        </tr>
                    </THead>
                    <TBody>
                        {sucursales.length === 0 && <TableEmpty colSpan={7} message="Aún no hay sucursales" />}
                        {sucursales.map((s) => (
                            <TR key={s.id}>
                                <TD className="font-medium text-warm-900">{s.nombre}</TD>
                                <TD>{s.direccion}</TD>
                                <TD>{s.telefono ?? '—'}</TD>
                                <TD className="text-right">{s.impuesto}%</TD>
                                <TD className="text-right">{s.users_count ?? 0}</TD>
                                <TD>
                                    <Badge variant={s.activo ? 'green' : 'gray'}>{s.activo ? 'Activa' : 'Inactiva'}</Badge>
                                </TD>
                                <TD>
                                    <div className="flex justify-end gap-1">
                                        {puede('sucursal.edit') && (
                                            <Button variant="ghost" size="sm" onClick={() => abrir(s)} aria-label="Editar">
                                                <Pencil className="h-4 w-4" />
                                            </Button>
                                        )}
                                        {puede('sucursal.delete') && (
                                            <Button variant="ghost" size="sm" onClick={() => setEliminando(s)} aria-label="Eliminar">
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
                    <Input label="Nombre" {...campo('nombre')} autoFocus />
                    <Input label="Dirección" {...campo('direccion')} />
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Input label="Teléfono" {...campo('telefono')} />
                        <Input label="Impuesto (%)" inputMode="decimal" {...campo('impuesto')} />
                    </div>
                    <Input label="Horarios" placeholder="Lun–Dom 12:00–23:00" {...campo('horarios')} />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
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

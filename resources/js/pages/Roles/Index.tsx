import { Head, Link, router, useForm } from '@inertiajs/react';
import { Edit, IdCard, KeyRound, Trash2 } from 'lucide-react';
import { useState, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Rol {
    id: number;
    name: string;
    descripcion: string | null;
    users_count?: number;
    permissions?: { id: number; name: string }[];
}

const SUPER_ADMIN = 'Super Admin';

export default function Index({ roles, sistema }: { roles: Rol[]; sistema: string[] }) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Rol | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Rol | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm({ name: '', descripcion: '' });

    const delSistema = (r: Rol) => sistema.includes(r.name);
    // Pantallas a las que entra: las que tienen el permiso de ver.
    const pantallas = (r: Rol) => r.permissions?.filter((p) => p.name.endsWith('.list')).length ?? 0;

    function abrir(rol: Rol | null) {
        setEditando(rol);
        form.clearErrors();
        form.setData({ name: rol?.name ?? '', descripcion: rol?.descripcion ?? '' });
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((data) => ({ ...data, descripcion: data.descripcion.trim() || null }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/roles/${editando.id}`, opciones);
        else form.post('/roles', opciones);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/roles/${eliminando.id}`, {
            preserveScroll: true,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.role ?? 'No se pudo eliminar.'),
        });
    }

    const columnas = [
        {
            key: 'name',
            label: 'Rol',
            render: (r: Rol) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <IdCard className="h-4 w-4 text-primary-600" />
                    {r.name}
                    {delSistema(r) && <Badge>del sistema</Badge>}
                </span>
            ),
        },
        {
            key: 'descripcion',
            label: 'Qué hace',
            render: (r: Rol) => r.descripcion ?? <span className="text-gray-400">—</span>,
        },
        { key: 'users_count', label: 'Usuarios', align: 'right', render: (r: Rol) => r.users_count ?? 0 },
        {
            key: 'pantallas',
            label: 'Permisos',
            align: 'right',
            getSortValue: (r: Rol) => (r.name === SUPER_ADMIN ? Infinity : (r.permissions?.length ?? 0)),
            render: (r: Rol) =>
                r.name === SUPER_ADMIN ? (
                    <Badge variant="amber">Todos</Badge>
                ) : (
                    <Badge variant={r.permissions?.length ? 'blue' : 'gray'}>
                        {r.permissions?.length ?? 0} · {pantallas(r)} pantallas
                    </Badge>
                ),
        },
        {
            type: 'actions',
            width: '140px',
            key: 'actions',
            label: 'Acciones',
            actions: (r: Rol) => (
                <>
                    {puede('acceso.list') && r.name !== SUPER_ADMIN && (
                        <Link
                            href={`/accesos?rol=${r.id}`}
                            aria-label="Permisos"
                            title="Permisos"
                            className={claseAccion('permisos')}
                        >
                            <KeyRound className="h-4 w-4" />
                        </Link>
                    )}
                    {puede('role.edit') && (
                        <button aria-label="Editar" onClick={() => abrir(r)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('role.delete') && !delSistema(r) && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(r);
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
        <AppLayout title="Roles">
            <Head title="Roles" />
            <PageHeader
                title="Roles"
                actions={puede('role.create') && <CreateButton onClick={() => abrir(null)}>Nuevo rol</CreateButton>}
            />

            <ConResumen cifras={cifrasDe.roles(roles)}>
                <DataTable columns={columnas} rows={roles} searchPlaceholder="Buscar roles..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? `Editar ${editando.name}` : 'Nuevo rol'}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-rol" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-rol" onSubmit={guardar} className="space-y-3">
                    <Input
                        label="Nombre del rol"
                        icon={IdCard}
                        placeholder="Ej. Supervisor de salón"
                        value={form.data.name}
                        onChange={(e) => form.setData('name', e.target.value)}
                        error={form.errors.name}
                        disabled={editando !== null && delSistema(editando)}
                        autoFocus
                    />
                    <Input
                        label="Qué hace"
                        opcional
                        placeholder="Describe en una línea para quién es este perfil"
                        value={form.data.descripcion}
                        onChange={(e) => form.setData('descripcion', e.target.value)}
                        error={form.errors.descripcion}
                    />
                    {!editando && (
                        <p className="text-xs text-gray-500">
                            Después de crearlo, define sus permisos en <b>Accesos</b>.
                        </p>
                    )}
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar rol"
                size="sm"
                mensaje={errorEliminar ?? `¿Eliminar el rol "${eliminando?.name}"?`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        {!errorEliminar && (
                            <Button variant="danger" onClick={eliminar}>
                                Eliminar
                            </Button>
                        )}
                    </>
                }
            />
        </AppLayout>
    );
}

import { Head, router, useForm, usePage } from '@inertiajs/react';
import { AtSign, Building2, Edit, KeyRound, Lock, Mail, Trash2, User as UserIcon } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';
import type { SharedProps } from '@/types';

interface Rol {
    id: number;
    name: string;
}

interface Sucursal {
    id: number;
    nombre: string;
}

interface Usuario {
    id: number;
    name: string;
    email: string;
    username: string | null;
    sucursal_id: number | null;
    activo: boolean;
    tiene_pin: boolean;
    roles?: Rol[];
    sucursal?: Sucursal;
}

const SUPER_ADMIN = 'Super Admin';

const vacio = {
    name: '',
    email: '',
    username: '',
    password: '',
    pin: '',
    quitar_pin: false,
    sucursal_id: '',
    activo: true,
    roles: [] as number[],
};

export default function Index({
    usuarios,
    roles,
    sucursales,
}: {
    usuarios: Usuario[];
    roles: Rol[];
    sucursales: Sucursal[];
}) {
    const puede = usePermisos();
    const { auth } = usePage<SharedProps>().props;
    // Super Admin solo aparece entre los roles asignables de otro Super Admin.
    const soySuper = roles.some((r) => r.name === SUPER_ADMIN);
    const [editando, setEditando] = useState<Usuario | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Usuario | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm(vacio);

    const esSuper = (u: Usuario) => u.roles?.some((r) => r.name === SUPER_ADMIN) ?? false;
    const intocable = (u: Usuario) => esSuper(u) && !soySuper;

    function abrir(usuario: Usuario | null) {
        setEditando(usuario);
        form.clearErrors();
        form.setData(
            usuario
                ? {
                      ...vacio,
                      name: usuario.name,
                      email: usuario.email,
                      username: usuario.username ?? '',
                      sucursal_id: usuario.sucursal_id ? String(usuario.sucursal_id) : '',
                      activo: usuario.activo,
                      roles: usuario.roles?.map((r) => r.id) ?? [],
                  }
                : vacio,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((data) => ({
            ...data,
            username: data.username.trim() || null,
            password: data.password || null,
            pin: data.pin || null,
            sucursal_id: data.sucursal_id ? Number(data.sucursal_id) : null,
        }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/usuarios/${editando.id}`, opciones);
        else form.post('/usuarios', opciones);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/usuarios/${eliminando.id}`, {
            preserveScroll: true,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.usuario ?? 'No se pudo eliminar.'),
        });
    }

    function alternarRol(id: number) {
        const actuales = form.data.roles;
        form.setData('roles', actuales.includes(id) ? actuales.filter((r) => r !== id) : [...actuales, id]);
    }

    const campo = (key: 'name' | 'email' | 'username' | 'password' | 'pin') => ({
        value: form.data[key],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
        error: form.errors[key],
    });

    const errores = form.errors as Record<string, string | undefined>;
    const errorRoles = errores.roles ?? Object.entries(errores).find(([k]) => k.startsWith('roles.'))?.[1];

    const columnas = [
        {
            key: 'name',
            label: 'Nombre',
            render: (u: Usuario) => (
                <div className="flex items-center gap-2">
                    <span className="grid h-8 w-8 shrink-0 place-items-center rounded-full bg-primary-50 text-xs font-semibold text-primary-700">
                        {u.name
                            .split(' ')
                            .slice(0, 2)
                            .map((p) => p[0])
                            .join('')
                            .toUpperCase()}
                    </span>
                    <div className="min-w-0">
                        <div className="truncate font-medium text-warm-900">
                            {u.name}
                            {u.id === auth.user?.id && <span className="ml-1.5 text-xs text-gray-400">(tú)</span>}
                        </div>
                        <div className="truncate text-xs text-gray-500">{u.email}</div>
                    </div>
                </div>
            ),
        },
        {
            key: 'username',
            label: 'Usuario',
            render: (u: Usuario) => u.username ?? <span className="text-gray-400">—</span>,
        },
        {
            key: 'roles',
            label: 'Rol',
            getSearchValue: (u: Usuario) => u.roles?.map((r) => r.name).join(', ') ?? '',
            render: (u: Usuario) => (
                <div className="flex flex-wrap gap-1">
                    {u.roles?.map((r) => (
                        <Badge key={r.id} variant={r.name === SUPER_ADMIN ? 'amber' : 'blue'}>
                            {r.name}
                        </Badge>
                    ))}
                </div>
            ),
        },
        {
            key: 'sucursal',
            label: 'Sucursal',
            getSearchValue: (u: Usuario) => u.sucursal?.nombre ?? 'Toda la cadena',
            render: (u: Usuario) => u.sucursal?.nombre ?? <span className="text-gray-500">Toda la cadena</span>,
        },
        {
            key: 'tiene_pin',
            label: 'PIN',
            render: (u: Usuario) =>
                u.tiene_pin ? <Badge variant="green">Sí</Badge> : <span className="text-gray-400">—</span>,
        },
        {
            key: 'activo',
            label: 'Estado',
            render: (u: Usuario) =>
                u.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (u: Usuario) =>
                !intocable(u) && (
                    <>
                        {puede('user.edit') && (
                            <button aria-label="Editar" onClick={() => abrir(u)} className={claseAccion('editar')}>
                                <Edit className="h-4 w-4" />
                            </button>
                        )}
                        {puede('user.delete') && u.id !== auth.user?.id && (
                            <button
                                aria-label="Eliminar"
                                onClick={() => {
                                    setErrorEliminar(null);
                                    setEliminando(u);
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
        <AppLayout title="Usuarios">
            <Head title="Usuarios" />
            <PageHeader
                title="Usuarios"
                actions={puede('user.create') && <CreateButton onClick={() => abrir(null)}>Nuevo usuario</CreateButton>}
            />

            <ConResumen cifras={cifrasDe.usuarios(usuarios)}>
                <DataTable columns={columnas} rows={usuarios} searchPlaceholder="Buscar usuarios..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? `Editar ${editando.name}` : 'Nuevo usuario'}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-usuario" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-usuario" onSubmit={guardar} className="space-y-3">
                    <Input label="Nombre" icon={UserIcon} {...campo('name')} autoFocus />
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Input label="Correo" icon={Mail} type="email" {...campo('email')} />
                        <Input
                            label="Usuario"
                            icon={AtSign}
                            opcional
                            placeholder="Ej. lparedes"
                            {...campo('username')}
                        />
                    </div>
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Input
                            label={editando ? 'Nueva contraseña' : 'Contraseña'}
                            icon={Lock}
                            type="password"
                            autoComplete="new-password"
                            opcional={Boolean(editando)}
                            placeholder={editando ? 'Déjala vacía para no cambiarla' : 'Mínimo 6 caracteres'}
                            {...campo('password')}
                        />
                        <Input
                            label={editando?.tiene_pin ? 'Nuevo PIN' : 'PIN'}
                            icon={KeyRound}
                            inputMode="numeric"
                            maxLength={4}
                            opcional
                            placeholder={editando?.tiene_pin ? 'Ya tiene PIN; vacío para mantenerlo' : '4 dígitos'}
                            disabled={form.data.quitar_pin}
                            {...campo('pin')}
                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                form.setData('pin', e.target.value.replace(/\D/g, '').slice(0, 4))
                            }
                        />
                    </div>
                    {editando?.tiene_pin && (
                        <label className="flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={form.data.quitar_pin}
                                onChange={(e) => form.setData({ ...form.data, quitar_pin: e.target.checked, pin: '' })}
                                className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                            />
                            Quitarle el PIN (ya no entra por Caja / Salón)
                        </label>
                    )}
                    <Select
                        label="Sucursal"
                        icon={Building2}
                        value={form.data.sucursal_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('sucursal_id', e.target.value)}
                        error={form.errors.sucursal_id}
                        options={[
                            { value: '', label: 'Toda la cadena' },
                            ...sucursales.map((s) => ({ value: String(s.id), label: s.nombre })),
                        ]}
                    />

                    <div>
                        <span className="mb-1.5 block text-sm font-semibold text-gray-700">Roles</span>
                        <div className="flex flex-wrap gap-2">
                            {roles.map((r) => {
                                const marcado = form.data.roles.includes(r.id);
                                return (
                                    <button
                                        type="button"
                                        key={r.id}
                                        onClick={() => alternarRol(r.id)}
                                        aria-pressed={marcado}
                                        className={`cursor-pointer rounded-full border px-3 py-1 text-sm transition-colors ${
                                            marcado
                                                ? 'border-primary-600 bg-primary-600 text-white'
                                                : 'border-gray-300 bg-white text-gray-700 hover:border-primary-400'
                                        }`}
                                    >
                                        {r.name}
                                    </button>
                                );
                            })}
                        </div>
                        {errorRoles && <p className="mt-1 text-xs text-red-600">{errorRoles}</p>}
                        <p className="mt-1 text-xs text-gray-500">Lo que puede hacer cada rol se define en Accesos.</p>
                    </div>

                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Usuario activo (un usuario inactivo no puede entrar)
                    </label>
                    {errores.activo && <p className="text-xs text-red-600">{errores.activo}</p>}
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar usuario"
                size="sm"
                mensaje={errorEliminar ?? `¿Eliminar a "${eliminando?.name}"? Esta acción no se puede deshacer.`}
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

import { Head, router, useForm } from '@inertiajs/react';
import { Edit, KeyRound, Trash2, UserCheck, UserRound, UserX, Users } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { CARGOS, PERIODOS } from '@/lib/personal';
import { usePermisos } from '@/lib/permisos';

interface Empleado {
    id: number;
    tipo_doc: string;
    num_doc: string | null;
    nombre: string;
    cargo: string;
    telefono: string | null;
    ingreso: string;
    sueldo: string;
    periodo_pago: string;
    user_id: number | null;
    nota: string | null;
    activo: boolean;
    user?: { name: string } | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    empleados: Empleado[];
    usuarios: { id: number; name: string; email: string }[];
    cargos: string[];
    periodos: string[];
    hoy: string;
}

const DOCS: Record<string, string> = { dni: 'DNI', ce: 'C.E.', otro: 'Sin documento' };
const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#e11d48', '#0891b2', '#94a3b8'];
const fecha = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;

export default function EmpleadosIndex({ sucursal, sucursales, empleados, usuarios, cargos, periodos, hoy }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Empleado | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Empleado | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const vacio = {
        tipo_doc: 'dni',
        num_doc: '',
        nombre: '',
        cargo: 'mozo',
        telefono: '',
        ingreso: hoy,
        sueldo: '',
        periodo_pago: 'mensual',
        user_id: '' as number | '',
        nota: '',
        activo: true,
    };
    const form = useForm(vacio);

    function abrir(e: Empleado | null) {
        setEditando(e);
        form.clearErrors();
        form.setData(
            e
                ? {
                      tipo_doc: e.tipo_doc,
                      num_doc: e.num_doc ?? '',
                      nombre: e.nombre,
                      cargo: e.cargo,
                      telefono: e.telefono ?? '',
                      ingreso: e.ingreso.slice(0, 10),
                      sueldo: e.sueldo,
                      periodo_pago: e.periodo_pago,
                      user_id: e.user_id ?? '',
                      nota: e.nota ?? '',
                      activo: e.activo,
                  }
                : vacio,
        );
        setAbierto(true);
    }

    function guardar(ev: FormEvent) {
        ev.preventDefault();
        form.transform((d) => ({
            ...d,
            num_doc: d.num_doc || null,
            telefono: d.telefono || null,
            ingreso: d.ingreso || null,
            user_id: d.user_id || null,
            nota: d.nota || null,
        }));
        const cerrar = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/empleados/${editando.id}`, cerrar);
        else form.post(`/sucursales/${sucursal.id}/empleados`, cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/empleados/${eliminando.id}`, {
            preserveScroll: true,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.empleado ?? 'No se pudo eliminar.'),
        });
    }

    const total = empleados.length;
    const grupo = (label: string, icono: unknown, tono: string, filtro: (e: Empleado) => boolean) => {
        const n = empleados.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const porCargo = new Map<string, number>();
    empleados.filter((e) => e.activo).forEach((e) => porCargo.set(e.cargo, (porCargo.get(e.cargo) ?? 0) + 1));
    const cifras = {
        tarjetas: [
            { label: 'Empleados', valor: total, icono: Users, tono: 'modulo', todas: true },
            grupo('Activos', UserCheck, 'verde', (e) => e.activo),
            grupo('Con usuario del sistema', KeyRound, 'neutro', (e) => e.user_id !== null),
            grupo('Inactivos', UserX, 'rojo', (e) => !e.activo),
        ],
        reparto: {
            titulo: 'Activos por cargo',
            formato: String,
            partes: [...porCargo].map(([c, n], i) => ({
                nombre: CARGOS[c] ?? c,
                valor: n,
                color: COLORES[i % COLORES.length],
            })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Empleado',
            render: (e: Empleado) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <UserRound className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{e.nombre}</p>
                        {e.num_doc && (
                            <p className="font-mono text-xs text-warm-500">
                                {DOCS[e.tipo_doc]} {e.num_doc}
                            </p>
                        )}
                    </div>
                </div>
            ),
        },
        {
            key: 'cargo',
            label: 'Cargo',
            getSearchValue: (e: Empleado) => CARGOS[e.cargo] ?? e.cargo,
            render: (e: Empleado) => CARGOS[e.cargo] ?? e.cargo,
        },
        { key: 'telefono', label: 'Teléfono', render: (e: Empleado) => e.telefono ?? '—' },
        {
            key: 'ingreso',
            label: 'Ingreso',
            render: (e: Empleado) => <span className="whitespace-nowrap">{fecha(e.ingreso)}</span>,
        },
        {
            key: 'sueldo',
            label: 'Sueldo',
            align: 'right',
            getSortValue: (e: Empleado) => Number(e.sueldo),
            render: (e: Empleado) => (
                <span className="whitespace-nowrap">
                    <b>{soles(e.sueldo)}</b> <span className="text-xs text-warm-500">{PERIODOS[e.periodo_pago]}</span>
                </span>
            ),
        },
        {
            key: 'user',
            label: 'Usuario',
            getSearchValue: (e: Empleado) => e.user?.name ?? '',
            render: (e: Empleado) => e.user?.name ?? <span className="text-warm-400">—</span>,
        },
        {
            key: 'activo',
            label: 'Estado',
            render: (e: Empleado) =>
                e.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (e: Empleado) => (
                <>
                    {puede('empleado.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(e)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('empleado.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(e);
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

    const texto = (k: 'num_doc' | 'nombre' | 'telefono' | 'sueldo' | 'nota' | 'ingreso') => ({
        value: form.data[k],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(k, e.target.value),
        error: form.errors[k],
    });

    return (
        <AppLayout title="Empleados">
            <Head title="Empleados" />
            <PageHeader
                title={`Empleados · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/empleados`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('empleado.create') && (
                            <CreateButton onClick={() => abrir(null)}>Nuevo empleado</CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={empleados}
                    searchPlaceholder="Buscar por nombre, cargo o documento..."
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar empleado' : 'Nuevo empleado'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-empleado" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-empleado" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <Input label="Nombre completo" autoFocus {...texto('nombre')} />
                    </div>
                    <Select
                        label="Documento"
                        icon={null}
                        value={form.data.tipo_doc}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo_doc', e.target.value)}
                        options={Object.entries(DOCS).map(([value, label]) => ({ value, label }))}
                    />
                    <Input label="Número" opcional={form.data.tipo_doc === 'otro'} {...texto('num_doc')} />
                    <Select
                        label="Cargo"
                        icon={null}
                        value={form.data.cargo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('cargo', e.target.value)}
                        error={form.errors.cargo}
                        options={cargos.map((c) => ({ value: c, label: CARGOS[c] ?? c }))}
                    />
                    <Input label="Teléfono" opcional {...texto('telefono')} />
                    <Input label="Sueldo" type="number" step="0.01" min="0" {...texto('sueldo')} />
                    <Select
                        label="Se le paga"
                        icon={null}
                        value={form.data.periodo_pago}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('periodo_pago', e.target.value)}
                        error={form.errors.periodo_pago}
                        options={periodos.map((p) => ({ value: p, label: PERIODOS[p] ?? p }))}
                    />
                    <Input label="Fecha de ingreso" type="date" max={hoy} {...texto('ingreso')} />
                    <SearchSelect
                        label="Usuario del sistema"
                        value={form.data.user_id}
                        onChange={(id: number) => form.setData('user_id', id ? Number(id) : '')}
                        placeholder="Ninguno"
                        error={form.errors.user_id}
                        options={usuarios.map((u) => ({ value: u.id, label: u.name, detalle: u.email }))}
                    />
                    <div className="col-span-2">
                        <Input label="Nota" opcional {...texto('nota')} />
                    </div>
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Empleado activo
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar empleado"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar a "{eliminando?.nombre}"?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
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

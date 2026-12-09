import { Head, router, useForm } from '@inertiajs/react';
import { Edit, Handshake, IdCard, Phone, Repeat, Trash2, UserRound } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Cliente {
    id: number;
    tipo_doc: string;
    num_doc: string | null;
    nombre: string;
    telefono: string | null;
    email: string | null;
    direccion: string | null;
    referencia: string | null;
    nota: string | null;
    activo: boolean;
    limite_credito: string | null;
    dias_credito: number;
    pedidos_count?: number;
}

const DOCS: Record<string, string> = { dni: 'DNI', ruc: 'RUC', ce: 'C.E.', otro: 'Sin documento' };
const FRECUENTE = 3;

const vacio = {
    tipo_doc: 'dni',
    num_doc: '',
    nombre: '',
    telefono: '',
    email: '',
    direccion: '',
    referencia: '',
    nota: '',
    limite_credito: '',
    dias_credito: '',
    activo: true,
};
type Campo = Exclude<keyof typeof vacio, 'activo'>;
const opciones = { preserveScroll: true };

export default function ClientesIndex({ clientes }: { clientes: Cliente[] }) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Cliente | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Cliente | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm(vacio);

    function abrir(c: Cliente | null) {
        setEditando(c);
        form.clearErrors();
        form.setData(
            c
                ? {
                      tipo_doc: c.tipo_doc,
                      num_doc: c.num_doc ?? '',
                      nombre: c.nombre,
                      telefono: c.telefono ?? '',
                      email: c.email ?? '',
                      direccion: c.direccion ?? '',
                      referencia: c.referencia ?? '',
                      nota: c.nota ?? '',
                      limite_credito: c.limite_credito ?? '',
                      dias_credito: c.limite_credito ? String(c.dias_credito) : '',
                      activo: c.activo,
                  }
                : vacio,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            num_doc: d.num_doc || null,
            telefono: d.telefono || null,
            email: d.email || null,
            direccion: d.direccion || null,
            referencia: d.referencia || null,
            nota: d.nota || null,
            limite_credito: d.limite_credito || null,
            dias_credito: Number(d.dias_credito) || 0,
        }));
        const cerrar = { ...opciones, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/clientes/${editando.id}`, cerrar);
        else form.post('/clientes', cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/clientes/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.cliente ?? 'No se pudo eliminar.'),
        });
    }

    const total = clientes.length;
    const grupo = (label: string, icono: unknown, tono: string, filtro: (c: Cliente) => boolean) => {
        const n = clientes.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const porDoc = new Map<string, number>();
    clientes.forEach((c) => porDoc.set(c.tipo_doc, (porDoc.get(c.tipo_doc) ?? 0) + 1));
    const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#94a3b8'];
    const cifras = {
        tarjetas: [
            { label: 'Clientes', valor: total, icono: UserRound, tono: 'modulo', todas: true },
            grupo('Con RUC', IdCard, 'verde', (c) => c.tipo_doc === 'ruc'),
            grupo('Con teléfono', Phone, 'neutro', (c) => Boolean(c.telefono)),
            grupo(`Frecuentes (${FRECUENTE}+ pedidos)`, Repeat, 'ambar', (c) => (c.pedidos_count ?? 0) >= FRECUENTE),
            grupo('Con crédito', Handshake, 'neutro', (c) => Number(c.limite_credito) > 0),
        ],
        reparto: {
            titulo: 'Por documento',
            formato: String,
            partes: [...porDoc].map(([d, n], i) => ({
                nombre: DOCS[d] ?? d,
                valor: n,
                color: colores[i % colores.length],
            })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Cliente',
            render: (c: Cliente) => (
                <span className="inline-flex items-center gap-2 font-medium whitespace-nowrap text-warm-900">
                    <UserRound className="h-4 w-4 shrink-0 text-primary-600" />
                    {c.nombre}
                </span>
            ),
        },
        {
            key: 'num_doc',
            label: 'Documento',
            getSearchValue: (c: Cliente) => c.num_doc ?? '',
            render: (c: Cliente) => (
                <span className="font-mono text-xs whitespace-nowrap">
                    {c.num_doc ? `${DOCS[c.tipo_doc]} ${c.num_doc}` : '—'}
                </span>
            ),
        },
        {
            key: 'telefono',
            label: 'Teléfono',
            render: (c: Cliente) => <span className="whitespace-nowrap">{c.telefono ?? '—'}</span>,
        },
        {
            key: 'direccion',
            label: 'Dirección',
            render: (c: Cliente) => <span className="line-clamp-1 max-w-xs">{c.direccion ?? '—'}</span>,
        },
        {
            key: 'limite_credito',
            label: 'Crédito',
            align: 'right',
            getSortValue: (c: Cliente) => Number(c.limite_credito),
            render: (c: Cliente) =>
                Number(c.limite_credito) > 0 ? (
                    <span className="whitespace-nowrap">
                        S/ {Number(c.limite_credito).toFixed(2)}
                        <span className="text-xs text-warm-500"> · {c.dias_credito} d</span>
                    </span>
                ) : (
                    <span className="text-warm-400">—</span>
                ),
        },
        { key: 'pedidos_count', label: 'Pedidos', align: 'right', render: (c: Cliente) => c.pedidos_count ?? 0 },
        {
            key: 'activo',
            label: 'Estado',
            render: (c: Cliente) =>
                c.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Cliente) => (
                <>
                    {puede('cliente.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(c)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('cliente.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(c);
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

    const campo = (k: Campo) => ({
        value: form.data[k],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(k, e.target.value),
        error: form.errors[k],
    });

    return (
        <AppLayout title="Clientes">
            <Head title="Clientes" />
            <PageHeader
                title="Clientes"
                actions={
                    puede('cliente.create') && <CreateButton onClick={() => abrir(null)}>Nuevo cliente</CreateButton>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={clientes}
                    searchPlaceholder="Buscar por nombre, documento o teléfono..."
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar cliente' : 'Nuevo cliente'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-cliente" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-cliente" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Select
                        label="Documento"
                        icon={null}
                        value={form.data.tipo_doc}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo_doc', e.target.value)}
                        error={form.errors.tipo_doc}
                        options={Object.entries(DOCS).map(([value, label]) => ({ value, label }))}
                    />
                    <Input label="Número" opcional={form.data.tipo_doc === 'otro'} {...campo('num_doc')} />
                    <div className="col-span-2">
                        <Input
                            label={form.data.tipo_doc === 'ruc' ? 'Razón social' : 'Nombre'}
                            autoFocus
                            {...campo('nombre')}
                        />
                    </div>
                    <Input label="Teléfono" opcional {...campo('telefono')} />
                    <Input label="Correo" type="email" opcional {...campo('email')} />
                    <div className="col-span-2">
                        <Input label="Dirección" opcional {...campo('direccion')} />
                    </div>
                    <Input label="Referencia" opcional placeholder="Frente al parque…" {...campo('referencia')} />
                    <Input label="Nota" opcional placeholder="Alérgico al maní, mesa favorita…" {...campo('nota')} />
                    <Input
                        label="Límite de crédito (S/)"
                        type="number"
                        min="0"
                        step="0.01"
                        opcional
                        placeholder="Sin crédito"
                        {...campo('limite_credito')}
                    />
                    <Input
                        label="Días de crédito"
                        type="number"
                        min="0"
                        max="365"
                        opcional
                        placeholder="0"
                        {...campo('dias_credito')}
                    />
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Cliente activo
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar cliente"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.nombre}"?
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

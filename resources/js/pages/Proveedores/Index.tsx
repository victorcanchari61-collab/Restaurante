import { Head, router, useForm } from '@inertiajs/react';
import { CircleCheck, CircleX, Edit, Phone, Trash2, Truck } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    FiltroSucursal,
    SucursalesCampo,
    SucursalesChips,
    filtrarPorSucursal,
    nombresSucursales,
    sucursalesIniciales,
    type SucursalCatalogo,
} from '@/components/SucursalesCatalogo';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { RUBROS } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Proveedor {
    id: number;
    tipo_doc: string;
    num_doc: string | null;
    razon_social: string;
    nombre_comercial: string | null;
    rubro: string;
    telefono: string | null;
    email: string | null;
    direccion: string | null;
    contacto: string | null;
    dias_credito: number;
    exento_retencion: boolean;
    activo: boolean;
    compras_count?: number;
    sucursales?: SucursalCatalogo[];
}

interface Props {
    proveedores: Proveedor[];
    rubros: string[];
    sucursales: SucursalCatalogo[];
    sucursal_activa: number;
    filtros: { sucursal: number };
}

const vacio = {
    tipo_doc: 'ruc',
    num_doc: '',
    razon_social: '',
    nombre_comercial: '',
    rubro: 'abarrotes',
    telefono: '',
    email: '',
    direccion: '',
    contacto: '',
    dias_credito: '0',
    exento_retencion: false,
    activo: true,
    sucursales: [] as number[],
};
type Campo = Exclude<keyof typeof vacio, 'activo' | 'exento_retencion' | 'sucursales'>;
const opciones = { preserveScroll: true };
const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];

export default function ProveedoresIndex({ proveedores, rubros, sucursales, sucursal_activa, filtros }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Proveedor | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Proveedor | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm(vacio);

    function abrir(p: Proveedor | null) {
        setEditando(p);
        form.clearErrors();
        form.setData(
            p
                ? {
                      tipo_doc: p.tipo_doc,
                      num_doc: p.num_doc ?? '',
                      razon_social: p.razon_social,
                      nombre_comercial: p.nombre_comercial ?? '',
                      rubro: p.rubro,
                      telefono: p.telefono ?? '',
                      email: p.email ?? '',
                      direccion: p.direccion ?? '',
                      contacto: p.contacto ?? '',
                      dias_credito: String(p.dias_credito),
                      exento_retencion: p.exento_retencion,
                      activo: p.activo,
                      sucursales: sucursalesIniciales(p, sucursal_activa),
                  }
                : { ...vacio, sucursales: sucursalesIniciales(null, sucursal_activa) },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            num_doc: d.num_doc || null,
            nombre_comercial: d.nombre_comercial || null,
            telefono: d.telefono || null,
            email: d.email || null,
            direccion: d.direccion || null,
            contacto: d.contacto || null,
            dias_credito: Number(d.dias_credito || 0),
        }));
        const cerrar = { ...opciones, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/proveedores/${editando.id}`, cerrar);
        else form.post('/proveedores', cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/proveedores/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.proveedor ?? 'No se pudo eliminar.'),
        });
    }

    const total = proveedores.length;
    const activos = proveedores.filter((p) => p.activo).length;
    const porRubro = new Map<string, number>();
    proveedores.forEach((p) => porRubro.set(p.rubro, (porRubro.get(p.rubro) ?? 0) + 1));
    const cifras = {
        tarjetas: [
            { label: 'Proveedores', valor: total, icono: Truck, tono: 'modulo', todas: true },
            {
                label: 'Activos',
                valor: activos,
                icono: CircleCheck,
                tono: 'verde',
                filtro: (p: Proveedor) => p.activo,
                parte: total ? activos / total : 0,
            },
            {
                label: 'Inactivos',
                valor: total - activos,
                icono: CircleX,
                tono: 'rojo',
                filtro: (p: Proveedor) => !p.activo,
                parte: total ? (total - activos) / total : 0,
            },
        ],
        reparto: {
            titulo: 'Por rubro',
            formato: String,
            partes: [...porRubro].map(([r, n], i) => ({
                nombre: RUBROS[r] ?? r,
                valor: n,
                color: colores[i % colores.length],
            })),
        },
    };

    const columnas = [
        {
            key: 'razon_social',
            label: 'Proveedor',
            getSearchValue: (p: Proveedor) => [p.razon_social, p.nombre_comercial, p.num_doc].filter(Boolean).join(' '),
            render: (p: Proveedor) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Truck className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{p.razon_social}</p>
                        {p.nombre_comercial && <p className="text-xs text-warm-500">{p.nombre_comercial}</p>}
                    </div>
                </div>
            ),
        },
        {
            key: 'num_doc',
            label: 'Documento',
            render: (p: Proveedor) => (
                <span className="font-mono text-xs whitespace-nowrap">
                    {p.num_doc ? `${p.tipo_doc.toUpperCase()} ${p.num_doc}` : '—'}
                </span>
            ),
        },
        {
            key: 'rubro',
            label: 'Rubro',
            getSearchValue: (p: Proveedor) => RUBROS[p.rubro] ?? p.rubro,
            render: (p: Proveedor) => <span className="whitespace-nowrap">{RUBROS[p.rubro] ?? p.rubro}</span>,
        },
        {
            key: 'contacto',
            label: 'Contacto',
            getSearchValue: (p: Proveedor) => [p.contacto, p.telefono, p.email].filter(Boolean).join(' '),
            render: (p: Proveedor) => (
                <div className="whitespace-nowrap">
                    <p>{p.contacto ?? '—'}</p>
                    {p.telefono && (
                        <p className="inline-flex items-center gap-1 text-xs text-warm-500">
                            <Phone className="h-3 w-3" />
                            {p.telefono}
                        </p>
                    )}
                </div>
            ),
        },
        {
            key: 'dias_credito',
            label: 'Crédito',
            align: 'right',
            render: (p: Proveedor) => (p.dias_credito > 0 ? `${p.dias_credito} días` : 'Contado'),
        },
        {
            key: 'sucursales',
            label: 'Sucursales',
            getSearchValue: (p: Proveedor) => nombresSucursales(p.sucursales),
            render: (p: Proveedor) => <SucursalesChips sucursales={p.sucursales} />,
        },
        { key: 'compras_count', label: 'Compras', align: 'right', render: (p: Proveedor) => p.compras_count ?? 0 },
        {
            key: 'activo',
            label: 'Estado',
            render: (p: Proveedor) =>
                p.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Proveedor) => (
                <>
                    {puede('proveedor.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(p)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('proveedor.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(p);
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
        <AppLayout title="Proveedores">
            <Head title="Proveedores" />
            <PageHeader
                title="Proveedores"
                actions={
                    puede('proveedor.create') && (
                        <CreateButton onClick={() => abrir(null)}>Nuevo proveedor</CreateButton>
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={proveedores}
                    searchPlaceholder="Buscar por nombre, RUC o contacto..."
                    filtrosExtraActivos={filtros.sucursal ? 1 : 0}
                    onRestablecerFiltrosExtra={() => filtrarPorSucursal('/proveedores', 0)}
                    filtrosExtra={
                        sucursales.length > 1 ? (
                            <FiltroSucursal ruta="/proveedores" sucursales={sucursales} valor={filtros.sucursal} />
                        ) : null
                    }
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar proveedor' : 'Nuevo proveedor'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-proveedor" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-proveedor" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Select
                        label="Documento"
                        icon={null}
                        value={form.data.tipo_doc}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo_doc', e.target.value)}
                        error={form.errors.tipo_doc}
                        options={[
                            { value: 'ruc', label: 'RUC' },
                            { value: 'dni', label: 'DNI' },
                            { value: 'otro', label: 'Sin documento / otro' },
                        ]}
                    />
                    <Input label="Número" opcional={form.data.tipo_doc === 'otro'} {...campo('num_doc')} />
                    <div className="col-span-2">
                        <Input label="Razón social" autoFocus {...campo('razon_social')} />
                    </div>
                    <Input label="Nombre comercial" opcional {...campo('nombre_comercial')} />
                    <Select
                        label="Rubro"
                        icon={null}
                        value={form.data.rubro}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('rubro', e.target.value)}
                        error={form.errors.rubro}
                        options={rubros.map((r) => ({ value: r, label: RUBROS[r] ?? r }))}
                    />
                    <Input label="Contacto" opcional placeholder="Quién atiende" {...campo('contacto')} />
                    <Input label="Teléfono" opcional {...campo('telefono')} />
                    <Input label="Correo" type="email" opcional {...campo('email')} />
                    <Input label="Días de crédito" type="number" min="0" step="1" {...campo('dias_credito')} />
                    <div className="col-span-2">
                        <Input label="Dirección" opcional {...campo('direccion')} />
                    </div>
                    <div className="col-span-2">
                        <SucursalesCampo
                            sucursales={sucursales}
                            value={form.data.sucursales}
                            onChange={(ids) => form.setData('sucursales', ids)}
                            error={form.errors.sucursales}
                        />
                    </div>
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Proveedor activo
                    </label>
                    {form.data.tipo_doc === 'ruc' && (
                        <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={form.data.exento_retencion}
                                onChange={(e) => form.setData('exento_retencion', e.target.checked)}
                                className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                            />
                            No se le retiene (buen contribuyente o agente de retención/percepción)
                        </label>
                    )}
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar proveedor"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.razon_social}"?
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

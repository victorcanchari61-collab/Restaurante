import { Head, router, useForm } from '@inertiajs/react';
import { Boxes, Coins, Edit, Ruler, Tags, Trash2, TriangleAlert } from 'lucide-react';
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
import { CATEGORIAS_INSUMO, UNIDADES, cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Insumo {
    id: number;
    nombre: string;
    categoria: string;
    unidad: string;
    perecible: boolean;
    costo: string;
    stock_minimo: string;
    activo: boolean;
    recetas_count?: number;
    sucursales?: SucursalCatalogo[];
}

interface Props {
    insumos: Insumo[];
    unidades: string[];
    categorias: string[];
    sucursales: SucursalCatalogo[];
    sucursal_activa: number;
    filtros: { sucursal: number };
}

const vacio = {
    nombre: '',
    categoria: 'cocina',
    unidad: 'kg',
    perecible: false,
    costo: '',
    stock_minimo: '',
    activo: true,
    sucursales: [] as number[],
};
const opciones = { preserveScroll: true };

export default function Index({ insumos, unidades, categorias, sucursales, sucursal_activa, filtros }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Insumo | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Insumo | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm(vacio);

    function abrir(insumo: Insumo | null) {
        setEditando(insumo);
        form.clearErrors();
        form.setData(
            insumo
                ? {
                      nombre: insumo.nombre,
                      categoria: insumo.categoria,
                      unidad: insumo.unidad,
                      perecible: insumo.perecible,
                      costo: String(Number(insumo.costo)),
                      stock_minimo: String(Number(insumo.stock_minimo)),
                      activo: insumo.activo,
                      sucursales: sucursalesIniciales(insumo, sucursal_activa),
                  }
                : { ...vacio, sucursales: sucursalesIniciales(null, sucursal_activa) },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        const cerrar = { ...opciones, onSuccess: () => setAbierto(false) };
        form.transform((d) => ({ ...d, costo: d.costo || '0', stock_minimo: d.stock_minimo || '0' }));
        if (editando) form.put(`/insumos/${editando.id}`, cerrar);
        else form.post('/insumos', cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/insumos/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.insumo ?? 'No se pudo eliminar.'),
        });
    }

    const columnas = [
        {
            key: 'nombre',
            label: 'Insumo',
            render: (i: Insumo) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <Boxes className="h-4 w-4 text-primary-600" />
                    {i.nombre}
                    {i.perecible && <Badge variant="amber">Perecible</Badge>}
                </span>
            ),
        },
        {
            key: 'categoria',
            label: 'Categoría',
            getSearchValue: (i: Insumo) => CATEGORIAS_INSUMO[i.categoria] ?? i.categoria,
            render: (i: Insumo) => <span className="whitespace-nowrap">{CATEGORIAS_INSUMO[i.categoria]}</span>,
        },
        { key: 'unidad', label: 'Unidad', render: (i: Insumo) => i.unidad },
        {
            key: 'costo',
            label: 'Costo por unidad',
            align: 'right',
            render: (i: Insumo) => (
                <span className="whitespace-nowrap">
                    S/ {Number(i.costo).toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 4 })}
                </span>
            ),
        },
        {
            key: 'stock_minimo',
            label: 'Stock mínimo',
            align: 'right',
            render: (i: Insumo) =>
                Number(i.stock_minimo) > 0 ? (
                    <span className="whitespace-nowrap">
                        {cantidadTexto(i.stock_minimo)} {i.unidad}
                    </span>
                ) : (
                    '—'
                ),
        },
        {
            key: 'sucursales',
            label: 'Sucursales',
            getSearchValue: (i: Insumo) => nombresSucursales(i.sucursales),
            render: (i: Insumo) => <SucursalesChips sucursales={i.sucursales} />,
        },
        { key: 'recetas_count', label: 'En recetas', align: 'right', render: (i: Insumo) => i.recetas_count ?? 0 },
        {
            key: 'activo',
            label: 'Estado',
            render: (i: Insumo) =>
                i.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (i: Insumo) => (
                <>
                    {puede('insumo.edit') && (
                        <button aria-label="Editar" onClick={() => abrir(i)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('insumo.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(i);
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
        <AppLayout title="Insumos">
            <Head title="Insumos" />
            <PageHeader
                title="Insumos"
                actions={
                    puede('insumo.create') && <CreateButton onClick={() => abrir(null)}>Nuevo insumo</CreateButton>
                }
            />

            <ConResumen cifras={cifrasDe.insumos(insumos)}>
                <DataTable
                    columns={columnas}
                    rows={insumos}
                    searchPlaceholder="Buscar insumos..."
                    filtrosExtraActivos={filtros.sucursal ? 1 : 0}
                    onRestablecerFiltrosExtra={() => filtrarPorSucursal('/insumos', 0)}
                    filtrosExtra={
                        sucursales.length > 1 ? (
                            <FiltroSucursal ruta="/insumos" sucursales={sucursales} valor={filtros.sucursal} />
                        ) : null
                    }
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar insumo' : 'Nuevo insumo'}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-insumo" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-insumo" onSubmit={guardar} className="space-y-3">
                    <Input
                        label="Nombre"
                        icon={Boxes}
                        placeholder="Arroz, Lomo fino, Inka Kola 500 ml, Detergente…"
                        value={form.data.nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                        error={form.errors.nombre}
                        autoFocus
                    />
                    <div className="grid grid-cols-2 gap-3">
                        <Select
                            label="Categoría"
                            icon={Tags}
                            value={form.data.categoria}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('categoria', e.target.value)}
                            error={form.errors.categoria}
                            options={categorias.map((c) => ({ value: c, label: CATEGORIAS_INSUMO[c] ?? c }))}
                        />
                        <Select
                            label="Unidad"
                            icon={Ruler}
                            value={form.data.unidad}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('unidad', e.target.value)}
                            error={form.errors.unidad}
                            options={unidades.map((u) => ({ value: u, label: UNIDADES[u] ?? u }))}
                        />
                        <Input
                            label={`Costo por ${form.data.unidad}`}
                            icon={Coins}
                            type="number"
                            step="0.0001"
                            min="0"
                            opcional
                            placeholder="0.00"
                            value={form.data.costo}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('costo', e.target.value)}
                            error={form.errors.costo}
                        />
                        <Input
                            label="Stock mínimo"
                            icon={TriangleAlert}
                            type="number"
                            step="0.001"
                            min="0"
                            opcional
                            placeholder="Avisar cuando baje de…"
                            value={form.data.stock_minimo}
                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                form.setData('stock_minimo', e.target.value)
                            }
                            error={form.errors.stock_minimo}
                        />
                    </div>
                    <SucursalesCampo
                        sucursales={sucursales}
                        value={form.data.sucursales}
                        onChange={(ids) => form.setData('sucursales', ids)}
                        error={form.errors.sucursales}
                    />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Insumo activo
                    </label>
                    <label className="flex items-start gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.perecible}
                            onChange={(e) => form.setData('perecible', e.target.checked)}
                            className="mt-0.5 h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        <span>
                            Perecible
                            <span className="block text-xs text-warm-500">
                                Cada entrada pide su fecha de vencimiento y se avisa antes de que venza.
                            </span>
                        </span>
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar insumo"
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

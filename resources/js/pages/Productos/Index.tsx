import { Head, router, useForm } from '@inertiajs/react';
import { ArrowDownWideNarrow, Banknote, ClipboardList, Copy, Edit, Tags, Trash2, UtensilsCrossed } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import { FoodCostBadge, type NivelFoodCost } from '@/components/inventario/FoodCost';
import RecetaModal, { type InsumoReceta, type LineaReceta } from '@/components/inventario/RecetaModal';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select, Tabs } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Producto {
    id: number;
    categoria_id: number;
    estacion_id: number | null;
    nombre: string;
    descripcion: string | null;
    precio: string;
    activo: boolean;
    recetas?: LineaReceta[] | null;
}

interface Categoria {
    id: number;
    nombre: string;
    orden: number;
    activo: boolean;
    productos_count?: number;
}

interface Estacion {
    id: number;
    nombre: string;
    activo: boolean;
}

/** Lo que cuesta el plato en la sucursal activa (ver Costo por plato). */
interface Costo {
    costo: string;
    food_cost: string | null;
    nivel: NivelFoodCost;
    sin_receta: boolean;
}

interface Sucursal {
    id: number;
    nombre: string;
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    productos: Producto[];
    categorias: Categoria[];
    estaciones: Estacion[];
    insumos: InsumoReceta[];
    costos: Record<number, Costo> | null;
}

const opciones = { preserveScroll: true, preserveState: true };
const categoriaVacia = { nombre: '', orden: 0, activo: true };

export default function Index({ sucursal, sucursales, productos, categorias, estaciones, insumos, costos }: Props) {
    const puede = usePermisos();
    const base = `/sucursales/${sucursal.id}`;
    const otras = sucursales.filter((s) => s.id !== sucursal.id);
    const [copiando, setCopiando] = useState(false);
    const copiaForm = useForm({ origen_id: '' });
    const [tab, setTab] = useState<'productos' | 'categorias'>('productos');

    const [productoModal, setProductoModal] = useState<{ abierto: boolean; producto: Producto | null }>({
        abierto: false,
        producto: null,
    });
    const [categoriaModal, setCategoriaModal] = useState<{ abierto: boolean; categoria: Categoria | null }>({
        abierto: false,
        categoria: null,
    });
    const [eliminar, setEliminar] = useState<{ tipo: 'producto' | 'categoria'; id: number; nombre: string } | null>(
        null,
    );
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const [receta, setReceta] = useState<Producto | null>(null);

    const productoForm = useForm({
        categoria_id: '',
        estacion_id: '',
        nombre: '',
        descripcion: '',
        precio: '',
        activo: true,
    });
    const categoriaForm = useForm(categoriaVacia);

    const nombreCategoria = new Map(categorias.map((c) => [c.id, c.nombre]));
    const nombreEstacion = new Map(estaciones.map((e) => [e.id, e.nombre]));
    // Las columnas muestran nombres; así la búsqueda y el orden también van por nombre.
    const filas = productos.map((p) => ({
        ...p,
        categoria: nombreCategoria.get(p.categoria_id) ?? '',
        estacion: p.estacion_id ? (nombreEstacion.get(p.estacion_id) ?? '') : '',
    }));
    type Fila = (typeof filas)[number];

    function abrirProducto(p: Producto | null) {
        productoForm.clearErrors();
        productoForm.setData(
            p
                ? {
                      categoria_id: String(p.categoria_id),
                      estacion_id: p.estacion_id ? String(p.estacion_id) : '',
                      nombre: p.nombre,
                      descripcion: p.descripcion ?? '',
                      precio: p.precio,
                      activo: p.activo,
                  }
                : {
                      categoria_id: String(categorias[0]?.id ?? ''),
                      estacion_id: '',
                      nombre: '',
                      descripcion: '',
                      precio: '',
                      activo: true,
                  },
        );
        setProductoModal({ abierto: true, producto: p });
    }

    function guardarProducto(e: FormEvent) {
        e.preventDefault();
        productoForm.transform((data) => ({
            ...data,
            categoria_id: Number(data.categoria_id) || null,
            estacion_id: data.estacion_id ? Number(data.estacion_id) : null,
            descripcion: data.descripcion.trim() || null,
        }));
        const cerrar = { ...opciones, onSuccess: () => setProductoModal({ abierto: false, producto: null }) };
        if (productoModal.producto) productoForm.put(`/productos/${productoModal.producto.id}`, cerrar);
        else productoForm.post(`${base}/productos`, cerrar);
    }

    function abrirCategoria(c: Categoria | null) {
        categoriaForm.clearErrors();
        categoriaForm.setData(
            c
                ? { nombre: c.nombre, orden: c.orden, activo: c.activo }
                : { ...categoriaVacia, orden: categorias.length + 1 },
        );
        setCategoriaModal({ abierto: true, categoria: c });
    }

    function guardarCategoria(e: FormEvent) {
        e.preventDefault();
        const editando = categoriaModal.categoria;
        const cerrar = { ...opciones, onSuccess: () => setCategoriaModal({ abierto: false, categoria: null }) };
        if (editando) categoriaForm.put(`/categorias/${editando.id}`, cerrar);
        else categoriaForm.post(`${base}/categorias`, cerrar);
    }

    function abrirCopia() {
        copiaForm.clearErrors();
        copiaForm.setData('origen_id', String(otras[0]?.id ?? ''));
        setCopiando(true);
    }

    function copiar(e: FormEvent) {
        e.preventDefault();
        copiaForm.transform((data) => ({ origen_id: Number(data.origen_id) || null }));
        copiaForm.post(`${base}/carta-copia`, { ...opciones, onSuccess: () => setCopiando(false) });
    }

    function confirmarEliminar() {
        if (!eliminar) return;
        const url = eliminar.tipo === 'categoria' ? `/categorias/${eliminar.id}` : `/productos/${eliminar.id}`;
        router.delete(url, {
            ...opciones,
            onSuccess: () => setEliminar(null),
            onError: (errores) => setErrorEliminar(errores.categoria ?? errores.producto ?? 'No se pudo eliminar.'),
        });
    }

    const estado = (activo: boolean) =>
        activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>;

    const pedirEliminar = (tipo: 'producto' | 'categoria', id: number, nombre: string) => {
        setErrorEliminar(null);
        setEliminar({ tipo, id, nombre });
    };

    const columnasProductos = [
        {
            key: 'nombre',
            label: 'Producto',
            render: (p: Fila) => (
                <span className="inline-flex min-w-0 items-center gap-2">
                    <UtensilsCrossed className="h-4 w-4 shrink-0 text-primary-600" />
                    <span className="truncate font-medium text-warm-900">{p.nombre}</span>
                    {p.descripcion && <span className="truncate text-xs text-warm-500">{p.descripcion}</span>}
                </span>
            ),
        },
        { key: 'categoria', label: 'Categoría' },
        {
            key: 'estacion',
            label: 'Estación',
            render: (p: Fila) => p.estacion || <span className="text-gray-400">No va a cocina</span>,
        },
        {
            key: 'precio',
            label: 'Precio',
            align: 'right',
            render: (p: Fila) => `S/ ${p.precio}`,
            getSortValue: (p: Fila) => Number(p.precio),
        },
        {
            key: 'receta',
            label: 'Costo receta',
            align: 'right',
            getSortValue: (p: Fila) => Number(costos?.[p.id]?.costo ?? 0),
            render: (p: Fila) => {
                const c = costos?.[p.id];
                if (!c || c.sin_receta) return <span className="text-warm-400">Sin receta</span>;
                return <span className="whitespace-nowrap">S/ {c.costo}</span>;
            },
        },
        {
            key: 'food_cost',
            label: 'Food cost',
            align: 'right',
            getSortValue: (p: Fila) => Number(costos?.[p.id]?.food_cost ?? -1),
            render: (p: Fila) => {
                const c = costos?.[p.id];
                return c ? <FoodCostBadge foodCost={c.food_cost} nivel={c.nivel} /> : null;
            },
        },
        { key: 'activo', label: 'Estado', render: (p: Fila) => estado(p.activo) },
        {
            type: 'actions',
            width: '150px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Fila) => (
                <>
                    {puede('producto.edit') && (
                        <button
                            aria-label="Receta"
                            title="Receta (insumos que lleva)"
                            onClick={() => setReceta(p)}
                            className={claseAccion('codigo')}
                        >
                            <ClipboardList className="h-4 w-4" />
                        </button>
                    )}
                    {puede('producto.edit') && (
                        <button aria-label="Editar" onClick={() => abrirProducto(p)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('producto.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => pedirEliminar('producto', p.id, p.nombre)}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    const columnasCategorias = [
        {
            key: 'nombre',
            label: 'Nombre',
            render: (c: Categoria) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <Tags className="h-4 w-4 text-primary-600" />
                    {c.nombre}
                </span>
            ),
        },
        { key: 'orden', label: 'Orden en la carta', align: 'right' },
        {
            key: 'productos_count',
            label: 'Productos',
            align: 'right',
            render: (c: Categoria) => c.productos_count ?? 0,
        },
        { key: 'activo', label: 'Estado', render: (c: Categoria) => estado(c.activo) },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Categoria) => (
                <>
                    {puede('categoria.edit') && (
                        <button aria-label="Editar" onClick={() => abrirCategoria(c)} className={claseAccion('editar')}>
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('categoria.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => pedirEliminar('categoria', c.id, c.nombre)}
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
        <AppLayout title="Productos">
            <Head title="Productos" />
            <PageHeader
                title={`Productos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {puede('producto.copiar') && otras.length > 0 && (
                            <Button variant="secondary" onClick={abrirCopia}>
                                <Copy className="h-4 w-4" />
                                Copiar carta
                            </Button>
                        )}
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/productos`)}
                            />
                        )}
                    </div>
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'productos', label: 'Productos', icon: UtensilsCrossed },
                        { key: 'categorias', label: 'Categorías', icon: Tags },
                    ]}
                    value={tab}
                    onChange={setTab}
                    extra={
                        tab === 'productos'
                            ? categorias.length > 0 &&
                              puede('producto.create') && (
                                  <CreateButton onClick={() => abrirProducto(null)}>Nuevo producto</CreateButton>
                              )
                            : puede('categoria.create') && (
                                  <CreateButton onClick={() => abrirCategoria(null)}>Nueva categoría</CreateButton>
                              )
                    }
                />
            </div>

            {tab === 'productos' ? (
                <ConResumen
                    key="productos"
                    cifras={cifrasDe.productos(productos, (id: number) => nombreCategoria.get(id))}
                >
                    <DataTable
                        columns={columnasProductos}
                        rows={filas}
                        filtros={[
                            {
                                key: 'categoria',
                                label: 'Categoría',
                                opciones: categorias.map((c) => ({ value: String(c.id), label: c.nombre })),
                                coincide: (p: Fila, v: string) => String(p.categoria_id) === v,
                            },
                            {
                                key: 'estacion',
                                label: 'Estación',
                                opciones: [
                                    { value: '', label: 'No va a cocina' },
                                    ...estaciones.map((e) => ({ value: String(e.id), label: e.nombre })),
                                ],
                                coincide: (p: Fila, v: string) => String(p.estacion_id ?? '') === v,
                            },
                        ]}
                        searchPlaceholder="Buscar productos..."
                        emptyMessage={categorias.length === 0 ? 'Primero crea las categorías de tu carta' : undefined}
                    />
                </ConResumen>
            ) : (
                <ConResumen key="categorias" cifras={cifrasDe.categorias(categorias)}>
                    <DataTable
                        columns={columnasCategorias}
                        rows={categorias}
                        searchPlaceholder="Buscar categorías..."
                    />
                </ConResumen>
            )}

            <Modal
                open={productoModal.abierto}
                onClose={() => setProductoModal({ abierto: false, producto: null })}
                title={productoModal.producto ? 'Editar producto' : 'Nuevo producto'}
                footer={
                    <>
                        <Button
                            variant="secondary"
                            onClick={() => setProductoModal({ abierto: false, producto: null })}
                        >
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-producto" loading={productoForm.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-producto" onSubmit={guardarProducto} className="space-y-3">
                    <Input
                        label="Nombre"
                        icon={UtensilsCrossed}
                        placeholder="Lomo saltado"
                        value={productoForm.data.nombre}
                        onChange={(e) => productoForm.setData('nombre', e.target.value)}
                        error={productoForm.errors.nombre}
                        autoFocus
                    />
                    <div className="grid gap-3 sm:grid-cols-2">
                        <Select
                            label="Categoría"
                            icon={null}
                            value={productoForm.data.categoria_id}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                productoForm.setData('categoria_id', e.target.value)
                            }
                            error={productoForm.errors.categoria_id}
                            options={categorias.map((c) => ({ value: String(c.id), label: c.nombre }))}
                        />
                        <Input
                            label="Precio (S/)"
                            icon={Banknote}
                            inputMode="decimal"
                            placeholder="0.00"
                            value={productoForm.data.precio}
                            onChange={(e) => productoForm.setData('precio', e.target.value)}
                            error={productoForm.errors.precio}
                        />
                    </div>
                    <Select
                        label="Estación donde se prepara"
                        icon={null}
                        value={productoForm.data.estacion_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            productoForm.setData('estacion_id', e.target.value)
                        }
                        error={productoForm.errors.estacion_id}
                        options={[
                            { value: '', label: 'Ninguna (no va a cocina)' },
                            ...estaciones
                                .filter((e) => e.activo || String(e.id) === productoForm.data.estacion_id)
                                .map((e) => ({ value: String(e.id), label: e.nombre })),
                        ]}
                    />
                    <div>
                        <label htmlFor="descripcion" className="mb-1.5 block text-sm font-semibold text-gray-800">
                            Descripción
                            <span className="ml-1.5 font-normal text-gray-400">(opcional)</span>
                        </label>
                        <textarea
                            id="descripcion"
                            rows={2}
                            value={productoForm.data.descripcion}
                            onChange={(e) => productoForm.setData('descripcion', e.target.value)}
                            className="block w-full rounded-md border border-transparent bg-field px-3 py-2 text-sm text-gray-900 transition-colors placeholder:text-gray-400 [&:not(:focus)]:hover:bg-field-hover focus:border-primary-600/60 focus:bg-white focus:outline-none"
                        />
                        {productoForm.errors.descripcion && (
                            <p className="mt-1 text-sm text-red-600">{productoForm.errors.descripcion}</p>
                        )}
                    </div>
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={productoForm.data.activo}
                            onChange={(e) => productoForm.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Producto activo (se puede vender)
                    </label>
                </form>
            </Modal>

            <Modal
                open={categoriaModal.abierto}
                onClose={() => setCategoriaModal({ abierto: false, categoria: null })}
                title={categoriaModal.categoria ? 'Editar categoría' : 'Nueva categoría'}
                size="sm"
                footer={
                    <>
                        <Button
                            variant="secondary"
                            onClick={() => setCategoriaModal({ abierto: false, categoria: null })}
                        >
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-categoria" loading={categoriaForm.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-categoria" onSubmit={guardarCategoria} className="space-y-3">
                    <Input
                        label="Nombre"
                        icon={Tags}
                        placeholder="Entradas, Fondos, Bebidas…"
                        value={categoriaForm.data.nombre}
                        onChange={(e) => categoriaForm.setData('nombre', e.target.value)}
                        error={categoriaForm.errors.nombre}
                        autoFocus
                    />
                    <Input
                        label="Orden en la carta"
                        icon={ArrowDownWideNarrow}
                        type="number"
                        min={0}
                        value={categoriaForm.data.orden}
                        onChange={(e) => categoriaForm.setData('orden', Number(e.target.value))}
                        error={categoriaForm.errors.orden}
                    />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={categoriaForm.data.activo}
                            onChange={(e) => categoriaForm.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Categoría activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminar !== null}
                onClose={() => setEliminar(null)}
                title={eliminar?.tipo === 'categoria' ? 'Eliminar categoría' : 'Eliminar producto'}
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminar?.nombre}"?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminar(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={confirmarEliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
            <Modal
                open={copiando}
                onClose={() => setCopiando(false)}
                title="Copiar carta"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setCopiando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-copia" loading={copiaForm.processing}>
                            Copiar
                        </Button>
                    </>
                }
            >
                <form id="form-copia" onSubmit={copiar} className="space-y-3">
                    <SearchSelect
                        label="Copiar desde"
                        icon={null}
                        clearable={false}
                        value={copiaForm.data.origen_id}
                        onChange={(id: string) => copiaForm.setData('origen_id', id)}
                        error={copiaForm.errors.origen_id}
                        options={otras.map((s) => ({ value: String(s.id), label: s.nombre }))}
                    />
                    <p className="text-sm text-gray-600">
                        Se agregan a {sucursal.nombre} las categorías, estaciones, productos y recetas que le falten. Lo
                        que ya tiene con el mismo nombre no cambia.
                    </p>
                </form>
            </Modal>
            <RecetaModal producto={receta} insumos={insumos} onClose={() => setReceta(null)} />
        </AppLayout>
    );
}

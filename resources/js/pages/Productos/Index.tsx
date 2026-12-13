import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowDownWideNarrow,
    Banknote,
    CalendarClock,
    ClipboardList,
    CircleDollarSign,
    Copy,
    Edit,
    Layers,
    SlidersHorizontal,
    Tags,
    Trash2,
    UtensilsCrossed,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import { FoodCostBadge, type NivelFoodCost } from '@/components/inventario/FoodCost';
import ComboModal, { type ComponenteCombo } from '@/components/carta/ComboModal';
import ModificadorModal, { type GrupoModificador } from '@/components/carta/ModificadorModal';
import RecetaModal, { type InsumoReceta, type LineaReceta } from '@/components/inventario/RecetaModal';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    Badge,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    PestanasModal,
    SearchSelect,
    Select,
    Tabs,
} from '@/components/ui';
import { cn } from '@/components/ui/cn';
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
    precio_llevar: string | null;
    precio_delivery: string | null;
    precio_qr: string | null;
    activo: boolean;
    tipo: 'simple' | 'combo';
    dias: string | null;
    hora_desde: string | null;
    hora_hasta: string | null;
    recetas?: LineaReceta[] | null;
    modificadores?: { id: number; nombre: string }[] | null;
    componentes?: ComponenteCombo[] | null;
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
    modificadores: GrupoModificador[];
    costos: Record<number, Costo> | null;
}

const DIAS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];

/** Canales con precio propio; el salón usa el precio del producto. */
const CANALES = [
    { key: 'llevar', campo: 'precio_llevar', label: 'Para llevar' },
    { key: 'delivery', campo: 'precio_delivery', label: 'Delivery' },
    { key: 'qr', campo: 'precio_qr', label: 'Carta QR' },
] as const;
type CanalPrecio = (typeof CANALES)[number]['key'];

/** Precios por canal distintos al del salón: "Llevar S/ 30.00 · QR S/ 28.00". */
function preciosDe(p: Producto): string | null {
    return (
        CANALES.filter((c) => p[c.campo] !== null)
            .map((c) => `${c.label} S/ ${p[c.campo]}`)
            .join(' · ') || null
    );
}

/** Cuándo se vende un producto con horario: "Lun, Mar · 12:00–16:00". */
function horarioDe(p: Producto): string | null {
    const dias = p.dias
        ? p.dias
              .split(',')
              .map((n) => DIAS[Number(n) - 1])
              .join(', ')
        : null;
    const horas = p.hora_desde || p.hora_hasta ? `${p.hora_desde ?? '00:00'}–${p.hora_hasta ?? '24:00'}` : null;
    return [dias, horas].filter(Boolean).join(' · ') || null;
}

const opciones = { preserveScroll: true, preserveState: true };
const categoriaVacia = { nombre: '', orden: 0, activo: true };

export default function Index({
    sucursal,
    sucursales,
    productos,
    categorias,
    estaciones,
    insumos,
    modificadores,
    costos,
}: Props) {
    const puede = usePermisos();
    const base = `/sucursales/${sucursal.id}`;
    const otras = sucursales.filter((s) => s.id !== sucursal.id);
    const [copiando, setCopiando] = useState(false);
    const copiaForm = useForm({ origen_id: '' });
    const [tab, setTab] = useState<'productos' | 'categorias' | 'modificadores'>('productos');
    const [pestana, setPestana] = useState<'datos' | 'precios' | 'modificadores' | 'horario'>('datos');
    const [grupoModal, setGrupoModal] = useState<{ abierto: boolean; grupo: GrupoModificador | null }>({
        abierto: false,
        grupo: null,
    });
    const [combo, setCombo] = useState<Producto | null>(null);

    const [productoModal, setProductoModal] = useState<{ abierto: boolean; producto: Producto | null }>({
        abierto: false,
        producto: null,
    });
    const [categoriaModal, setCategoriaModal] = useState<{ abierto: boolean; categoria: Categoria | null }>({
        abierto: false,
        categoria: null,
    });
    const [eliminar, setEliminar] = useState<{
        tipo: 'producto' | 'categoria' | 'modificador';
        id: number;
        nombre: string;
    } | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const [receta, setReceta] = useState<Producto | null>(null);

    const productoForm = useForm({
        categoria_id: '',
        estacion_id: '',
        nombre: '',
        descripcion: '',
        precio: '',
        activo: true,
        tipo: 'simple' as Producto['tipo'],
        dias: [] as number[],
        hora_desde: '',
        hora_hasta: '',
        modificadores: [] as number[],
        precios: { llevar: '', delivery: '', qr: '' } as Record<CanalPrecio, string>,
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
                      tipo: p.tipo,
                      dias: p.dias ? p.dias.split(',').map(Number) : [],
                      hora_desde: p.hora_desde ?? '',
                      hora_hasta: p.hora_hasta ?? '',
                      modificadores: (p.modificadores ?? []).map((m) => m.id),
                      precios: {
                          llevar: p.precio_llevar ?? '',
                          delivery: p.precio_delivery ?? '',
                          qr: p.precio_qr ?? '',
                      },
                  }
                : {
                      categoria_id: String(categorias[0]?.id ?? ''),
                      estacion_id: '',
                      nombre: '',
                      descripcion: '',
                      precio: '',
                      activo: true,
                      tipo: 'simple',
                      dias: [],
                      hora_desde: '',
                      hora_hasta: '',
                      modificadores: [],
                      precios: { llevar: '', delivery: '', qr: '' },
                  },
        );
        setPestana('datos');
        setProductoModal({ abierto: true, producto: p });
    }

    function guardarProducto(e: FormEvent) {
        e.preventDefault();
        productoForm.transform((data) => ({
            ...data,
            categoria_id: Number(data.categoria_id) || null,
            estacion_id: data.estacion_id ? Number(data.estacion_id) : null,
            descripcion: data.descripcion.trim() || null,
            hora_desde: data.hora_desde || null,
            hora_hasta: data.hora_hasta || null,
            precios: {
                llevar: data.precios.llevar.trim() || null,
                delivery: data.precios.delivery.trim() || null,
                qr: data.precios.qr.trim() || null,
            },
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
        const url =
            eliminar.tipo === 'categoria'
                ? `/categorias/${eliminar.id}`
                : eliminar.tipo === 'modificador'
                  ? `/modificadores/${eliminar.id}`
                  : `/productos/${eliminar.id}`;
        router.delete(url, {
            ...opciones,
            onSuccess: () => setEliminar(null),
            onError: (errores) => setErrorEliminar(errores.categoria ?? errores.producto ?? 'No se pudo eliminar.'),
        });
    }

    const estado = (activo: boolean) =>
        activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>;

    const pedirEliminar = (tipo: 'producto' | 'categoria' | 'modificador', id: number, nombre: string) => {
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
                    {p.tipo === 'combo' && <Badge variant="blue">Combo</Badge>}
                    {(p.modificadores?.length ?? 0) > 0 && (
                        <span
                            className="inline-flex items-center gap-0.5 text-xs text-warm-500"
                            title={(p.modificadores ?? []).map((m) => m.nombre).join(', ')}
                        >
                            <SlidersHorizontal className="h-3 w-3" />
                            {p.modificadores?.length}
                        </span>
                    )}
                    {horarioDe(p) && (
                        <span className="inline-flex items-center gap-0.5 text-xs text-warm-500">
                            <CalendarClock className="h-3 w-3" />
                            {horarioDe(p)}
                        </span>
                    )}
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
            render: (p: Fila) => {
                const otros = preciosDe(p);
                return (
                    <div className="whitespace-nowrap">
                        <p>S/ {p.precio}</p>
                        {otros && <p className="text-xs text-warm-500">{otros}</p>}
                    </div>
                );
            },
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
            width: '190px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Fila) => (
                <>
                    {puede('producto.edit') && p.tipo === 'combo' && (
                        <button
                            aria-label="Platos del combo"
                            title="Platos del combo"
                            onClick={() => setCombo(p)}
                            className={claseAccion('codigo')}
                        >
                            <Layers className="h-4 w-4" />
                        </button>
                    )}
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

    const columnasModificadores = [
        {
            key: 'nombre',
            label: 'Grupo',
            render: (g: GrupoModificador) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <SlidersHorizontal className="h-4 w-4 text-primary-600" />
                    {g.nombre}
                </span>
            ),
        },
        {
            key: 'regla',
            label: 'Se elige',
            render: (g: GrupoModificador) => (
                <span className="whitespace-nowrap">
                    {g.maximo === 1 ? '1' : `${g.minimo} a ${g.maximo}`}{' '}
                    {g.obligatorio ? <Badge variant="amber">Obligatorio</Badge> : null}
                </span>
            ),
        },
        {
            key: 'opciones',
            label: 'Opciones',
            render: (g: GrupoModificador) => (
                <span className="text-sm text-warm-700">
                    {(g.opciones ?? [])
                        .filter((o) => o.activo)
                        .map((o) => (Number(o.precio) > 0 ? `${o.nombre} (+S/ ${o.precio})` : o.nombre))
                        .join(', ')}
                </span>
            ),
        },
        {
            key: 'productos_count',
            label: 'Productos',
            align: 'right',
            render: (g: GrupoModificador) => g.productos_count ?? 0,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (g: GrupoModificador) => (
                <>
                    {puede('modificador.edit') && (
                        <button
                            aria-label="Editar"
                            onClick={() => setGrupoModal({ abierto: true, grupo: g })}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('modificador.delete') && (
                        <button
                            aria-label="Eliminar"
                            onClick={() => pedirEliminar('modificador', g.id, g.nombre)}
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
                        ...(puede('modificador.list')
                            ? [{ key: 'modificadores', label: 'Modificadores', icon: SlidersHorizontal }]
                            : []),
                    ]}
                    value={tab}
                    onChange={setTab}
                    extra={
                        tab === 'productos'
                            ? categorias.length > 0 &&
                              puede('producto.create') && (
                                  <CreateButton onClick={() => abrirProducto(null)}>Nuevo producto</CreateButton>
                              )
                            : tab === 'categorias'
                              ? puede('categoria.create') && (
                                    <CreateButton onClick={() => abrirCategoria(null)}>Nueva categoría</CreateButton>
                                )
                              : puede('modificador.create') && (
                                    <CreateButton onClick={() => setGrupoModal({ abierto: true, grupo: null })}>
                                        Nuevo grupo
                                    </CreateButton>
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
            ) : tab === 'categorias' ? (
                <ConResumen key="categorias" cifras={cifrasDe.categorias(categorias)}>
                    <DataTable
                        columns={columnasCategorias}
                        rows={categorias}
                        searchPlaceholder="Buscar categorías..."
                    />
                </ConResumen>
            ) : (
                <ConResumen key="modificadores" cifras={cifrasDe.modificadores(modificadores)}>
                    <DataTable
                        columns={columnasModificadores}
                        rows={modificadores}
                        searchPlaceholder="Buscar grupos..."
                        emptyMessage="Crea grupos como Término de la carne o Adicionales y asígnalos a tus productos"
                    />
                </ConResumen>
            )}

            <Modal
                open={productoModal.abierto}
                onClose={() => setProductoModal({ abierto: false, producto: null })}
                title={productoModal.producto ? 'Editar producto' : 'Nuevo producto'}
                size="2xl"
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
                    <PestanasModal
                        items={[
                            { key: 'datos', label: 'Datos', icon: UtensilsCrossed },
                            {
                                key: 'precios',
                                label: 'Precios',
                                icon: CircleDollarSign,
                                badge: CANALES.filter((c) => productoForm.data.precios[c.key].trim()).length || null,
                            },
                            {
                                key: 'modificadores',
                                label: 'Modificadores',
                                icon: SlidersHorizontal,
                                badge: productoForm.data.modificadores.length || null,
                            },
                            { key: 'horario', label: 'Horario', icon: CalendarClock },
                        ]}
                        value={pestana}
                        onChange={setPestana}
                    />
                    {pestana === 'modificadores' && (
                        <div className="space-y-2">
                            <SearchSelect
                                label="Grupos que se eligen al pedirlo"
                                icon={null}
                                multiple
                                value={productoForm.data.modificadores}
                                onChange={(ids: number[]) => productoForm.setData('modificadores', ids.map(Number))}
                                placeholder="Elige grupos de modificadores"
                                error={productoForm.errors.modificadores}
                                options={modificadores.map((g) => ({
                                    value: g.id,
                                    label: g.nombre,
                                    detalle: g.obligatorio ? 'Obligatorio' : `Hasta ${g.maximo}`,
                                }))}
                            />
                            {modificadores.length === 0 && (
                                <p className="text-sm text-warm-500">
                                    Aún no hay grupos: créalos en la pestaña Modificadores.
                                </p>
                            )}
                        </div>
                    )}
                    {pestana === 'precios' && (
                        <div className="grid gap-3 sm:grid-cols-3">
                            <p className="text-sm text-warm-600 sm:col-span-3">
                                Salón: S/ {productoForm.data.precio || '0.00'}. Vacío = mismo precio que en el salón.
                            </p>
                            {CANALES.map((c) => (
                                <Input
                                    key={c.key}
                                    label={`${c.label} (S/)`}
                                    icon={Banknote}
                                    inputMode="decimal"
                                    opcional
                                    placeholder={productoForm.data.precio || '0.00'}
                                    value={productoForm.data.precios[c.key]}
                                    onChange={(e) =>
                                        productoForm.setData('precios', {
                                            ...productoForm.data.precios,
                                            [c.key]: e.target.value,
                                        })
                                    }
                                    error={(productoForm.errors as Record<string, string>)[`precios.${c.key}`]}
                                />
                            ))}
                        </div>
                    )}
                    {pestana === 'horario' && (
                        <div className="grid gap-3 sm:grid-cols-2">
                            <div className="sm:col-span-2">
                                <p className="mb-1.5 text-sm font-medium text-gray-700">
                                    Días que se vende (ninguno marcado = todos)
                                </p>
                                <div className="flex flex-wrap gap-1.5">
                                    {DIAS.map((nombre, i) => {
                                        const n = i + 1;
                                        const dias = productoForm.data.dias;
                                        const on = dias.includes(n);
                                        return (
                                            <button
                                                key={nombre}
                                                type="button"
                                                onClick={() =>
                                                    productoForm.setData(
                                                        'dias',
                                                        on ? dias.filter((x) => x !== n) : [...dias, n],
                                                    )
                                                }
                                                className={cn(
                                                    'cursor-pointer rounded-lg border px-3 py-1.5 text-sm font-semibold transition',
                                                    on
                                                        ? 'border-primary-600 bg-primary-50 text-primary-700'
                                                        : 'border-slate-200 bg-white text-slate-600',
                                                )}
                                            >
                                                {nombre}
                                            </button>
                                        );
                                    })}
                                </div>
                                {productoForm.errors.dias && (
                                    <p className="mt-1 text-sm text-red-600">{productoForm.errors.dias}</p>
                                )}
                            </div>
                            <Input
                                label="Desde la hora"
                                type="time"
                                opcional
                                value={productoForm.data.hora_desde}
                                onChange={(e) => productoForm.setData('hora_desde', e.target.value)}
                                error={productoForm.errors.hora_desde}
                            />
                            <Input
                                label="Hasta la hora"
                                type="time"
                                opcional
                                value={productoForm.data.hora_hasta}
                                onChange={(e) => productoForm.setData('hora_hasta', e.target.value)}
                                error={productoForm.errors.hora_hasta}
                            />
                        </div>
                    )}
                    <div className={cn('space-y-3', pestana !== 'datos' && 'hidden')}>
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
                            <SearchSelect
                                label="Categoría"
                                value={productoForm.data.categoria_id}
                                onChange={(id: string | number) =>
                                    productoForm.setData('categoria_id', String(id ?? ''))
                                }
                                placeholder="Elige una categoría"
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
                        <div className="grid gap-3 sm:grid-cols-2">
                            <Select
                                label="Tipo"
                                icon={null}
                                value={productoForm.data.tipo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    productoForm.setData('tipo', e.target.value as Producto['tipo'])
                                }
                                error={productoForm.errors.tipo}
                                options={[
                                    { value: 'simple', label: 'Plato o bebida' },
                                    { value: 'combo', label: 'Combo o menú del día (lleva otros platos)' },
                                ]}
                            />
                            <SearchSelect
                                label="Estación donde se prepara"
                                value={productoForm.data.estacion_id}
                                onChange={(id: string | number) =>
                                    productoForm.setData('estacion_id', String(id ?? ''))
                                }
                                placeholder="Ninguna (no va a cocina)"
                                error={productoForm.errors.estacion_id}
                                options={[
                                    { value: '', label: 'Ninguna (no va a cocina)' },
                                    ...estaciones
                                        .filter((e) => e.activo || String(e.id) === productoForm.data.estacion_id)
                                        .map((e) => ({ value: String(e.id), label: e.nombre })),
                                ]}
                            />
                        </div>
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
                    </div>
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
                title={
                    eliminar?.tipo === 'categoria'
                        ? 'Eliminar categoría'
                        : eliminar?.tipo === 'modificador'
                          ? 'Eliminar grupo de modificadores'
                          : 'Eliminar producto'
                }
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
            <ComboModal combo={combo} productos={productos} onClose={() => setCombo(null)} />
            <ModificadorModal
                abierto={grupoModal.abierto}
                grupo={grupoModal.grupo}
                sucursalId={sucursal.id}
                insumos={insumos}
                onClose={() => setGrupoModal({ abierto: false, grupo: null })}
            />
        </AppLayout>
    );
}

import { Head, router, useForm } from '@inertiajs/react';
import { Pencil, Plus, Search, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, Input, Modal, Select, Table, TBody, TD, TH, THead, TR, TableEmpty } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Producto {
    id: number;
    categoria_id: number;
    estacion_id: number | null;
    nombre: string;
    descripcion: string | null;
    precio: string;
    activo: boolean;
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

interface Props {
    productos: Producto[];
    categorias: Categoria[];
    estaciones: Estacion[];
}

const opciones = { preserveScroll: true, preserveState: true };
const categoriaVacia = { nombre: '', orden: 0, activo: true };

export default function Index({ productos, categorias, estaciones }: Props) {
    const puede = usePermisos();
    const [categoriaId, setCategoriaId] = useState<number | null>(null);
    const [buscar, setBuscar] = useState('');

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

    const productoForm = useForm({
        categoria_id: '',
        estacion_id: '',
        nombre: '',
        descripcion: '',
        precio: '',
        activo: true,
    });
    const categoriaForm = useForm(categoriaVacia);

    const categoria = categorias.find((c) => c.id === categoriaId) ?? null;
    const nombreCategoria = new Map(categorias.map((c) => [c.id, c.nombre]));
    const nombreEstacion = new Map(estaciones.map((e) => [e.id, e.nombre]));
    const texto = buscar.trim().toLowerCase();
    const visibles = productos.filter(
        (p) =>
            (categoriaId === null || p.categoria_id === categoriaId) &&
            (texto === '' || p.nombre.toLowerCase().includes(texto)),
    );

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
                      categoria_id: String(categoriaId ?? categorias[0]?.id ?? ''),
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
        else productoForm.post('/productos', cerrar);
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
        if (editando) {
            categoriaForm.put(`/categorias/${editando.id}`, cerrar);
            return;
        }
        categoriaForm.post('/categorias', {
            ...cerrar,
            onSuccess: (page) => {
                const nuevas = (page.props as unknown as Props).categorias;
                setCategoriaId(Math.max(...nuevas.map((c) => c.id)));
                cerrar.onSuccess();
            },
        });
    }

    function confirmarEliminar() {
        if (!eliminar) return;
        const url = eliminar.tipo === 'categoria' ? `/categorias/${eliminar.id}` : `/productos/${eliminar.id}`;
        router.delete(url, {
            ...opciones,
            onSuccess: () => {
                if (eliminar.tipo === 'categoria') setCategoriaId(null);
                setEliminar(null);
            },
            onError: (errores) => setErrorEliminar(errores.categoria ?? errores.producto ?? 'No se pudo eliminar.'),
        });
    }

    return (
        <AppLayout title="Productos">
            <Head title="Productos" />
            <PageHeader
                title="Productos"
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {puede('categoria.create') && (
                            <Button variant="secondary" onClick={() => abrirCategoria(null)}>
                                <Plus className="h-4 w-4" /> Categoría
                            </Button>
                        )}
                        {categorias.length > 0 && puede('producto.create') && (
                            <CreateButton onClick={() => abrirProducto(null)}>Nuevo producto</CreateButton>
                        )}
                    </div>
                }
            />

            {categorias.length === 0 ? (
                <div className="rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center">
                    <p className="font-medium text-warm-900">Aún no hay categorías</p>
                    <p className="mt-1 text-sm text-warm-500">
                        Primero crea las secciones de tu carta: Entradas, Fondos, Bebidas, Postres…
                    </p>
                    {puede('categoria.create') && (
                        <Button className="mt-4" onClick={() => abrirCategoria(null)}>
                            Crear la primera categoría
                        </Button>
                    )}
                </div>
            ) : (
                <>
                    <div className="mb-3 flex flex-wrap items-center gap-2">
                        <Chip activo={categoriaId === null} onClick={() => setCategoriaId(null)}>
                            Todas <span className="ml-1.5 opacity-75">{productos.length}</span>
                        </Chip>
                        {categorias.map((c) => (
                            <Chip
                                key={c.id}
                                activo={c.id === categoriaId}
                                apagado={!c.activo}
                                onClick={() => setCategoriaId(c.id)}
                            >
                                {c.nombre} <span className="ml-1.5 opacity-75">{c.productos_count ?? 0}</span>
                            </Chip>
                        ))}
                        {categoria && (
                            <div className="ml-auto flex items-center gap-1">
                                {puede('categoria.edit') && (
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => abrirCategoria(categoria)}
                                        aria-label="Editar categoría"
                                    >
                                        <Pencil className="h-4 w-4" />
                                    </Button>
                                )}
                                {puede('categoria.delete') && (
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => {
                                            setErrorEliminar(null);
                                            setEliminar({
                                                tipo: 'categoria',
                                                id: categoria.id,
                                                nombre: categoria.nombre,
                                            });
                                        }}
                                        aria-label="Eliminar categoría"
                                    >
                                        <Trash2 className="h-4 w-4 text-red-600" />
                                    </Button>
                                )}
                            </div>
                        )}
                    </div>

                    <div className="mb-3 max-w-xs">
                        <Input
                            icon={Search}
                            placeholder="Buscar producto"
                            value={buscar}
                            onChange={(e) => setBuscar(e.target.value)}
                        />
                    </div>

                    <div className="rounded-xl border border-slate-200 bg-white shadow-sm">
                        <Table>
                            <THead>
                                <tr>
                                    <TH>Producto</TH>
                                    <TH>Categoría</TH>
                                    <TH>Estación</TH>
                                    <TH className="text-right">Precio</TH>
                                    <TH>Estado</TH>
                                    <TH className="w-24" />
                                </tr>
                            </THead>
                            <TBody>
                                {visibles.length === 0 && <TableEmpty colSpan={6} message="No hay productos" />}
                                {visibles.map((p) => (
                                    <TR key={p.id}>
                                        <TD>
                                            <p className="font-medium text-warm-900">{p.nombre}</p>
                                            {p.descripcion && (
                                                <p className="max-w-md truncate text-xs text-warm-500">
                                                    {p.descripcion}
                                                </p>
                                            )}
                                        </TD>
                                        <TD>{nombreCategoria.get(p.categoria_id)}</TD>
                                        <TD>
                                            {p.estacion_id ? (
                                                nombreEstacion.get(p.estacion_id)
                                            ) : (
                                                <span className="text-warm-500">No va a cocina</span>
                                            )}
                                        </TD>
                                        <TD className="text-right font-medium tabular-nums">S/ {p.precio}</TD>
                                        <TD>
                                            <Badge variant={p.activo ? 'green' : 'gray'}>
                                                {p.activo ? 'Activo' : 'Inactivo'}
                                            </Badge>
                                        </TD>
                                        <TD>
                                            <div className="flex justify-end gap-1">
                                                {puede('producto.edit') && (
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() => abrirProducto(p)}
                                                        aria-label="Editar"
                                                    >
                                                        <Pencil className="h-4 w-4" />
                                                    </Button>
                                                )}
                                                {puede('producto.delete') && (
                                                    <Button
                                                        variant="ghost"
                                                        size="sm"
                                                        onClick={() => {
                                                            setErrorEliminar(null);
                                                            setEliminar({
                                                                tipo: 'producto',
                                                                id: p.id,
                                                                nombre: p.nombre,
                                                            });
                                                        }}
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
                </>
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
                        <label htmlFor="descripcion" className="mb-1 block text-sm font-medium text-gray-700">
                            Descripción
                        </label>
                        <textarea
                            id="descripcion"
                            rows={2}
                            value={productoForm.data.descripcion}
                            onChange={(e) => productoForm.setData('descripcion', e.target.value)}
                            className="block w-full rounded-md border-0 px-3 py-2 text-sm text-gray-900 shadow-sm ring-1 ring-gray-300 ring-inset focus:ring-2 focus:ring-primary-600 focus:ring-inset"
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
                            className="h-4 w-4 rounded border-gray-300"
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
                        placeholder="Entradas, Fondos, Bebidas…"
                        value={categoriaForm.data.nombre}
                        onChange={(e) => categoriaForm.setData('nombre', e.target.value)}
                        error={categoriaForm.errors.nombre}
                        autoFocus
                    />
                    <Input
                        label="Orden en la carta"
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
                            className="h-4 w-4 rounded border-gray-300"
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
        </AppLayout>
    );
}

function Chip({
    activo,
    apagado,
    onClick,
    children,
}: {
    activo: boolean;
    apagado?: boolean;
    onClick: () => void;
    children: ReactNode;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            className={cn(
                'cursor-pointer rounded-full border px-4 py-1.5 text-sm font-medium transition',
                activo
                    ? 'border-primary-600 bg-primary-600 text-white'
                    : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                apagado && 'opacity-60',
            )}
        >
            {children}
        </button>
    );
}

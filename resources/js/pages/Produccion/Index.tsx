import { Head, router, useForm } from '@inertiajs/react';
import { BookOpen, CookingPot, Eye, Factory, Pencil, Plus, Scale, Soup, Trash2, TriangleAlert } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Tabs } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
    costo: string;
    perecible: boolean;
}

interface Ingrediente {
    id: number;
    insumo_id: number;
    cantidad: string;
    insumo?: Insumo | null;
}

interface Preparado {
    id: number;
    insumo_id: number;
    rendimiento: string;
    nota: string | null;
    insumo?: Insumo | null;
    ingredientes?: Ingrediente[] | null;
}

interface Gastado {
    id: number;
    insumo_id: number;
    cantidad: string;
    costo: string;
    subtotal: string;
    insumo?: Insumo | null;
}

interface Produccion {
    id: number;
    insumo_id: number;
    rendimiento: string;
    cantidad: string;
    merma: string;
    producido: string;
    costo_total: string;
    costo_unitario: string;
    vence_en: string | null;
    codigo: string | null;
    nota: string | null;
    created_at: string;
    insumo?: Insumo | null;
    user?: { name: string } | null;
    insumos?: Gastado[] | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    producciones: Produccion[];
    preparados: Preparado[];
    insumos: Insumo[];
    existencias: Record<string, string>;
    hoy: string;
}

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const dia = (s: string) => new Date(`${s}T00:00:00`).toLocaleDateString('es-PE', { day: '2-digit', month: '2-digit' });

/** Lo que cuesta una unidad del preparado según su receta y el costo actual de sus ingredientes. */
const costoTeorico = (p: Preparado) =>
    (p.ingredientes ?? []).reduce((s, i) => s + Number(i.cantidad) * Number(i.insumo?.costo ?? 0), 0) /
    (Number(p.rendimiento) || 1);

export default function ProduccionIndex({
    sucursal,
    sucursales,
    producciones,
    preparados,
    insumos,
    existencias,
    hoy,
}: Props) {
    const puede = usePermisos();
    const [vista, setVista] = useState<'producciones' | 'preparados'>('producciones');
    const [produciendo, setProduciendo] = useState(false);
    const [viendo, setViendo] = useState<Produccion | null>(null);
    const [editando, setEditando] = useState<Preparado | 'nuevo' | null>(null);
    const [borrando, setBorrando] = useState<Preparado | null>(null);
    const [procesando, setProcesando] = useState(false);

    const total = producciones.length;
    const cifrasProducciones = {
        tarjetas: [
            { label: 'Producciones', valor: total, icono: Factory, tono: 'modulo', todas: true },
            {
                label: 'Costo producido',
                valor: soles(producciones.reduce((s, p) => s + Number(p.costo_total), 0)),
                icono: CookingPot,
                tono: 'neutro',
            },
            {
                label: 'Con merma',
                valor: producciones.filter((p) => Number(p.merma) > 0).length,
                icono: TriangleAlert,
                tono: 'rojo',
                filtro: (p: Produccion) => Number(p.merma) > 0,
            },
        ],
    };
    const cifrasPreparados = {
        tarjetas: [{ label: 'Preparados', valor: preparados.length, icono: BookOpen, tono: 'modulo', todas: true }],
    };

    const columnasProducciones = [
        {
            key: 'id',
            label: 'Producción',
            getSearchValue: (p: Produccion) => `#${p.id} ${p.insumo?.nombre ?? ''} ${p.codigo ?? ''}`,
            render: (p: Produccion) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Soup className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{p.insumo?.nombre}</p>
                        <p className="text-xs text-warm-500">
                            #{p.id}
                            {p.codigo && ` · ${p.codigo}`}
                        </p>
                    </div>
                </div>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (p: Produccion) => <span className="whitespace-nowrap">{fecha(p.created_at)}</span>,
        },
        {
            key: 'producido',
            label: 'Producido',
            align: 'right',
            getSortValue: (p: Produccion) => Number(p.producido),
            render: (p: Produccion) => (
                <span className="whitespace-nowrap font-semibold">
                    {cantidadTexto(p.producido)} {p.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'merma',
            label: 'Merma',
            align: 'right',
            getSortValue: (p: Produccion) => Number(p.merma),
            render: (p: Produccion) =>
                Number(p.merma) > 0 ? (
                    <span className="whitespace-nowrap text-red-600">
                        {cantidadTexto(p.merma)} {p.insumo?.unidad}
                    </span>
                ) : (
                    <span className="text-warm-400">—</span>
                ),
        },
        {
            key: 'costo_unitario',
            label: 'Costo unit.',
            align: 'right',
            getSortValue: (p: Produccion) => Number(p.costo_unitario),
            render: (p: Produccion) => (
                <span className="whitespace-nowrap">
                    S/ {Number(p.costo_unitario).toFixed(4)} / {p.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'costo_total',
            label: 'Costo total',
            align: 'right',
            getSortValue: (p: Produccion) => Number(p.costo_total),
            render: (p: Produccion) => <span className="whitespace-nowrap">{soles(p.costo_total)}</span>,
        },
        {
            key: 'vence_en',
            label: 'Vence',
            render: (p: Produccion) => <span className="whitespace-nowrap">{p.vence_en ? dia(p.vence_en) : '—'}</span>,
        },
        {
            key: 'user',
            label: 'Produjo',
            getSearchValue: (p: Produccion) => p.user?.name ?? '',
            render: (p: Produccion) => <span className="whitespace-nowrap">{p.user?.name ?? '—'}</span>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Produccion) => (
                <button aria-label="Ver" title="Ver" onClick={() => setViendo(p)} className={claseAccion('ver')}>
                    <Eye className="h-4 w-4" />
                </button>
            ),
        },
    ];

    const columnasPreparados = [
        {
            key: 'insumo',
            label: 'Preparado',
            getSearchValue: (p: Preparado) => p.insumo?.nombre ?? '',
            render: (p: Preparado) => (
                <span className="inline-flex items-center gap-2 font-medium whitespace-nowrap text-warm-900">
                    <BookOpen className="h-4 w-4 shrink-0 text-primary-600" />
                    {p.insumo?.nombre}
                </span>
            ),
        },
        {
            key: 'rendimiento',
            label: 'Una tanda rinde',
            align: 'right',
            render: (p: Preparado) => (
                <span className="whitespace-nowrap">
                    {cantidadTexto(p.rendimiento)} {p.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'ingredientes',
            label: 'Ingredientes',
            getSearchValue: (p: Preparado) => (p.ingredientes ?? []).map((i) => i.insumo?.nombre).join(', '),
            render: (p: Preparado) => {
                const nombres = (p.ingredientes ?? []).map((i) => i.insumo?.nombre).join(', ');
                return (
                    <span className="block max-w-72 truncate" title={nombres}>
                        {nombres}
                    </span>
                );
            },
        },
        {
            key: 'teorico',
            label: 'Costo receta',
            align: 'right',
            getSortValue: costoTeorico,
            render: (p: Preparado) => (
                <span className="whitespace-nowrap">
                    S/ {costoTeorico(p).toFixed(4)} / {p.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'costo',
            label: 'Último costo',
            align: 'right',
            getSortValue: (p: Preparado) => Number(p.insumo?.costo ?? 0),
            render: (p: Preparado) => (
                <span className="whitespace-nowrap font-semibold">S/ {Number(p.insumo?.costo ?? 0).toFixed(4)}</span>
            ),
        },
        {
            key: 'stock',
            label: 'Stock aquí',
            align: 'right',
            render: (p: Preparado) => (
                <span className="whitespace-nowrap">
                    {cantidadTexto(existencias[p.insumo_id] ?? 0)} {p.insumo?.unidad}
                </span>
            ),
        },
        ...(puede('produccion.edit')
            ? [
                  {
                      type: 'actions',
                      width: '100px',
                      key: 'actions',
                      label: 'Acciones',
                      actions: (p: Preparado) => (
                          <>
                              <button
                                  aria-label="Editar"
                                  title="Editar"
                                  onClick={() => setEditando(p)}
                                  className={claseAccion('editar')}
                              >
                                  <Pencil className="h-4 w-4" />
                              </button>
                              <button
                                  aria-label="Eliminar"
                                  title="Eliminar"
                                  onClick={() => setBorrando(p)}
                                  className={claseAccion('eliminar')}
                              >
                                  <Trash2 className="h-4 w-4" />
                              </button>
                          </>
                      ),
                  },
              ]
            : []),
    ];

    function eliminar() {
        if (!borrando) return;
        router.delete(`/preparados/${borrando.id}`, {
            preserveScroll: true,
            onStart: () => setProcesando(true),
            onFinish: () => setProcesando(false),
            onSuccess: () => setBorrando(null),
        });
    }

    return (
        <AppLayout title="Producción">
            <Head title="Producción" />
            <PageHeader
                title={`Producción · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/produccion`)}
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'producciones', label: 'Producciones', icon: Factory },
                        { key: 'preparados', label: 'Preparados', icon: BookOpen, badge: preparados.length },
                    ]}
                    value={vista}
                    onChange={setVista}
                    extra={
                        vista === 'producciones'
                            ? puede('produccion.create') &&
                              preparados.length > 0 && (
                                  <CreateButton onClick={() => setProduciendo(true)}>Nueva producción</CreateButton>
                              )
                            : puede('produccion.edit') && (
                                  <CreateButton onClick={() => setEditando('nuevo')}>Nuevo preparado</CreateButton>
                              )
                    }
                />
            </div>

            {vista === 'producciones' ? (
                <ConResumen key="producciones" cifras={cifrasProducciones}>
                    <DataTable
                        columns={columnasProducciones}
                        rows={producciones}
                        searchPlaceholder="Buscar producciones..."
                        onRowClick={(p: Produccion) => setViendo(p)}
                        emptyMessage={
                            preparados.length === 0 ? 'Primero registra la receta de un preparado' : undefined
                        }
                    />
                </ConResumen>
            ) : (
                <ConResumen key="preparados" cifras={cifrasPreparados}>
                    <DataTable
                        columns={columnasPreparados}
                        rows={preparados}
                        searchPlaceholder="Buscar preparados..."
                    />
                </ConResumen>
            )}

            {produciendo && (
                <NuevaProduccion
                    sucursalId={sucursal.id}
                    preparados={preparados}
                    existencias={existencias}
                    hoy={hoy}
                    onClose={() => setProduciendo(false)}
                />
            )}
            {editando && (
                <FormPreparado
                    preparado={editando === 'nuevo' ? null : editando}
                    preparados={preparados}
                    insumos={insumos}
                    onClose={() => setEditando(null)}
                />
            )}
            {viendo && <DetalleProduccion produccion={viendo} onClose={() => setViendo(null)} />}

            <Modal
                open={borrando !== null}
                onClose={() => setBorrando(null)}
                title="Eliminar receta"
                size="sm"
                mensaje={`Se quita la receta de ${borrando?.insumo?.nombre ?? ''}. El insumo y lo ya producido quedan.`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setBorrando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" loading={procesando} onClick={eliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

function NuevaProduccion({
    sucursalId,
    preparados,
    existencias,
    hoy,
    onClose,
}: {
    sucursalId: number;
    preparados: Preparado[];
    existencias: Record<string, string>;
    hoy: string;
    onClose: () => void;
}) {
    const form = useForm({ preparado_id: 0, cantidad: '', merma: '', vence_en: '', codigo: '', nota: '' });
    const preparado = preparados.find((p) => p.id === form.data.preparado_id);
    const cantidad = Number(form.data.cantidad) || 0;
    const factor = preparado ? cantidad / (Number(preparado.rendimiento) || 1) : 0;
    const gasto = (preparado?.ingredientes ?? []).map((i) => {
        const necesita = Number(i.cantidad) * factor;
        const hay = Number(existencias[i.insumo_id] ?? 0);
        return { ...i, necesita, hay, falta: necesita > hay + 1e-9 };
    });
    const costo = gasto.reduce((s, i) => s + i.necesita * Number(i.insumo?.costo ?? 0), 0);
    const producido = cantidad - (Number(form.data.merma) || 0);

    function producir(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            preparado_id: d.preparado_id,
            cantidad: d.cantidad || '0',
            merma: d.merma || null,
            vence_en: d.vence_en || null,
            codigo: d.codigo || null,
            nota: d.nota || null,
        }));
        form.post(`/sucursales/${sucursalId}/produccion`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title="Nueva producción"
            size="lg"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-produccion" loading={form.processing}>
                        <CookingPot className="h-4 w-4" />
                        Producir
                    </Button>
                </>
            }
        >
            <form id="form-produccion" onSubmit={producir} className="space-y-4">
                <div className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <SearchSelect
                            label="Preparado"
                            value={form.data.preparado_id || ''}
                            onChange={(id: number) => form.setData('preparado_id', Number(id) || 0)}
                            placeholder="Busca un preparado…"
                            error={form.errors.preparado_id}
                            options={preparados.map((p) => ({
                                value: p.id,
                                label: p.insumo?.nombre ?? `Preparado ${p.id}`,
                                detalle: `Una tanda rinde ${cantidadTexto(p.rendimiento)} ${p.insumo?.unidad ?? ''}`,
                            }))}
                        />
                    </div>
                    <Input
                        label={`Cantidad a producir${preparado ? ` (${preparado.insumo?.unidad})` : ''}`}
                        type="number"
                        step="0.001"
                        min="0"
                        icon={Scale}
                        value={form.data.cantidad}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('cantidad', e.target.value)}
                        error={form.errors.cantidad}
                    />
                    <Input
                        label="Merma"
                        type="number"
                        step="0.001"
                        min="0"
                        opcional
                        icon={null}
                        value={form.data.merma}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('merma', e.target.value)}
                        error={form.errors.merma}
                    />
                    <Input
                        label="Vence"
                        type="date"
                        min={hoy}
                        opcional={!preparado?.insumo?.perecible}
                        icon={null}
                        value={form.data.vence_en}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('vence_en', e.target.value)}
                        error={form.errors.vence_en}
                    />
                    <Input
                        label="Lote"
                        opcional
                        maxLength={40}
                        icon={null}
                        value={form.data.codigo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('codigo', e.target.value)}
                        error={form.errors.codigo}
                    />
                </div>

                {preparado && cantidad > 0 && (
                    <div className="rounded-xl border border-slate-200 p-3">
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="text-left text-xs text-warm-500">
                                    <th className="pb-1 font-semibold">Se gasta</th>
                                    <th className="pb-1 text-right font-semibold">Necesita</th>
                                    <th className="pb-1 text-right font-semibold">Hay</th>
                                </tr>
                            </thead>
                            <tbody>
                                {gasto.map((i) => (
                                    <tr key={i.id} className={cn(i.falta && 'text-red-600')}>
                                        <td className="py-0.5">{i.insumo?.nombre}</td>
                                        <td className="py-0.5 text-right whitespace-nowrap">
                                            {cantidadTexto(i.necesita)} {i.insumo?.unidad}
                                        </td>
                                        <td className="py-0.5 text-right whitespace-nowrap">
                                            {cantidadTexto(i.hay)} {i.insumo?.unidad}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                        <p className="mt-2 border-t border-slate-100 pt-2 text-sm text-warm-600">
                            Costo aprox.: <strong>{soles(costo)}</strong>
                            {producido > 0 && (
                                <>
                                    {' '}
                                    · S/ {(costo / producido).toFixed(4)} por {preparado.insumo?.unidad}
                                </>
                            )}
                        </p>
                    </div>
                )}

                <Input
                    label="Nota"
                    opcional
                    maxLength={255}
                    value={form.data.nota}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                    error={form.errors.nota}
                />
            </form>
        </Modal>
    );
}

interface LineaReceta {
    insumo_id: number;
    cantidad: string;
}

function FormPreparado({
    preparado,
    preparados,
    insumos,
    onClose,
}: {
    preparado: Preparado | null;
    preparados: Preparado[];
    insumos: Insumo[];
    onClose: () => void;
}) {
    const form = useForm({
        insumo_id: preparado?.insumo_id ?? 0,
        rendimiento: preparado ? String(Number(preparado.rendimiento)) : '',
        nota: preparado?.nota ?? '',
        ingredientes: (preparado?.ingredientes ?? []).map((i) => ({
            insumo_id: i.insumo_id,
            cantidad: String(Number(i.cantidad)),
        })) as LineaReceta[],
    });
    const errores = form.errors as Record<string, string>;
    const yaPreparados = new Set(preparados.map((p) => p.insumo_id));
    const producido = insumos.find((i) => i.id === form.data.insumo_id);
    const usados = new Set(form.data.ingredientes.map((l) => l.insumo_id));
    const lineas = form.data.ingredientes.length ? form.data.ingredientes : [{ insumo_id: 0, cantidad: '' }];

    function cambiar(n: number, cambios: Partial<LineaReceta>) {
        form.setData(
            'ingredientes',
            lineas.map((l, j) => (j === n ? { ...l, ...cambios } : l)),
        );
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            insumo_id: d.insumo_id,
            rendimiento: d.rendimiento || '0',
            nota: d.nota || null,
            ingredientes: d.ingredientes
                .filter((l) => l.insumo_id > 0)
                .map((l) => ({ insumo_id: l.insumo_id, cantidad: l.cantidad || '0' })),
        }));
        const opciones = { preserveScroll: true, onSuccess: onClose };
        if (preparado) form.put(`/preparados/${preparado.id}`, opciones);
        else form.post('/preparados', opciones);
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={preparado ? `Receta de ${preparado.insumo?.nombre ?? ''}` : 'Nuevo preparado'}
            size="lg"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-preparado" loading={form.processing}>
                        Guardar
                    </Button>
                </>
            }
        >
            <form id="form-preparado" onSubmit={guardar} className="space-y-4">
                <div className="grid grid-cols-[1fr_11rem] gap-3">
                    <SearchSelect
                        label="Insumo que se produce"
                        value={form.data.insumo_id || ''}
                        onChange={(id: number) => form.setData('insumo_id', Number(id) || 0)}
                        placeholder="Salsa, masa, porción…"
                        disabled={preparado !== null}
                        error={errores.insumo_id}
                        options={insumos
                            .filter((i) => i.id === form.data.insumo_id || !yaPreparados.has(i.id))
                            .map((i) => ({ value: i.id, label: i.nombre, detalle: i.unidad }))}
                    />
                    <Input
                        label={`Una tanda rinde${producido ? ` (${producido.unidad})` : ''}`}
                        type="number"
                        step="0.001"
                        min="0"
                        icon={null}
                        value={form.data.rendimiento}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('rendimiento', e.target.value)}
                        error={errores.rendimiento}
                    />
                </div>

                {errores.ingredientes && <Alert variant="error">{errores.ingredientes}</Alert>}

                <div className="space-y-2">
                    {lineas.map((l, n) => {
                        const insumo = insumos.find((i) => i.id === l.insumo_id);
                        return (
                            <div key={n} className="grid grid-cols-[1fr_9rem_auto] items-start gap-2">
                                <SearchSelect
                                    label={n === 0 ? 'Ingrediente' : undefined}
                                    value={l.insumo_id || ''}
                                    onChange={(id: number) => cambiar(n, { insumo_id: Number(id) || 0 })}
                                    placeholder="Busca un insumo…"
                                    error={errores[`ingredientes.${n}.insumo_id`]}
                                    options={insumos
                                        .filter(
                                            (i) =>
                                                i.id !== form.data.insumo_id &&
                                                (i.id === l.insumo_id || !usados.has(i.id)),
                                        )
                                        .map((i) => ({
                                            value: i.id,
                                            label: i.nombre,
                                            detalle: `S/ ${Number(i.costo).toFixed(2)} / ${i.unidad}`,
                                        }))}
                                />
                                <Input
                                    label={n === 0 ? `Cantidad${insumo ? ` (${insumo.unidad})` : ''}` : undefined}
                                    type="number"
                                    step="0.001"
                                    min="0"
                                    icon={null}
                                    aria-label="Cantidad"
                                    value={l.cantidad}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        cambiar(n, { cantidad: e.target.value })
                                    }
                                    error={errores[`ingredientes.${n}.cantidad`]}
                                />
                                <button
                                    type="button"
                                    aria-label="Quitar"
                                    onClick={() =>
                                        form.setData(
                                            'ingredientes',
                                            lineas.filter((_, j) => j !== n),
                                        )
                                    }
                                    className={cn(
                                        'flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600',
                                        n === 0 && 'mt-7',
                                    )}
                                >
                                    <Trash2 className="h-4 w-4" />
                                </button>
                            </div>
                        );
                    })}
                </div>

                <Button
                    type="button"
                    variant="secondary"
                    onClick={() => form.setData('ingredientes', [...lineas, { insumo_id: 0, cantidad: '' }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar ingrediente
                </Button>

                <Input
                    label="Nota"
                    opcional
                    maxLength={255}
                    placeholder="Sofreír primero, reposar 2 horas…"
                    value={form.data.nota}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                    error={errores.nota}
                />
            </form>
        </Modal>
    );
}

function DetalleProduccion({ produccion: p, onClose }: { produccion: Produccion; onClose: () => void }) {
    return (
        <Modal
            open
            onClose={onClose}
            title={`Producción #${p.id} · ${p.insumo?.nombre ?? ''}`}
            size="lg"
            footer={
                <Button variant="secondary" onClick={onClose}>
                    Cerrar
                </Button>
            }
        >
            <div className="space-y-4">
                <div className="flex flex-wrap items-center gap-2 text-sm">
                    <Badge variant="green">
                        {cantidadTexto(p.producido)} {p.insumo?.unidad} producidos
                    </Badge>
                    {Number(p.merma) > 0 && (
                        <Badge variant="red">
                            Merma {cantidadTexto(p.merma)} {p.insumo?.unidad}
                        </Badge>
                    )}
                    {p.codigo && <Badge variant="gray">Lote {p.codigo}</Badge>}
                    {p.vence_en && <Badge variant="amber">Vence {dia(p.vence_en)}</Badge>}
                    <span className="ml-auto text-warm-600">
                        {fecha(p.created_at)} · {p.user?.name ?? '—'}
                    </span>
                </div>
                {p.nota && <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-warm-700">“{p.nota}”</p>}

                <table className="w-full text-sm">
                    <thead>
                        <tr className="border-b border-slate-200 text-left text-xs text-warm-500">
                            <th className="py-2 font-semibold">Ingrediente</th>
                            <th className="py-2 pl-3 text-right font-semibold">Gastado</th>
                            <th className="py-2 pl-3 text-right font-semibold">Costo unit.</th>
                            <th className="py-2 pl-3 text-right font-semibold">Subtotal</th>
                        </tr>
                    </thead>
                    <tbody>
                        {(p.insumos ?? []).map((i) => (
                            <tr key={i.id} className="border-b border-slate-100">
                                <td className="py-2 font-medium text-warm-900">{i.insumo?.nombre}</td>
                                <td className="py-2 pl-3 text-right whitespace-nowrap">
                                    {cantidadTexto(i.cantidad)} {i.insumo?.unidad}
                                </td>
                                <td className="py-2 pl-3 text-right whitespace-nowrap">
                                    S/ {Number(i.costo).toFixed(4)}
                                </td>
                                <td className="py-2 pl-3 text-right whitespace-nowrap">{soles(i.subtotal)}</td>
                            </tr>
                        ))}
                    </tbody>
                    <tfoot>
                        <tr className="font-semibold text-warm-900">
                            <td className="py-2" colSpan={3}>
                                Total ({cantidadTexto(p.cantidad)} {p.insumo?.unidad} mandados a producir)
                            </td>
                            <td className="py-2 pl-3 text-right whitespace-nowrap">{soles(p.costo_total)}</td>
                        </tr>
                    </tfoot>
                </table>
                <Alert variant="info">
                    Costo de lo producido: S/ {Number(p.costo_unitario).toFixed(4)} por {p.insumo?.unidad}. Pasa a ser
                    el costo del insumo y lo usa el costo por plato.
                </Alert>
            </div>
        </Modal>
    );
}

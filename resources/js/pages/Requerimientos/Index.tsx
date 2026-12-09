import { Head, router, useForm } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import {
    Ban,
    CheckCheck,
    ClipboardCheck,
    ClipboardList,
    Eye,
    Flame,
    Hourglass,
    PackageCheck,
    Plus,
    ShieldCheck,
    Trash2,
    TriangleAlert,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { DOCS_COMPRA, METODOS } from '@/lib/compras';
import { CATEGORIAS_INSUMO, UNIDADES, cantidadTexto, estadoStock } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

type Estado = 'pendiente' | 'por_aprobar' | 'aprobado' | 'rechazado' | 'atendido';

interface Item {
    id: number;
    insumo_id: number | null;
    descripcion: string;
    unidad: string;
    cantidad: string;
    cantidad_aprobada: string | null;
    cantidad_recibida: string | null;
    costo: string;
    insumo?: { perecible: boolean; costo: string } | null;
}

interface Usuario {
    name: string;
}

interface Requerimiento {
    id: number;
    estado: Estado;
    prioridad: 'normal' | 'urgente';
    nota: string | null;
    total: string;
    motivo_rechazo: string | null;
    created_at: string;
    revisado_en: string | null;
    aprobado_en: string | null;
    rechazado_en: string | null;
    atendido_en: string | null;
    user?: Usuario | null;
    revisor?: Usuario | null;
    aprobador?: Usuario | null;
    rechazador?: Usuario | null;
    atendedor?: Usuario | null;
    items?: Item[] | null;
}

interface Insumo {
    id: number;
    nombre: string;
    categoria: string;
    unidad: string;
    costo: string;
    stock_minimo: string;
    cantidad: string;
    activo: boolean;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    requerimientos: Requerimiento[];
    insumos: Insumo[];
    umbral: string;
    unidades: string[];
    proveedores: { id: number; razon_social: string; num_doc: string | null }[];
    metodos: string[];
}

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'amber' | 'blue' | 'green' | 'red' }> = {
    pendiente: { label: 'Por revisar', variant: 'amber' },
    por_aprobar: { label: 'En gerencia', variant: 'blue' },
    aprobado: { label: 'Aprobado', variant: 'green' },
    rechazado: { label: 'Rechazado', variant: 'red' },
    atendido: { label: 'Atendido', variant: 'gray' },
};

const OTRO = -1;
const soles = (v: string | number) => `S/ ${Number(v || 0).toFixed(2)}`;
const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const pedida = (i: Item) => i.cantidad_aprobada ?? i.cantidad;

interface Linea {
    insumo_id: number;
    descripcion: string;
    unidad: string;
    cantidad: string;
    costo: string;
}
const lineaVacia: Linea = { insumo_id: 0, descripcion: '', unidad: 'und', cantidad: '', costo: '' };

export default function RequerimientosIndex({
    sucursal,
    sucursales,
    requerimientos,
    insumos,
    umbral,
    unidades,
    proveedores,
    metodos,
}: Props) {
    const puede = usePermisos();
    const [nuevo, setNuevo] = useState(false);
    const [viendo, setViendo] = useState<number | null>(null);
    const abierto = requerimientos.find((r) => r.id === viendo) ?? null;

    useRespaldo(30000, { only: ['requerimientos'] });

    // Lo que le toca al usuario, según su permiso, sale primero en las tarjetas.
    const meToca = (r: Requerimiento) =>
        (r.estado === 'pendiente' && puede('requerimiento.revisar')) ||
        (r.estado === 'por_aprobar' && puede('requerimiento.aprobar')) ||
        (r.estado === 'aprobado' && puede('requerimiento.atender'));

    const grupo = (label: string, icono: unknown, tono: string, filtro: (r: Requerimiento) => boolean) => {
        const n = requerimientos.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: requerimientos.length ? n / requerimientos.length : 0 };
    };
    const cifras = {
        tarjetas: [
            {
                label: 'Requerimientos',
                valor: requerimientos.length,
                icono: ClipboardList,
                tono: 'modulo',
                todas: true,
            },
            grupo('Te toca a ti', Flame, 'rojo', meToca),
            grupo('Por revisar', Hourglass, 'ambar', (r) => r.estado === 'pendiente'),
            grupo('En gerencia', ShieldCheck, 'neutro', (r) => r.estado === 'por_aprobar'),
            grupo('Aprobados', CheckCheck, 'verde', (r) => r.estado === 'aprobado'),
            grupo('Atendidos', PackageCheck, 'neutro', (r) => r.estado === 'atendido'),
            grupo('Rechazados', Ban, 'rojo', (r) => r.estado === 'rechazado'),
        ],
    };

    const columnas = [
        {
            key: 'id',
            label: 'N.°',
            render: (r: Requerimiento) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <ClipboardList className="h-4 w-4 shrink-0 text-primary-600" />#{r.id}
                </span>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (r: Requerimiento) => <span className="whitespace-nowrap">{fecha(r.created_at)}</span>,
        },
        {
            key: 'user',
            label: 'Pidió',
            getSearchValue: (r: Requerimiento) => r.user?.name ?? '',
            render: (r: Requerimiento) => <span className="whitespace-nowrap">{r.user?.name}</span>,
        },
        {
            key: 'items',
            label: 'Qué pide',
            getSearchValue: (r: Requerimiento) => (r.items ?? []).map((i) => i.descripcion).join(', '),
            render: (r: Requerimiento) => {
                const items = r.items ?? [];
                return (
                    <span className="block max-w-72 truncate" title={items.map((i) => i.descripcion).join(', ')}>
                        {items
                            .slice(0, 3)
                            .map((i) => i.descripcion)
                            .join(', ')}
                        {items.length > 3 && ` y ${items.length - 3} más`}
                    </span>
                );
            },
        },
        {
            key: 'total',
            label: 'Estimado',
            align: 'right',
            getSortValue: (r: Requerimiento) => Number(r.total),
            render: (r: Requerimiento) => <span className="whitespace-nowrap">{soles(r.total)}</span>,
        },
        {
            key: 'prioridad',
            label: 'Prioridad',
            render: (r: Requerimiento) =>
                r.prioridad === 'urgente' ? (
                    <Badge variant="red">Urgente</Badge>
                ) : (
                    <span className="text-warm-500">Normal</span>
                ),
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (r: Requerimiento) => ESTADOS[r.estado].label,
            render: (r: Requerimiento) => <Badge variant={ESTADOS[r.estado].variant}>{ESTADOS[r.estado].label}</Badge>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (r: Requerimiento) => (
                <button
                    aria-label="Ver requerimiento"
                    title={meToca(r) ? 'Resolver' : 'Ver'}
                    onClick={() => setViendo(r.id)}
                    className={claseAccion(meToca(r) ? 'confirmar' : 'ver')}
                >
                    {meToca(r) ? <ClipboardCheck className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                </button>
            ),
        },
    ];

    return (
        <AppLayout title="Requerimientos">
            <Head title="Requerimientos" />
            <PageHeader
                title={`Requerimientos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/requerimientos`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('requerimiento.create') && (
                            <CreateButton onClick={() => setNuevo(true)}>Nuevo requerimiento</CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={requerimientos} searchPlaceholder="Buscar requerimientos..." />
            </ConResumen>

            <NuevoRequerimiento
                abierto={nuevo}
                onClose={() => setNuevo(false)}
                sucursalId={sucursal.id}
                insumos={insumos}
                unidades={unidades}
            />
            {abierto && (
                <Detalle
                    requerimiento={abierto}
                    umbral={Number(umbral)}
                    proveedores={proveedores}
                    metodos={metodos}
                    onClose={() => setViendo(null)}
                />
            )}
        </AppLayout>
    );
}

function NuevoRequerimiento({
    abierto,
    onClose,
    sucursalId,
    insumos,
    unidades,
}: {
    abierto: boolean;
    onClose: () => void;
    sucursalId: number;
    insumos: Insumo[];
    unidades: string[];
}) {
    const form = useForm({ prioridad: 'normal', nota: '', items: [{ ...lineaVacia }] as Linea[] });
    const errores = form.errors as Record<string, string>;
    const activos = insumos.filter((i) => i.activo);
    const usados = new Set(form.data.items.map((l) => l.insumo_id));
    const faltantes = activos.filter((i) => estadoStock(i) !== 'ok' && !usados.has(i.id));

    function cambiar(n: number, cambios: Partial<Linea>) {
        form.setData(
            'items',
            form.data.items.map((l, j) => (j === n ? { ...l, ...cambios } : l)),
        );
    }

    function agregarFaltantes() {
        const nuevas = faltantes.map((i) => {
            // Para volver al doble del mínimo; sin mínimo, una unidad.
            const sugerido = Math.max(Number(i.stock_minimo) * 2 - Number(i.cantidad), Number(i.stock_minimo), 1);
            return { ...lineaVacia, insumo_id: i.id, cantidad: String(Number(sugerido.toFixed(3))) };
        });
        form.setData('items', [...form.data.items.filter((l) => l.insumo_id !== 0), ...nuevas]);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            prioridad: d.prioridad,
            nota: d.nota || null,
            items: d.items.map((l) =>
                l.insumo_id > 0
                    ? { insumo_id: l.insumo_id, cantidad: l.cantidad || '0' }
                    : {
                          insumo_id: null,
                          descripcion: l.descripcion,
                          unidad: l.unidad,
                          cantidad: l.cantidad || '0',
                          costo: l.costo || null,
                      },
            ),
        }));
        form.post(`/sucursales/${sucursalId}/requerimientos`, {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    return (
        <Modal
            open={abierto}
            onClose={onClose}
            title="Nuevo requerimiento"
            size="xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-requerimiento" loading={form.processing}>
                        Enviar a revisión
                    </Button>
                </>
            }
        >
            <form id="form-requerimiento" onSubmit={guardar} className="space-y-4">
                <div className="flex flex-wrap items-center gap-2">
                    {(['normal', 'urgente'] as const).map((p) => (
                        <button
                            key={p}
                            type="button"
                            aria-pressed={form.data.prioridad === p}
                            onClick={() => form.setData('prioridad', p)}
                            className={cn(
                                'cursor-pointer rounded-full border px-3 py-1 text-sm font-semibold transition',
                                form.data.prioridad === p
                                    ? p === 'urgente'
                                        ? 'border-red-500 bg-red-50 text-red-700'
                                        : 'border-primary-600 bg-primary-50 text-primary-700'
                                    : 'border-slate-200 text-slate-600 hover:border-slate-300',
                            )}
                        >
                            {p === 'urgente' ? 'Urgente' : 'Normal'}
                        </button>
                    ))}
                    {faltantes.length > 0 && (
                        <Button type="button" variant="secondary" className="ml-auto" onClick={agregarFaltantes}>
                            <TriangleAlert className="h-4 w-4 text-amber-600" />
                            Agregar los {faltantes.length} bajo el mínimo
                        </Button>
                    )}
                </div>

                {errores.items && <Alert variant="error">{errores.items}</Alert>}

                <div className="space-y-3">
                    {form.data.items.map((l, n) => {
                        const insumo = activos.find((i) => i.id === l.insumo_id);
                        const otro = l.insumo_id === OTRO;
                        return (
                            <div key={n} className="rounded-xl border border-slate-200 p-3">
                                <div className="grid grid-cols-[1fr_9rem_auto] items-start gap-2">
                                    <SearchSelect
                                        label="Qué falta"
                                        value={l.insumo_id || ''}
                                        onChange={(id: number) => cambiar(n, { insumo_id: Number(id) })}
                                        placeholder="Busca un insumo…"
                                        error={errores[`items.${n}.insumo_id`]}
                                        options={[
                                            ...activos
                                                .filter((i) => i.id === l.insumo_id || !usados.has(i.id))
                                                .map((i) => ({
                                                    value: i.id,
                                                    label: i.nombre,
                                                    detalle: `${CATEGORIAS_INSUMO[i.categoria] ?? i.categoria} · hay ${cantidadTexto(i.cantidad)} ${i.unidad}`,
                                                })),
                                            {
                                                value: OTRO,
                                                label: 'Otro: un bien o algo fuera del catálogo',
                                                detalle: 'Licuadora, foco, sillas…',
                                            },
                                        ]}
                                    />
                                    <Input
                                        label={`Cantidad${insumo ? ` (${insumo.unidad})` : ''}`}
                                        type="number"
                                        step="0.001"
                                        min="0"
                                        icon={null}
                                        value={l.cantidad}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(n, { cantidad: e.target.value })
                                        }
                                        error={errores[`items.${n}.cantidad`]}
                                    />
                                    <button
                                        type="button"
                                        aria-label="Quitar"
                                        onClick={() =>
                                            form.setData(
                                                'items',
                                                form.data.items.filter((_, j) => j !== n),
                                            )
                                        }
                                        className="mt-7 flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600"
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </button>
                                </div>
                                {otro && (
                                    <div className="mt-2 grid grid-cols-[1fr_10rem_9rem] gap-2">
                                        <Input
                                            label="Descripción"
                                            placeholder="Licuadora industrial 2 L"
                                            value={l.descripcion}
                                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                cambiar(n, { descripcion: e.target.value })
                                            }
                                            error={errores[`items.${n}.descripcion`]}
                                        />
                                        <Select
                                            label="Unidad"
                                            icon={null}
                                            value={l.unidad}
                                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                                cambiar(n, { unidad: e.target.value })
                                            }
                                            options={unidades.map((u) => ({ value: u, label: UNIDADES[u] ?? u }))}
                                        />
                                        <Input
                                            label="Precio aprox."
                                            type="number"
                                            step="0.01"
                                            min="0"
                                            opcional
                                            icon={null}
                                            value={l.costo}
                                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                cambiar(n, { costo: e.target.value })
                                            }
                                            error={errores[`items.${n}.costo`]}
                                        />
                                    </div>
                                )}
                            </div>
                        );
                    })}
                </div>

                <Button
                    type="button"
                    variant="secondary"
                    onClick={() => form.setData('items', [...form.data.items, { ...lineaVacia }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar otra cosa
                </Button>

                <Input
                    label="Nota"
                    opcional
                    placeholder="Para el fin de semana, se acabó ayer…"
                    value={form.data.nota}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                    error={form.errors.nota}
                />
            </form>
        </Modal>
    );
}

function Paso({
    titulo,
    quien,
    cuando,
    children,
}: {
    titulo: string;
    quien?: string;
    cuando: string | null;
    children?: ReactNode;
}) {
    if (!cuando) return null;
    return (
        <li className="relative pl-5">
            <span className="absolute top-1.5 left-0 h-2 w-2 rounded-full bg-primary-600" />
            <span className="font-semibold text-warm-900">{titulo}</span>{' '}
            <span className="text-warm-500">
                · {quien ?? '—'} · {fecha(cuando)}
            </span>
            {children}
        </li>
    );
}

function Detalle({
    requerimiento: r,
    umbral,
    proveedores,
    metodos,
    onClose,
}: {
    requerimiento: Requerimiento;
    umbral: number;
    proveedores: Props['proveedores'];
    metodos: string[];
    onClose: () => void;
}) {
    const puede = usePermisos();
    const items = r.items ?? [];
    const decide =
        (r.estado === 'pendiente' && puede('requerimiento.revisar')) ||
        (r.estado === 'por_aprobar' && puede('requerimiento.aprobar'));
    const atiende = r.estado === 'aprobado' && puede('requerimiento.atender');

    const decision = useForm({
        aprobar: true,
        motivo: '',
        items: items.map((i) => ({ id: i.id, cantidad: String(Number(pedida(i))) })),
    });
    const atencion = useForm({
        proveedor_id: '' as number | '',
        tipo_doc: 'ninguno',
        numero: '',
        condicion: 'contado',
        metodo: 'efectivo',
        items: items.map((i) => ({
            id: i.id,
            cantidad: String(Number(pedida(i))),
            vence_en: '',
            codigo: '',
            costo: '',
        })),
    });
    const [rechazando, setRechazando] = useState(false);
    const erroresDecision = decision.errors as Record<string, string>;
    const erroresAtencion = atencion.errors as Record<string, string>;

    const totalDecidido = items.reduce(
        (t, i, n) => t + Number(decision.data.items[n]?.cantidad || 0) * Number(i.costo),
        0,
    );
    const conBienes = items.some((i, n) => i.insumo_id === null && Number(decision.data.items[n]?.cantidad) > 0);
    const subeAGerencia =
        r.estado === 'pendiente' && !puede('requerimiento.aprobar') && (conBienes || totalDecidido > umbral);

    function decidir(aprobar: boolean) {
        decision.transform((d) => ({ ...d, aprobar, motivo: aprobar ? null : d.motivo }));
        decision.post(`/requerimientos/${r.id}/decision`, { preserveScroll: true, onSuccess: onClose });
    }

    function atender(e: FormEvent) {
        e.preventDefault();
        atencion.transform((d) => ({
            proveedor_id: d.proveedor_id || null,
            tipo_doc: d.tipo_doc,
            numero: d.numero || null,
            condicion: d.condicion,
            metodo: d.condicion === 'contado' ? d.metodo : null,
            items: d.items.map((x) => ({
                id: x.id,
                cantidad: x.cantidad || '0',
                vence_en: x.vence_en || null,
                codigo: x.codigo || null,
                costo: x.costo || null,
            })),
        }));
        atencion.post(`/requerimientos/${r.id}/atencion`, { preserveScroll: true, onSuccess: onClose });
    }

    const setCantidad = (n: number, cantidad: string) =>
        decision.setData(
            'items',
            decision.data.items.map((x, j) => (j === n ? { ...x, cantidad } : x)),
        );
    const setRecibido = (n: number, cambios: Partial<(typeof atencion.data.items)[number]>) =>
        atencion.setData(
            'items',
            atencion.data.items.map((x, j) => (j === n ? { ...x, ...cambios } : x)),
        );

    return (
        <Modal
            open
            onClose={onClose}
            title={`Requerimiento #${r.id}`}
            size="xl"
            footer={
                decide ? (
                    rechazando ? (
                        <>
                            <Button variant="secondary" onClick={() => setRechazando(false)}>
                                Volver
                            </Button>
                            <Button variant="danger" loading={decision.processing} onClick={() => decidir(false)}>
                                Confirmar rechazo
                            </Button>
                        </>
                    ) : (
                        <>
                            <Button variant="secondary" onClick={() => setRechazando(true)}>
                                Rechazar
                            </Button>
                            <Button loading={decision.processing} onClick={() => decidir(true)}>
                                {subeAGerencia ? 'Revisado: enviar a gerencia' : 'Aprobar'}
                            </Button>
                        </>
                    )
                ) : atiende ? (
                    <>
                        <Button variant="secondary" onClick={onClose}>
                            Cerrar
                        </Button>
                        <Button type="submit" form="form-atencion" loading={atencion.processing}>
                            Registrar compra
                        </Button>
                    </>
                ) : (
                    <Button variant="secondary" onClick={onClose}>
                        Cerrar
                    </Button>
                )
            }
        >
            <div className="space-y-4">
                <div className="flex flex-wrap items-center gap-2">
                    <Badge variant={ESTADOS[r.estado].variant}>{ESTADOS[r.estado].label}</Badge>
                    {r.prioridad === 'urgente' && <Badge variant="red">Urgente</Badge>}
                    <span className="ml-auto text-sm text-warm-600">
                        Estimado: <strong>{soles(decide ? totalDecidido : r.total)}</strong>
                    </span>
                </div>
                {r.nota && <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-warm-700">“{r.nota}”</p>}
                {r.estado === 'rechazado' && r.motivo_rechazo && (
                    <Alert variant="error">Rechazado: {r.motivo_rechazo}</Alert>
                )}

                <form id="form-atencion" onSubmit={atender}>
                    {atiende && (
                        <div className="mb-3 grid grid-cols-[1fr_9rem_8rem_8rem_8rem] gap-2 rounded-xl bg-slate-50 p-3">
                            <SearchSelect
                                label="Proveedor"
                                value={atencion.data.proveedor_id}
                                onChange={(id: number) => atencion.setData('proveedor_id', id ? Number(id) : '')}
                                placeholder="Sin proveedor"
                                error={erroresAtencion.proveedor_id}
                                options={proveedores.map((p) => ({
                                    value: p.id,
                                    label: p.razon_social,
                                    detalle: p.num_doc ?? undefined,
                                }))}
                            />
                            <Select
                                label="Comprobante"
                                icon={null}
                                value={atencion.data.tipo_doc}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    atencion.setData('tipo_doc', e.target.value)
                                }
                                options={Object.entries(DOCS_COMPRA).map(([value, label]) => ({ value, label }))}
                            />
                            <Input
                                label="Número"
                                opcional
                                icon={null}
                                value={atencion.data.numero}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    atencion.setData('numero', e.target.value)
                                }
                                error={erroresAtencion.numero}
                            />
                            <Select
                                label="Condición"
                                icon={null}
                                value={atencion.data.condicion}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    atencion.setData('condicion', e.target.value)
                                }
                                options={[
                                    { value: 'contado', label: 'Contado' },
                                    { value: 'credito', label: 'Crédito' },
                                ]}
                            />
                            {atencion.data.condicion === 'contado' && (
                                <Select
                                    label="Pagado con"
                                    icon={null}
                                    value={atencion.data.metodo}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        atencion.setData('metodo', e.target.value)
                                    }
                                    options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                                />
                            )}
                        </div>
                    )}
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="border-b border-slate-200 text-left text-xs text-warm-500">
                                <th className="py-2 font-semibold">Qué</th>
                                <th className="py-2 pl-3 text-right font-semibold">Pidió</th>
                                <th className="py-2 pl-3 text-right font-semibold">
                                    {decide ? 'Aprobar' : 'Aprobado'}
                                </th>
                                {(atiende || r.estado === 'atendido') && (
                                    <th className="py-2 pl-3 text-right font-semibold">Llegó</th>
                                )}
                                <th className="py-2 pl-3 text-right font-semibold">Costo est.</th>
                            </tr>
                        </thead>
                        <tbody>
                            {items.map((i, n) => (
                                <tr key={i.id} className="border-b border-slate-100 align-top">
                                    <td className="py-2">
                                        <span className="font-medium text-warm-900">{i.descripcion}</span>
                                        {i.insumo_id === null && (
                                            <Badge variant="blue" className="ml-1.5">
                                                Bien
                                            </Badge>
                                        )}
                                        {atiende &&
                                            i.insumo_id !== null &&
                                            Number(atencion.data.items[n]?.cantidad) > 0 && (
                                                <div className="mt-2 grid grid-cols-3 gap-2">
                                                    <Input
                                                        label="Vence"
                                                        type="date"
                                                        icon={null}
                                                        opcional={!i.insumo?.perecible}
                                                        value={atencion.data.items[n].vence_en}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            setRecibido(n, { vence_en: e.target.value })
                                                        }
                                                        error={erroresAtencion[`items.${n}.vence_en`]}
                                                    />
                                                    <Input
                                                        label="Lote"
                                                        icon={null}
                                                        opcional
                                                        value={atencion.data.items[n].codigo}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            setRecibido(n, { codigo: e.target.value })
                                                        }
                                                    />
                                                    <Input
                                                        label={`Costo / ${i.unidad}`}
                                                        type="number"
                                                        step="0.0001"
                                                        min="0"
                                                        icon={null}
                                                        opcional
                                                        placeholder={String(Number(i.costo))}
                                                        value={atencion.data.items[n].costo}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            setRecibido(n, { costo: e.target.value })
                                                        }
                                                    />
                                                </div>
                                            )}
                                    </td>
                                    <td className="py-2 pl-3 text-right whitespace-nowrap">
                                        {cantidadTexto(i.cantidad)} {i.unidad}
                                    </td>
                                    <td className="py-2 pl-3 text-right whitespace-nowrap">
                                        {decide ? (
                                            <input
                                                type="number"
                                                step="0.001"
                                                min="0"
                                                aria-label={`Aprobar de ${i.descripcion}`}
                                                value={decision.data.items[n]?.cantidad ?? ''}
                                                onChange={(e) => setCantidad(n, e.target.value)}
                                                className="h-8 w-24 rounded-md border border-slate-300 bg-transparent px-2 text-right text-sm"
                                            />
                                        ) : i.cantidad_aprobada !== null ? (
                                            `${cantidadTexto(i.cantidad_aprobada)} ${i.unidad}`
                                        ) : (
                                            '—'
                                        )}
                                    </td>
                                    {(atiende || r.estado === 'atendido') && (
                                        <td className="py-2 pl-3 text-right whitespace-nowrap">
                                            {atiende ? (
                                                <input
                                                    type="number"
                                                    step="0.001"
                                                    min="0"
                                                    aria-label={`Llegó de ${i.descripcion}`}
                                                    value={atencion.data.items[n]?.cantidad ?? ''}
                                                    onChange={(e) => setRecibido(n, { cantidad: e.target.value })}
                                                    className="h-8 w-24 rounded-md border border-slate-300 bg-transparent px-2 text-right text-sm"
                                                />
                                            ) : (
                                                `${cantidadTexto(i.cantidad_recibida ?? 0)} ${i.unidad}`
                                            )}
                                        </td>
                                    )}
                                    <td className="py-2 pl-3 text-right whitespace-nowrap">
                                        {soles(Number(i.costo) * Number(pedida(i)))}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </form>

                {decide && !rechazando && (
                    <p className="text-sm text-warm-500">
                        Puedes bajar la cantidad o poner 0 para quitar algo.{' '}
                        {subeAGerencia && (
                            <strong className="text-warm-700">
                                Como {conBienes ? 'pide bienes' : `pasa de ${soles(umbral)}`}, después lo aprueba
                                gerencia.
                            </strong>
                        )}
                    </p>
                )}
                {erroresDecision.items && <Alert variant="error">{erroresDecision.items}</Alert>}
                {erroresDecision.requerimiento && <Alert variant="error">{erroresDecision.requerimiento}</Alert>}
                {erroresAtencion.requerimiento && <Alert variant="error">{erroresAtencion.requerimiento}</Alert>}
                {decide && rechazando && (
                    <Input
                        label="¿Por qué se rechaza?"
                        placeholder="Todavía hay stock, se compra la otra semana…"
                        value={decision.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => decision.setData('motivo', e.target.value)}
                        error={decision.errors.motivo}
                        autoFocus
                    />
                )}

                <ol className="space-y-1.5 border-t border-slate-100 pt-3 text-sm">
                    <Paso titulo="Pidió" quien={r.user?.name} cuando={r.created_at} />
                    <Paso titulo="Revisó" quien={r.revisor?.name} cuando={r.revisado_en} />
                    <Paso titulo="Aprobó" quien={r.aprobador?.name} cuando={r.aprobado_en} />
                    <Paso titulo="Rechazó" quien={r.rechazador?.name} cuando={r.rechazado_en} />
                    <Paso titulo="Compró y registró" quien={r.atendedor?.name} cuando={r.atendido_en} />
                </ol>
            </div>
        </Modal>
    );
}

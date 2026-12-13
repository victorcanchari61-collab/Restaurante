import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowDownToLine,
    ArrowRightLeft,
    ArrowUpFromLine,
    Ban,
    CircleCheck,
    Eye,
    FilePen,
    PackageCheck,
    Plus,
    Send,
    Trash2,
    TriangleAlert,
    Truck,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Tabs } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

type Estado = 'borrador' | 'enviado' | 'recibido' | 'anulado';

interface Sucursal {
    id: number;
    nombre: string;
}

interface Usuario {
    name: string;
}

interface Item {
    id: number;
    insumo_id: number;
    lote_id: number | null;
    cantidad: string;
    costo: string;
    vence_en: string | null;
    codigo: string | null;
    cantidad_recibida: string | null;
    insumo?: { nombre: string; unidad: string } | null;
    lote?: { codigo: string | null; vence_en: string | null } | null;
}

interface Traslado {
    id: number;
    origen_id: number;
    destino_id: number;
    requerimiento_id: number | null;
    estado: Estado;
    nota: string | null;
    total: string;
    faltante: string;
    created_at: string;
    enviado_en: string | null;
    recibido_en: string | null;
    nota_recepcion: string | null;
    anulado_en: string | null;
    motivo_anulacion: string | null;
    origen?: Sucursal | null;
    destino?: Sucursal | null;
    user?: Usuario | null;
    enviador?: Usuario | null;
    receptor?: Usuario | null;
    anulador?: Usuario | null;
    items?: Item[] | null;
}

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
    cantidad: string;
    activo: boolean;
}

interface Lote {
    id: number;
    insumo_id: number;
    codigo: string | null;
    vence_en: string | null;
    cantidad: string;
}

interface Requerimiento {
    id: number;
    sucursal_id: number;
    prioridad: 'normal' | 'urgente';
    nota: string | null;
    items: {
        id: number;
        insumo_id: number | null;
        descripcion: string;
        unidad: string;
        cantidad: string;
        cantidad_aprobada: string | null;
    }[];
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    traslados: Traslado[];
    destinos: Sucursal[];
    insumos: Insumo[];
    lotes: Lote[];
    requerimientos: Requerimiento[];
}

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'amber' | 'blue' | 'green' | 'red' }> = {
    borrador: { label: 'Borrador', variant: 'gray' },
    enviado: { label: 'En camino', variant: 'amber' },
    recibido: { label: 'Recibido', variant: 'green' },
    anulado: { label: 'Anulado', variant: 'red' },
};

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const dia = (s: string) => new Date(`${s}T00:00:00`).toLocaleDateString('es-PE', { day: '2-digit', month: '2-digit' });
const faltaDe = (i: Item) => (i.cantidad_recibida === null ? 0 : Number(i.cantidad) - Number(i.cantidad_recibida));

export default function TrasladosIndex({
    sucursal,
    sucursales,
    traslados,
    destinos,
    insumos,
    lotes,
    requerimientos,
}: Props) {
    const puede = usePermisos();
    const [vista, setVista] = useState<'enviados' | 'recibidos'>('enviados');
    const [nuevo, setNuevo] = useState(false);
    const [viendo, setViendo] = useState<number | null>(null);
    const [anulando, setAnulando] = useState<Traslado | null>(null);
    const anulacion = useForm({ motivo: '' });
    const abierto = traslados.find((t) => t.id === viendo) ?? null;

    const enviados = traslados.filter((t) => t.origen_id === sucursal.id);
    const recibidos = traslados.filter((t) => t.destino_id === sucursal.id);
    const porRecibir = recibidos.filter((t) => t.estado === 'enviado').length;
    const filas = vista === 'enviados' ? enviados : recibidos;

    const grupo = (label: string, icono: unknown, tono: string, filtro: (t: Traslado) => boolean) => {
        const n = filas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: filas.length ? n / filas.length : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Traslados', valor: filas.length, icono: ArrowRightLeft, tono: 'modulo', todas: true },
            ...(vista === 'enviados' ? [grupo('Borradores', FilePen, 'neutro', (t) => t.estado === 'borrador')] : []),
            grupo('En camino', Truck, 'ambar', (t) => t.estado === 'enviado'),
            grupo('Recibidos', CircleCheck, 'verde', (t) => t.estado === 'recibido'),
            grupo('Anulados', Ban, 'neutro', (t) => t.estado === 'anulado'),
            {
                label: 'Faltantes',
                valor: soles(filas.reduce((s, t) => s + Number(t.faltante), 0)),
                icono: TriangleAlert,
                tono: 'rojo',
                filtro: (t: Traslado) => Number(t.faltante) > 0,
            },
        ],
    };

    function anular(e: FormEvent) {
        e.preventDefault();
        if (!anulando) return;
        anulacion.post(`/traslados/${anulando.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(null),
        });
    }

    const columnas = [
        {
            key: 'id',
            label: 'Traslado',
            getSearchValue: (t: Traslado) => `#${t.id} ${t.nota ?? ''}`,
            render: (t: Traslado) => (
                <span
                    className={cn(
                        'inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900',
                        t.estado === 'anulado' && 'line-through opacity-60',
                    )}
                >
                    {vista === 'enviados' ? (
                        <ArrowUpFromLine className="h-4 w-4 shrink-0 text-primary-600" />
                    ) : (
                        <ArrowDownToLine className="h-4 w-4 shrink-0 text-primary-600" />
                    )}
                    #{t.id}
                </span>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (t: Traslado) => <span className="whitespace-nowrap">{fecha(t.enviado_en ?? t.created_at)}</span>,
        },
        {
            key: 'sucursal',
            label: vista === 'enviados' ? 'Destino' : 'Origen',
            getSearchValue: (t: Traslado) => (vista === 'enviados' ? t.destino?.nombre : t.origen?.nombre) ?? '',
            render: (t: Traslado) => (
                <span className="whitespace-nowrap">
                    {vista === 'enviados' ? t.destino?.nombre : t.origen?.nombre}
                    {t.requerimiento_id && (
                        <Badge variant="blue" className="ml-1.5">
                            Req. #{t.requerimiento_id}
                        </Badge>
                    )}
                </span>
            ),
        },
        {
            key: 'items',
            label: 'Insumos',
            getSearchValue: (t: Traslado) => (t.items ?? []).map((i) => i.insumo?.nombre).join(', '),
            render: (t: Traslado) => {
                const items = t.items ?? [];
                const nombres = items.map((i) => i.insumo?.nombre ?? '').join(', ');
                return (
                    <span className="block max-w-72 truncate" title={nombres}>
                        {items
                            .slice(0, 3)
                            .map((i) => i.insumo?.nombre)
                            .join(', ')}
                        {items.length > 3 && ` y ${items.length - 3} más`}
                    </span>
                );
            },
        },
        {
            key: 'total',
            label: 'Valor',
            align: 'right',
            getSortValue: (t: Traslado) => Number(t.total),
            render: (t: Traslado) =>
                t.estado === 'borrador' ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span className="whitespace-nowrap">{soles(t.total)}</span>
                ),
        },
        {
            key: 'faltante',
            label: 'Faltante',
            align: 'right',
            getSortValue: (t: Traslado) => Number(t.faltante),
            render: (t: Traslado) => (
                <span className={cn('whitespace-nowrap', Number(t.faltante) > 0 && 'font-semibold text-red-600')}>
                    {Number(t.faltante) > 0 ? soles(t.faltante) : '—'}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (t: Traslado) => ESTADOS[t.estado].label,
            render: (t: Traslado) => (
                <span title={t.motivo_anulacion ?? ''}>
                    <Badge variant={ESTADOS[t.estado].variant}>{ESTADOS[t.estado].label}</Badge>
                </span>
            ),
        },
        {
            type: 'actions',
            width: '120px',
            key: 'actions',
            label: 'Acciones',
            actions: (t: Traslado) => {
                const recibe = t.estado === 'enviado' && t.destino_id === sucursal.id && puede('traslado.recibir');
                const anula =
                    (t.estado === 'borrador' || t.estado === 'enviado') &&
                    t.origen_id === sucursal.id &&
                    puede('traslado.anular');
                return (
                    <>
                        <button
                            aria-label={recibe ? 'Recibir' : 'Ver'}
                            title={recibe ? 'Recibir' : 'Ver'}
                            onClick={() => setViendo(t.id)}
                            className={claseAccion(recibe ? 'confirmar' : 'ver')}
                        >
                            {recibe ? <PackageCheck className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                        </button>
                        {anula && (
                            <button
                                aria-label="Anular"
                                title="Anular"
                                onClick={() => {
                                    anulacion.reset();
                                    anulacion.clearErrors();
                                    setAnulando(t);
                                }}
                                className={claseAccion('anular')}
                            >
                                <Ban className="h-4 w-4" />
                            </button>
                        )}
                    </>
                );
            },
        },
    ];

    return (
        <AppLayout title="Traslados">
            <Head title="Traslados" />
            <PageHeader
                title={`Traslados · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/traslados`)}
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'enviados', label: 'Enviados', icon: ArrowUpFromLine },
                        { key: 'recibidos', label: 'Recibidos', icon: ArrowDownToLine, badge: porRecibir },
                    ]}
                    value={vista}
                    onChange={setVista}
                    extra={
                        puede('traslado.create') &&
                        destinos.length > 0 && (
                            <CreateButton onClick={() => setNuevo(true)}>Nuevo traslado</CreateButton>
                        )
                    }
                />
            </div>

            <ConResumen key={vista} cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={filas}
                    searchPlaceholder="Buscar traslados..."
                    onRowClick={(t: Traslado) => setViendo(t.id)}
                    emptyMessage={vista === 'enviados' ? 'Aún no se envía nada' : 'No llega nada a esta sucursal'}
                />
            </ConResumen>

            <NuevoTraslado
                abierto={nuevo}
                onClose={() => setNuevo(false)}
                sucursalId={sucursal.id}
                destinos={destinos}
                insumos={insumos}
                lotes={lotes}
                requerimientos={requerimientos}
            />
            {abierto && <Detalle traslado={abierto} sucursalId={sucursal.id} onClose={() => setViendo(null)} />}

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title={`Anular traslado #${anulando?.id ?? ''}`}
                size="sm"
                mensaje={
                    anulando?.estado === 'enviado'
                        ? 'Lo enviado vuelve al stock de esta sucursal.'
                        : 'El borrador se descarta; el stock no cambia.'
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            type="submit"
                            form="form-anular-traslado"
                            loading={anulacion.processing}
                        >
                            Anular
                        </Button>
                    </>
                }
            >
                <form id="form-anular-traslado" onSubmit={anular}>
                    <Input
                        label="Motivo"
                        placeholder="Se canceló el pedido, error en cantidades…"
                        value={anulacion.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => anulacion.setData('motivo', e.target.value)}
                        error={anulacion.errors.motivo}
                        autoFocus
                    />
                </form>
            </Modal>
        </AppLayout>
    );
}

interface Linea {
    insumo_id: number;
    lote_id: number;
    cantidad: string;
}
const lineaVacia: Linea = { insumo_id: 0, lote_id: 0, cantidad: '' };

function NuevoTraslado({
    abierto,
    onClose,
    sucursalId,
    destinos,
    insumos,
    lotes,
    requerimientos,
}: {
    abierto: boolean;
    onClose: () => void;
    sucursalId: number;
    destinos: Sucursal[];
    insumos: Insumo[];
    lotes: Lote[];
    requerimientos: Requerimiento[];
}) {
    const form = useForm({
        requerimiento_id: 0,
        destino_id: 0,
        nota: '',
        enviar: true,
        items: [{ ...lineaVacia }] as Linea[],
    });
    const errores = form.errors as Record<string, string>;
    const conStock = insumos.filter((i) => Number(i.cantidad) > 0);
    const usados = new Set(form.data.items.map((l) => l.insumo_id));
    const nombreSucursal = (id: number) => destinos.find((d) => d.id === id)?.nombre ?? `Sucursal ${id}`;

    function cambiar(n: number, cambios: Partial<Linea>) {
        form.setData(
            'items',
            form.data.items.map((l, j) => (j === n ? { ...l, ...cambios } : l)),
        );
    }

    function elegirRequerimiento(id: number) {
        const req = requerimientos.find((r) => r.id === id);
        if (!req) {
            form.setData({ ...form.data, requerimiento_id: 0 });
            return;
        }
        form.setData({
            ...form.data,
            requerimiento_id: req.id,
            destino_id: req.sucursal_id,
            items: req.items.map((i) => ({
                insumo_id: i.insumo_id ?? 0,
                lote_id: 0,
                cantidad: String(Number(i.cantidad_aprobada ?? i.cantidad)),
            })),
        });
    }

    function guardar(enviar: boolean) {
        form.transform((d) => ({
            requerimiento_id: d.requerimiento_id || null,
            destino_id: d.destino_id || null,
            nota: d.nota || null,
            enviar,
            items: d.items.map((l) => ({
                insumo_id: l.insumo_id,
                lote_id: l.lote_id || null,
                cantidad: l.cantidad || '0',
            })),
        }));
        form.post(`/sucursales/${sucursalId}/traslados`, {
            preserveScroll: true,
            onSuccess: () => {
                form.reset();
                onClose();
            },
        });
    }

    function enviar(e: FormEvent) {
        e.preventDefault();
        guardar(true);
    }

    return (
        <Modal
            open={abierto}
            onClose={onClose}
            title="Nuevo traslado"
            size="xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button variant="secondary" loading={form.processing} onClick={() => guardar(false)}>
                        Guardar borrador
                    </Button>
                    <Button type="submit" form="form-traslado" loading={form.processing}>
                        <Send className="h-4 w-4" />
                        Enviar ahora
                    </Button>
                </>
            }
        >
            <form id="form-traslado" onSubmit={enviar} className="space-y-4">
                <div className="grid grid-cols-2 gap-3">
                    <SearchSelect
                        label="Atiende el requerimiento"
                        value={form.data.requerimiento_id || ''}
                        onChange={(id: number) => elegirRequerimiento(Number(id) || 0)}
                        placeholder="Ninguno"
                        error={errores.requerimiento_id}
                        options={requerimientos.map((r) => ({
                            value: r.id,
                            label: `#${r.id} · ${nombreSucursal(r.sucursal_id)}`,
                            detalle: `${r.prioridad === 'urgente' ? 'Urgente · ' : ''}${r.items
                                .map((i) => i.descripcion)
                                .join(', ')}`,
                        }))}
                    />
                    <SearchSelect
                        label="Destino"
                        value={form.data.destino_id || ''}
                        onChange={(id: number) => form.setData('destino_id', Number(id) || 0)}
                        placeholder="Elige la sucursal"
                        disabled={form.data.requerimiento_id > 0}
                        error={errores.destino_id}
                        options={destinos.map((d) => ({ value: d.id, label: d.nombre }))}
                    />
                </div>

                {errores.items && <Alert variant="error">{errores.items}</Alert>}

                <div className="space-y-3">
                    {form.data.items.map((l, n) => {
                        const insumo = insumos.find((i) => i.id === l.insumo_id);
                        const susLotes = lotes.filter((lt) => lt.insumo_id === l.insumo_id);
                        return (
                            <div
                                key={n}
                                className="grid grid-cols-[1fr_12rem_8rem_auto] items-start gap-2 rounded-xl border border-slate-200 p-3"
                            >
                                <SearchSelect
                                    label="Insumo"
                                    value={l.insumo_id || ''}
                                    onChange={(id: number) => cambiar(n, { insumo_id: Number(id) || 0, lote_id: 0 })}
                                    placeholder="Busca un insumo…"
                                    error={errores[`items.${n}.insumo_id`]}
                                    options={conStock
                                        .filter((i) => i.id === l.insumo_id || !usados.has(i.id))
                                        .map((i) => ({
                                            value: i.id,
                                            label: i.nombre,
                                            detalle: `hay ${cantidadTexto(i.cantidad)} ${i.unidad}`,
                                        }))}
                                />
                                <SearchSelect
                                    label="Lote"
                                    value={l.lote_id || ''}
                                    onChange={(id: number) => cambiar(n, { lote_id: Number(id) || 0 })}
                                    placeholder="El que vence antes"
                                    disabled={susLotes.length === 0}
                                    error={errores[`items.${n}.lote_id`]}
                                    options={susLotes.map((lt) => ({
                                        value: lt.id,
                                        label: lt.codigo ?? `Lote ${lt.id}`,
                                        detalle: `${cantidadTexto(lt.cantidad)} ${insumo?.unidad ?? ''}${lt.vence_en ? ` · vence ${dia(lt.vence_en)}` : ''}`,
                                    }))}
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
                        );
                    })}
                </div>

                <Button
                    type="button"
                    variant="secondary"
                    onClick={() => form.setData('items', [...form.data.items, { ...lineaVacia }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar insumo
                </Button>

                <Input
                    label="Nota"
                    opcional
                    maxLength={255}
                    placeholder="Va en el camión de la mañana…"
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
    traslado: t,
    sucursalId,
    onClose,
}: {
    traslado: Traslado;
    sucursalId: number;
    onClose: () => void;
}) {
    const puede = usePermisos();
    const items = t.items ?? [];
    const recibe = t.estado === 'enviado' && t.destino_id === sucursalId && puede('traslado.recibir');
    const envia = t.estado === 'borrador' && t.origen_id === sucursalId && puede('traslado.create');
    const recepcion = useForm({
        nota: '',
        items: items.map((i) => ({ id: i.id, cantidad_recibida: String(Number(i.cantidad)) })),
    });
    const envio = useForm({});
    const errores = recepcion.errors as Record<string, string>;
    const erroresEnvio = envio.errors as Record<string, string>;
    const conCosto = t.estado !== 'borrador';
    const recibido = t.estado === 'recibido';

    function recibir(e: FormEvent) {
        e.preventDefault();
        recepcion.transform((d) => ({
            nota: d.nota || null,
            items: d.items.map((x) => ({ id: x.id, cantidad_recibida: x.cantidad_recibida || '0' })),
        }));
        recepcion.post(`/traslados/${t.id}/recepcion`, { preserveScroll: true, onSuccess: onClose });
    }

    const faltaEnForm = items.reduce(
        (s, i, n) =>
            s +
            Math.max(0, Number(i.cantidad) - Number(recepcion.data.items[n]?.cantidad_recibida || 0)) * Number(i.costo),
        0,
    );

    return (
        <Modal
            open
            onClose={onClose}
            title={`Traslado #${t.id}`}
            size="xl"
            footer={
                recibe ? (
                    <>
                        <Button variant="secondary" onClick={onClose}>
                            Cerrar
                        </Button>
                        <Button type="submit" form="form-recepcion" loading={recepcion.processing}>
                            <PackageCheck className="h-4 w-4" />
                            Confirmar recepción
                        </Button>
                    </>
                ) : envia ? (
                    <>
                        <Button variant="secondary" onClick={onClose}>
                            Cerrar
                        </Button>
                        <Button
                            loading={envio.processing}
                            onClick={() =>
                                envio.post(`/traslados/${t.id}/envio`, { preserveScroll: true, onSuccess: onClose })
                            }
                        >
                            <Send className="h-4 w-4" />
                            Enviar ahora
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
                <div className="flex flex-wrap items-center gap-2 text-sm">
                    <Badge variant={ESTADOS[t.estado].variant}>{ESTADOS[t.estado].label}</Badge>
                    <span className="font-semibold text-warm-900">{t.origen?.nombre}</span>
                    <ArrowRightLeft className="h-4 w-4 text-warm-400" />
                    <span className="font-semibold text-warm-900">{t.destino?.nombre}</span>
                    {t.requerimiento_id && <Badge variant="blue">Requerimiento #{t.requerimiento_id}</Badge>}
                    {conCosto && (
                        <span className="ml-auto text-warm-600">
                            Valor: <strong>{soles(t.total)}</strong>
                        </span>
                    )}
                </div>
                {t.nota && <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-warm-700">“{t.nota}”</p>}
                {t.estado === 'anulado' && t.motivo_anulacion && (
                    <Alert variant="error">Anulado: {t.motivo_anulacion}</Alert>
                )}
                {erroresEnvio.traslado && <Alert variant="error">{erroresEnvio.traslado}</Alert>}
                {Object.entries(erroresEnvio)
                    .filter(([k]) => k.startsWith('items.') || k === 'requerimiento_id')
                    .map(([k, v]) => (
                        <Alert key={k} variant="error">
                            {v}
                        </Alert>
                    ))}
                {errores.traslado && <Alert variant="error">{errores.traslado}</Alert>}

                <form id="form-recepcion" onSubmit={recibir}>
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="border-b border-slate-200 text-left text-xs text-warm-500">
                                <th className="py-2 font-semibold">Insumo</th>
                                <th className="py-2 pl-3 text-right font-semibold">Enviado</th>
                                {conCosto && <th className="py-2 pl-3 text-right font-semibold">Costo</th>}
                                {(recibe || recibido) && <th className="py-2 pl-3 text-right font-semibold">Llegó</th>}
                                {recibido && <th className="py-2 pl-3 text-right font-semibold">Faltó</th>}
                            </tr>
                        </thead>
                        <tbody>
                            {items.map((i, n) => (
                                <tr key={i.id} className="border-b border-slate-100 align-top">
                                    <td className="py-2">
                                        <span className="font-medium text-warm-900">{i.insumo?.nombre}</span>
                                        {(i.codigo || i.vence_en || i.lote) && (
                                            <span className="block text-xs text-warm-500">
                                                {[
                                                    i.codigo ?? i.lote?.codigo,
                                                    (i.vence_en ?? i.lote?.vence_en) &&
                                                        `vence ${dia((i.vence_en ?? i.lote?.vence_en) as string)}`,
                                                ]
                                                    .filter(Boolean)
                                                    .join(' · ')}
                                            </span>
                                        )}
                                    </td>
                                    <td className="py-2 pl-3 text-right whitespace-nowrap">
                                        {cantidadTexto(i.cantidad)} {i.insumo?.unidad}
                                    </td>
                                    {conCosto && (
                                        <td className="py-2 pl-3 text-right whitespace-nowrap">
                                            {soles(Number(i.costo) * Number(i.cantidad))}
                                        </td>
                                    )}
                                    {(recibe || recibido) && (
                                        <td className="py-2 pl-3 text-right whitespace-nowrap">
                                            {recibe ? (
                                                <>
                                                    <input
                                                        type="number"
                                                        step="0.001"
                                                        min="0"
                                                        max={Number(i.cantidad)}
                                                        aria-label={`Llegó de ${i.insumo?.nombre}`}
                                                        value={recepcion.data.items[n]?.cantidad_recibida ?? ''}
                                                        onChange={(e) =>
                                                            recepcion.setData(
                                                                'items',
                                                                recepcion.data.items.map((x, j) =>
                                                                    j === n
                                                                        ? { ...x, cantidad_recibida: e.target.value }
                                                                        : x,
                                                                ),
                                                            )
                                                        }
                                                        className="h-8 w-24 rounded-md border border-slate-300 bg-transparent px-2 text-right text-sm"
                                                    />
                                                    {errores[`items.${n}.cantidad_recibida`] && (
                                                        <span className="block text-xs text-red-600">
                                                            {errores[`items.${n}.cantidad_recibida`]}
                                                        </span>
                                                    )}
                                                </>
                                            ) : (
                                                `${cantidadTexto(i.cantidad_recibida ?? 0)} ${i.insumo?.unidad ?? ''}`
                                            )}
                                        </td>
                                    )}
                                    {recibido && (
                                        <td
                                            className={cn(
                                                'py-2 pl-3 text-right whitespace-nowrap',
                                                faltaDe(i) > 0 && 'font-semibold text-red-600',
                                            )}
                                        >
                                            {faltaDe(i) > 0
                                                ? `${cantidadTexto(faltaDe(i))} ${i.insumo?.unidad ?? ''}`
                                                : '—'}
                                        </td>
                                    )}
                                </tr>
                            ))}
                        </tbody>
                    </table>

                    {recibe && (
                        <div className="mt-3 space-y-2">
                            {faltaEnForm > 0 && (
                                <Alert variant="warning">Queda como faltante: {soles(faltaEnForm)}</Alert>
                            )}
                            <Input
                                label="Nota de recepción"
                                opcional
                                maxLength={255}
                                placeholder="Un saco llegó roto…"
                                value={recepcion.data.nota}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    recepcion.setData('nota', e.target.value)
                                }
                                error={recepcion.errors.nota}
                            />
                        </div>
                    )}
                </form>

                {recibido && Number(t.faltante) > 0 && (
                    <Alert variant="warning">Faltante valorizado: {soles(t.faltante)}</Alert>
                )}
                {t.nota_recepcion && (
                    <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-warm-700">
                        Recepción: “{t.nota_recepcion}”
                    </p>
                )}

                <ol className="space-y-1.5 border-t border-slate-100 pt-3 text-sm">
                    <Paso titulo="Creó" quien={t.user?.name} cuando={t.created_at} />
                    <Paso titulo="Envió" quien={t.enviador?.name} cuando={t.enviado_en} />
                    <Paso titulo="Recibió" quien={t.receptor?.name} cuando={t.recibido_en} />
                    <Paso titulo="Anuló" quien={t.anulador?.name} cuando={t.anulado_en} />
                </ol>
            </div>
        </Modal>
    );
}

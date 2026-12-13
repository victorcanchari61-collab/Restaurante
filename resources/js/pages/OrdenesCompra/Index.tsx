import { Head, router, useForm } from '@inertiajs/react';
import {
    Ban,
    CircleCheck,
    ClipboardCheck,
    ClipboardList,
    Eye,
    FilePen,
    FileText,
    PackageCheck,
    Pencil,
    Plus,
    Send,
    Trash2,
    Truck,
    X,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import type { CuentaPago } from '@/components/FuentePago';
import PagoEnPartes, { pagoParaEnviar, type Parte } from '@/components/PagoEnPartes';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { abrirPdf } from '@/components/VistaPdf';
import {
    Alert,
    Badge,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    PestanasModal,
    SearchSelect,
    Select,
} from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { DOCS_COMPRA, soles } from '@/lib/compras';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

type Estado = 'borrador' | 'aprobada' | 'enviada' | 'parcial' | 'recibida' | 'anulada';
type Condicion = 'contado' | 'credito';

interface Sucursal {
    id: number;
    nombre: string;
}

interface Usuario {
    name: string;
}

interface Proveedor {
    id: number;
    tipo_doc: string;
    razon_social: string;
    num_doc: string | null;
    dias_credito: number;
    exento_retencion: boolean;
}

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
    perecible: boolean;
    costo: string;
}

interface Destino {
    id: number;
    sucursal_id: number;
    cantidad: string;
    recibida: string;
    sucursal?: Sucursal | null;
}

interface Item {
    id: number;
    insumo_id: number;
    descripcion: string;
    unidad: string;
    cantidad: string;
    costo: string;
    subtotal: string;
    insumo?: Insumo | null;
    destinos?: Destino[] | null;
}

interface Recepcion {
    id: number;
    sucursal_id: number;
    compra_id: number;
    created_at: string;
    sucursal?: Sucursal | null;
    user?: Usuario | null;
    compra?: {
        id: number;
        tipo_doc: string;
        numero: string | null;
        total: string;
        condicion: Condicion;
        estado: 'registrada' | 'anulada';
    } | null;
}

interface Orden {
    id: number;
    proveedor_id: number;
    estado: Estado;
    fecha: string;
    entrega_en: string | null;
    condicion: Condicion;
    nota: string | null;
    total: string;
    created_at: string;
    aprobado_en: string | null;
    enviado_en: string | null;
    anulado_en: string | null;
    motivo_anulacion: string | null;
    proveedor?: Proveedor | null;
    user?: Usuario | null;
    aprobador?: Usuario | null;
    enviador?: Usuario | null;
    anulador?: Usuario | null;
    items?: Item[] | null;
    requerimientos?: { id: number; sucursal_id: number }[] | null;
    recepciones?: Recepcion[] | null;
}

interface Requerimiento {
    id: number;
    sucursal_id: number;
    prioridad: 'normal' | 'urgente';
    items: {
        id: number;
        insumo_id: number | null;
        descripcion: string;
        unidad: string;
        cantidad: string;
        cantidad_aprobada: string | null;
        costo: string;
    }[];
}

interface CodigoDetraccion {
    codigo: string;
    descripcion: string;
    porcentaje: string;
    minimo: string;
}

interface Props {
    ordenes: Orden[];
    sucursales: Sucursal[];
    proveedores: Proveedor[];
    insumos: Insumo[];
    requerimientos: Requerimiento[];
    cajas_abiertas: number[];
    cuentas: CuentaPago[];
    metodos: string[];
    detracciones: CodigoDetraccion[];
    retencion: { tasa: string; minimo: string } | null;
    hoy: string;
}

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'amber' | 'blue' | 'green' | 'red' }> = {
    borrador: { label: 'Borrador', variant: 'gray' },
    aprobada: { label: 'Aprobada', variant: 'blue' },
    enviada: { label: 'Enviada', variant: 'amber' },
    parcial: { label: 'Parcial', variant: 'amber' },
    recibida: { label: 'Recibida', variant: 'green' },
    anulada: { label: 'Anulada', variant: 'red' },
};

const fechaCorta = (s: string) => s.slice(8, 10) + '/' + s.slice(5, 7) + '/' + s.slice(0, 4);
const fechaHora = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const porRecibir = (o: Orden) => o.estado === 'enviada' || o.estado === 'parcial';
const pendiente = (d: Destino) => Math.max(0, Number(d.cantidad) - Number(d.recibida));

/** Lo pedido y lo recibido de la orden, en soles, para la barra de avance. */
function avance(o: Orden) {
    let pedido = 0;
    let llego = 0;
    for (const i of o.items ?? []) {
        for (const d of i.destinos ?? []) {
            pedido += Number(d.cantidad) * Number(i.costo);
            llego += Math.min(Number(d.recibida), Number(d.cantidad)) * Number(i.costo);
        }
    }
    return pedido > 0 ? llego / pedido : 0;
}

function sucursalesDe(o: Orden) {
    const vistas = new Map<number, string>();
    for (const i of o.items ?? []) {
        for (const d of i.destinos ?? []) vistas.set(d.sucursal_id, d.sucursal?.nombre ?? `Sucursal ${d.sucursal_id}`);
    }
    return [...vistas.entries()].map(([id, nombre]) => ({ id, nombre }));
}

export default function OrdenesCompraIndex(props: Props) {
    const { ordenes } = props;
    const puede = usePermisos();
    const [editando, setEditando] = useState<Orden | 'nueva' | null>(null);
    const [viendo, setViendo] = useState<number | null>(null);
    const [recibiendo, setRecibiendo] = useState<number | null>(null);
    const [anulando, setAnulando] = useState<Orden | null>(null);
    const [borrando, setBorrando] = useState<Orden | null>(null);
    const anulacion = useForm({ motivo: '' });
    const abierta = ordenes.find((o) => o.id === viendo) ?? null;
    const enRecepcion = ordenes.find((o) => o.id === recibiendo) ?? null;

    const grupo = (label: string, icono: unknown, tono: string, filtro: (o: Orden) => boolean) => {
        const n = ordenes.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: ordenes.length ? n / ordenes.length : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Órdenes', valor: ordenes.length, icono: ClipboardList, tono: 'modulo', todas: true },
            grupo('Borradores', FilePen, 'neutro', (o) => o.estado === 'borrador'),
            grupo('Por enviar', CircleCheck, 'modulo', (o) => o.estado === 'aprobada'),
            grupo('Por recibir', Truck, 'ambar', porRecibir),
            grupo('Recibidas', PackageCheck, 'verde', (o) => o.estado === 'recibida'),
            {
                label: 'Comprometido',
                valor: soles(ordenes.filter((o) => o.estado !== 'anulada').reduce((s, o) => s + Number(o.total), 0)),
                icono: ClipboardCheck,
                tono: 'neutro',
            },
        ],
    };

    function anular(e: FormEvent) {
        e.preventDefault();
        if (!anulando) return;
        anulacion.post(`/ordenes-compra/${anulando.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(null),
        });
    }

    const columnas = [
        {
            key: 'id',
            label: 'Orden',
            getSearchValue: (o: Orden) => `#${o.id} ${o.nota ?? ''}`,
            render: (o: Orden) => (
                <span
                    className={cn(
                        'inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900',
                        o.estado === 'anulada' && 'line-through opacity-60',
                    )}
                >
                    <ClipboardList className="h-4 w-4 shrink-0 text-primary-600" />
                    OC #{o.id}
                </span>
            ),
        },
        {
            key: 'fecha',
            label: 'Fecha',
            render: (o: Orden) => (
                <span className="whitespace-nowrap">
                    {fechaCorta(o.fecha)}
                    {o.entrega_en && (
                        <span className="block text-xs text-warm-500">entrega {fechaCorta(o.entrega_en)}</span>
                    )}
                </span>
            ),
        },
        {
            key: 'proveedor',
            label: 'Proveedor',
            getSearchValue: (o: Orden) => o.proveedor?.razon_social ?? '',
            render: (o: Orden) => <span className="whitespace-nowrap">{o.proveedor?.razon_social}</span>,
        },
        {
            key: 'sucursales',
            label: 'Sucursales',
            getSearchValue: (o: Orden) =>
                sucursalesDe(o)
                    .map((s) => s.nombre)
                    .join(', '),
            render: (o: Orden) => {
                const lista = sucursalesDe(o)
                    .map((s) => s.nombre)
                    .join(', ');
                return (
                    <span className="block max-w-56 truncate" title={lista}>
                        {lista}
                    </span>
                );
            },
        },
        {
            key: 'avance',
            label: 'Recibido',
            getSortValue: avance,
            render: (o: Orden) =>
                o.estado === 'borrador' || o.estado === 'aprobada' || o.estado === 'anulada' ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span className="flex items-center gap-2 whitespace-nowrap">
                        <span className="h-1.5 w-16 overflow-hidden rounded-full bg-slate-200">
                            <span
                                className="block h-full rounded-full bg-emerald-500"
                                style={{ width: `${Math.round(avance(o) * 100)}%` }}
                            />
                        </span>
                        {Math.round(avance(o) * 100)}%
                    </span>
                ),
        },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            getSortValue: (o: Orden) => Number(o.total),
            render: (o: Orden) => <span className="font-semibold whitespace-nowrap">{soles(o.total)}</span>,
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (o: Orden) => ESTADOS[o.estado].label,
            render: (o: Orden) => (
                <span title={o.motivo_anulacion ?? ''}>
                    <Badge variant={ESTADOS[o.estado].variant}>{ESTADOS[o.estado].label}</Badge>
                </span>
            ),
        },
        {
            type: 'actions',
            width: '170px',
            key: 'actions',
            label: 'Acciones',
            actions: (o: Orden) => (
                <>
                    <button aria-label="Ver" title="Ver" onClick={() => setViendo(o.id)} className={claseAccion('ver')}>
                        <Eye className="h-4 w-4" />
                    </button>
                    {o.estado === 'borrador' && puede('ordencompra.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => setEditando(o)}
                            className={claseAccion('editar')}
                        >
                            <Pencil className="h-4 w-4" />
                        </button>
                    )}
                    {porRecibir(o) && puede('ordencompra.recibir') && (
                        <button
                            aria-label="Recibir"
                            title="Recibir"
                            onClick={() => setRecibiendo(o.id)}
                            className={claseAccion('confirmar')}
                        >
                            <PackageCheck className="h-4 w-4" />
                        </button>
                    )}
                    <button
                        aria-label="Imprimir"
                        title="Imprimir"
                        onClick={() =>
                            abrirPdf({
                                titulo: `Orden de compra #${o.id}`,
                                formatos: [{ key: 'a4', label: 'A4', url: `/ordenes-compra/${o.id}/pdf` }],
                            })
                        }
                        className={claseAccion('imprimir')}
                    >
                        <FileText className="h-4 w-4" />
                    </button>
                    {(o.estado === 'aprobada' || o.estado === 'enviada') && puede('ordencompra.anular') && (
                        <button
                            aria-label="Anular"
                            title="Anular"
                            onClick={() => {
                                anulacion.reset();
                                anulacion.clearErrors();
                                setAnulando(o);
                            }}
                            className={claseAccion('anular')}
                        >
                            <Ban className="h-4 w-4" />
                        </button>
                    )}
                    {o.estado === 'borrador' && puede('ordencompra.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => setBorrando(o)}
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
        <AppLayout title="Órdenes de compra">
            <Head title="Órdenes de compra" />
            <PageHeader
                title="Órdenes de compra"
                actions={
                    puede('ordencompra.create') && (
                        <CreateButton onClick={() => setEditando('nueva')}>Nueva orden</CreateButton>
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={ordenes}
                    searchPlaceholder="Buscar por orden, proveedor o sucursal..."
                    onRowClick={(o: Orden) => setViendo(o.id)}
                    emptyMessage="Aún no hay órdenes de compra"
                />
            </ConResumen>

            {editando && (
                <FormOrden
                    {...props}
                    orden={editando === 'nueva' ? null : editando}
                    onClose={() => setEditando(null)}
                />
            )}
            {abierta && (
                <Detalle
                    orden={abierta}
                    onClose={() => setViendo(null)}
                    onRecibir={() => {
                        setViendo(null);
                        setRecibiendo(abierta.id);
                    }}
                />
            )}
            {enRecepcion && <Recibir {...props} orden={enRecepcion} onClose={() => setRecibiendo(null)} />}

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title={`Anular OC #${anulando?.id ?? ''}`}
                size="sm"
                mensaje="Los requerimientos que consolida vuelven a estar aprobados."
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-anular-orden" loading={anulacion.processing}>
                            Anular
                        </Button>
                    </>
                }
            >
                <form id="form-anular-orden" onSubmit={anular}>
                    <Input
                        label="Motivo"
                        placeholder="El proveedor no tiene stock…"
                        value={anulacion.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => anulacion.setData('motivo', e.target.value)}
                        error={anulacion.errors.motivo}
                        autoFocus
                    />
                </form>
            </Modal>

            <Modal
                open={borrando !== null}
                onClose={() => setBorrando(null)}
                title={`Eliminar OC #${borrando?.id ?? ''}`}
                size="sm"
                mensaje="El borrador se elimina y sus requerimientos vuelven a estar aprobados."
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setBorrando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                borrando &&
                                router.delete(`/ordenes-compra/${borrando.id}`, {
                                    preserveScroll: true,
                                    onSuccess: () => setBorrando(null),
                                })
                            }
                        >
                            Eliminar
                        </Button>
                    </>
                }
            >
                {null}
            </Modal>
        </AppLayout>
    );
}

interface LineaDestino {
    sucursal_id: number;
    cantidad: string;
}

interface Linea {
    insumo_id: number;
    costo: string;
    destinos: LineaDestino[];
}

const lineaVacia = (): Linea => ({ insumo_id: 0, costo: '', destinos: [{ sucursal_id: 0, cantidad: '' }] });
const pedida = (i: Requerimiento['items'][number]) => Number(i.cantidad_aprobada ?? i.cantidad);

/** Junta lo que piden los requerimientos: un ítem por insumo con lo de cada sucursal. */
function consolidar(elegidos: Requerimiento[], insumos: Insumo[]): Linea[] {
    const lineas: Linea[] = [];
    for (const req of elegidos) {
        for (const i of req.items) {
            if (!i.insumo_id || pedida(i) <= 0) continue;
            let linea = lineas.find((l) => l.insumo_id === i.insumo_id);
            if (!linea) {
                const costo = Number(i.costo) || Number(insumos.find((x) => x.id === i.insumo_id)?.costo) || 0;
                linea = { insumo_id: i.insumo_id, costo: costo ? String(costo) : '', destinos: [] };
                lineas.push(linea);
            }
            const destino = linea.destinos.find((d) => d.sucursal_id === req.sucursal_id);
            if (destino) destino.cantidad = String(Number(destino.cantidad) + pedida(i));
            else linea.destinos.push({ sucursal_id: req.sucursal_id, cantidad: String(pedida(i)) });
        }
    }
    return lineas;
}

function FormOrden({
    orden,
    sucursales,
    proveedores,
    insumos,
    requerimientos,
    onClose,
}: Props & { orden: Orden | null; onClose: () => void }) {
    const [pestana, setPestana] = useState<'orden' | 'requerimientos'>('orden');
    const form = useForm({
        proveedor_id: (orden?.proveedor_id ?? '') as number | '',
        condicion: (orden?.condicion ?? 'credito') as Condicion,
        entrega_en: orden?.entrega_en ?? '',
        nota: orden?.nota ?? '',
        requerimientos: [] as number[],
        items: (orden?.items?.map((i) => ({
            insumo_id: i.insumo_id,
            costo: String(Number(i.costo)),
            destinos: (i.destinos ?? []).map((d) => ({
                sucursal_id: d.sucursal_id,
                cantidad: String(Number(d.cantidad)),
            })),
        })) ?? [lineaVacia()]) as Linea[],
    });
    const d = form.data;
    const errores = form.errors as Record<string, string>;
    const total = d.items.reduce(
        (t, l) => t + l.destinos.reduce((s, x) => s + Number(x.cantidad || 0), 0) * Number(l.costo || 0),
        0,
    );
    const nombreSucursal = (id: number) => sucursales.find((s) => s.id === id)?.nombre ?? `Sucursal ${id}`;

    const cambiar = (n: number, cambio: Partial<Linea>) =>
        form.setData(
            'items',
            d.items.map((l, i) => {
                if (i !== n) return l;
                const nueva = { ...l, ...cambio };
                const insumo = insumos.find((x) => x.id === cambio.insumo_id);
                if (insumo && !l.costo) nueva.costo = String(Number(insumo.costo) || '');
                return nueva;
            }),
        );
    const cambiarDestino = (n: number, m: number, cambio: Partial<LineaDestino>) =>
        cambiar(n, { destinos: d.items[n].destinos.map((x, j) => (j === m ? { ...x, ...cambio } : x)) });

    function elegirRequerimiento(id: number) {
        const elegidos = d.requerimientos.includes(id)
            ? d.requerimientos.filter((x) => x !== id)
            : [...d.requerimientos, id];
        const lineas = consolidar(
            requerimientos.filter((r) => elegidos.includes(r.id)),
            insumos,
        );
        form.setData({ ...d, requerimientos: elegidos, items: lineas.length ? lineas : [lineaVacia()] });
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            proveedor_id: x.proveedor_id || null,
            condicion: x.condicion,
            entrega_en: x.entrega_en || null,
            nota: x.nota || null,
            requerimientos: x.requerimientos,
            items: x.items.map((l) => ({
                insumo_id: l.insumo_id,
                costo: l.costo || null,
                destinos: l.destinos.map((dd) => ({ sucursal_id: dd.sucursal_id, cantidad: dd.cantidad || '0' })),
            })),
        }));
        const opciones = { preserveScroll: true, onSuccess: onClose };
        if (orden) form.put(`/ordenes-compra/${orden.id}`, opciones);
        else form.post('/ordenes-compra', opciones);
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={orden ? `Editar OC #${orden.id}` : 'Nueva orden de compra'}
            size="3xl"
            footer={
                <>
                    <span className="mr-auto text-sm text-warm-500">
                        Total <strong className="text-lg text-warm-900">{soles(total)}</strong>
                    </span>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-orden" loading={form.processing}>
                        Guardar borrador
                    </Button>
                </>
            }
        >
            <form id="form-orden" onSubmit={guardar} className="space-y-4">
                {!orden && (
                    <PestanasModal
                        items={[
                            { key: 'orden', label: 'Orden', icon: ClipboardList },
                            {
                                key: 'requerimientos',
                                label: 'Consolidar requerimientos',
                                icon: ClipboardCheck,
                                badge: d.requerimientos.length || null,
                            },
                        ]}
                        value={pestana}
                        onChange={setPestana}
                    />
                )}
                {errores.orden && <Alert variant="error">{errores.orden}</Alert>}
                {errores.requerimientos && <Alert variant="error">{errores.requerimientos}</Alert>}

                {pestana === 'requerimientos' ? (
                    <div className="space-y-2">
                        {requerimientos.length === 0 && (
                            <p className="py-6 text-center text-sm text-warm-500">No hay requerimientos aprobados</p>
                        )}
                        {requerimientos.map((r) => {
                            const elegido = d.requerimientos.includes(r.id);
                            return (
                                <label
                                    key={r.id}
                                    className={cn(
                                        'flex cursor-pointer items-start gap-3 rounded-xl border p-3 text-sm transition',
                                        elegido ? 'border-primary-600/50 bg-primary-600/5' : 'border-slate-200',
                                    )}
                                >
                                    <input
                                        type="checkbox"
                                        className="mt-0.5"
                                        checked={elegido}
                                        onChange={() => elegirRequerimiento(r.id)}
                                    />
                                    <span className="min-w-0 flex-1">
                                        <span className="font-semibold text-warm-900">
                                            #{r.id} · {nombreSucursal(r.sucursal_id)}
                                        </span>
                                        {r.prioridad === 'urgente' && (
                                            <Badge variant="red" className="ml-2">
                                                Urgente
                                            </Badge>
                                        )}
                                        <span className="block text-warm-500">
                                            {r.items
                                                .map((i) => `${cantidadTexto(pedida(i))} ${i.unidad} ${i.descripcion}`)
                                                .join(', ')}
                                        </span>
                                    </span>
                                </label>
                            );
                        })}
                    </div>
                ) : (
                    <>
                        <div className="grid grid-cols-4 gap-3">
                            <div className="col-span-2">
                                <SearchSelect
                                    label="Proveedor"
                                    value={d.proveedor_id}
                                    onChange={(id: number) => form.setData('proveedor_id', id ? Number(id) : '')}
                                    placeholder="Elige el proveedor"
                                    error={errores.proveedor_id}
                                    options={proveedores.map((p) => ({
                                        value: p.id,
                                        label: p.razon_social,
                                        detalle: p.num_doc ?? undefined,
                                    }))}
                                />
                            </div>
                            <div>
                                <span className="mb-1 block text-sm font-medium text-warm-700">Condición</span>
                                <div className="grid grid-cols-2 gap-1 rounded-lg border border-slate-200 p-1">
                                    {(['contado', 'credito'] as const).map((c) => (
                                        <button
                                            key={c}
                                            type="button"
                                            aria-pressed={d.condicion === c}
                                            onClick={() => form.setData('condicion', c)}
                                            className={cn(
                                                'cursor-pointer rounded-md py-1.5 text-sm font-semibold transition',
                                                d.condicion === c
                                                    ? 'bg-primary-600 text-white'
                                                    : 'text-slate-600 hover:bg-slate-100',
                                            )}
                                        >
                                            {c === 'contado' ? 'Contado' : 'Crédito'}
                                        </button>
                                    ))}
                                </div>
                            </div>
                            <Input
                                label="Entrega"
                                type="date"
                                opcional
                                value={d.entrega_en}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    form.setData('entrega_en', e.target.value)
                                }
                                error={errores.entrega_en}
                            />
                        </div>

                        {errores.items && <Alert variant="error">{errores.items}</Alert>}
                        <div className="space-y-2">
                            {d.items.map((l, n) => {
                                const insumo = insumos.find((i) => i.id === l.insumo_id);
                                const cantidad = l.destinos.reduce((s, x) => s + Number(x.cantidad || 0), 0);
                                return (
                                    <div key={n} className="rounded-xl border border-slate-200 p-3">
                                        <div className="grid grid-cols-[1fr_8rem_7rem_auto] items-start gap-2">
                                            <SearchSelect
                                                label="Insumo"
                                                value={l.insumo_id || ''}
                                                onChange={(id: number) => cambiar(n, { insumo_id: Number(id) || 0 })}
                                                placeholder="Busca un insumo…"
                                                error={errores[`items.${n}.insumo_id`]}
                                                options={insumos.map((i) => ({
                                                    value: i.id,
                                                    label: i.nombre,
                                                    detalle: i.unidad,
                                                }))}
                                            />
                                            <Input
                                                label="Precio unit."
                                                type="number"
                                                step="0.0001"
                                                min="0"
                                                icon={null}
                                                value={l.costo}
                                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                    cambiar(n, { costo: e.target.value })
                                                }
                                                error={errores[`items.${n}.costo`]}
                                            />
                                            <div>
                                                <span className="mb-1 block text-sm font-medium text-warm-700">
                                                    Subtotal
                                                </span>
                                                <p className="py-2 text-right font-semibold text-warm-900">
                                                    {soles(cantidad * Number(l.costo || 0))}
                                                </p>
                                            </div>
                                            <button
                                                type="button"
                                                aria-label="Quitar insumo"
                                                disabled={d.items.length === 1}
                                                onClick={() =>
                                                    form.setData(
                                                        'items',
                                                        d.items.filter((_, j) => j !== n),
                                                    )
                                                }
                                                className="mt-7 flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600 disabled:cursor-not-allowed disabled:opacity-40"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </button>
                                        </div>
                                        {errores[`items.${n}.destinos`] && (
                                            <p className="mt-1 text-xs text-red-600">
                                                {errores[`items.${n}.destinos`]}
                                            </p>
                                        )}
                                        <div className="mt-2 space-y-1.5 border-l-2 border-slate-100 pl-3">
                                            {l.destinos.map((x, m) => (
                                                <div
                                                    key={m}
                                                    className="grid grid-cols-[1fr_9rem_auto] items-start gap-2"
                                                >
                                                    <SearchSelect
                                                        value={x.sucursal_id || ''}
                                                        onChange={(id: number) =>
                                                            cambiarDestino(n, m, { sucursal_id: Number(id) || 0 })
                                                        }
                                                        placeholder="Sucursal"
                                                        error={errores[`items.${n}.destinos.${m}.sucursal_id`]}
                                                        options={sucursales
                                                            .filter(
                                                                (s) =>
                                                                    s.id === x.sucursal_id ||
                                                                    !l.destinos.some((o) => o.sucursal_id === s.id),
                                                            )
                                                            .map((s) => ({ value: s.id, label: s.nombre }))}
                                                    />
                                                    <Input
                                                        type="number"
                                                        step="0.001"
                                                        min="0"
                                                        icon={null}
                                                        aria-label="Cantidad"
                                                        placeholder={`Cantidad${insumo ? ` (${insumo.unidad})` : ''}`}
                                                        value={x.cantidad}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            cambiarDestino(n, m, { cantidad: e.target.value })
                                                        }
                                                        error={errores[`items.${n}.destinos.${m}.cantidad`]}
                                                    />
                                                    <button
                                                        type="button"
                                                        aria-label="Quitar sucursal"
                                                        disabled={l.destinos.length === 1}
                                                        onClick={() =>
                                                            cambiar(n, {
                                                                destinos: l.destinos.filter((_, j) => j !== m),
                                                            })
                                                        }
                                                        className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600 disabled:cursor-not-allowed disabled:opacity-40"
                                                    >
                                                        <X className="h-4 w-4" />
                                                    </button>
                                                </div>
                                            ))}
                                            {l.destinos.length < sucursales.length && (
                                                <button
                                                    type="button"
                                                    onClick={() =>
                                                        cambiar(n, {
                                                            destinos: [...l.destinos, { sucursal_id: 0, cantidad: '' }],
                                                        })
                                                    }
                                                    className="inline-flex cursor-pointer items-center gap-1 text-xs font-semibold text-primary-700 hover:underline"
                                                >
                                                    <Plus className="h-3.5 w-3.5" />
                                                    Otra sucursal
                                                </button>
                                            )}
                                        </div>
                                    </div>
                                );
                            })}
                        </div>

                        <Button
                            type="button"
                            variant="secondary"
                            onClick={() => form.setData('items', [...d.items, lineaVacia()])}
                        >
                            <Plus className="h-4 w-4" />
                            Agregar insumo
                        </Button>

                        <Input
                            label="Nota"
                            opcional
                            maxLength={255}
                            placeholder="Entregar en horario de mañana…"
                            value={d.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                            error={errores.nota}
                        />
                    </>
                )}
            </form>
        </Modal>
    );
}

function Paso({ titulo, quien, cuando }: { titulo: string; quien?: string; cuando: string | null }) {
    if (!cuando) return null;
    return (
        <li className="relative pl-5">
            <span className="absolute top-1.5 left-0 h-2 w-2 rounded-full bg-primary-600" />
            <span className="font-semibold text-warm-900">{titulo}</span>{' '}
            <span className="text-warm-500">
                · {quien ?? '—'} · {fechaHora(cuando)}
            </span>
        </li>
    );
}

function Detalle({ orden: o, onClose, onRecibir }: { orden: Orden; onClose: () => void; onRecibir: () => void }) {
    const puede = usePermisos();
    const paso = useForm({});
    const errores = paso.errors as Record<string, string>;
    const items = o.items ?? [];
    const sucursales = sucursalesDe(o);

    const accion = (ruta: string) => paso.post(`/ordenes-compra/${o.id}/${ruta}`, { preserveScroll: true });

    let botones: ReactNode = null;
    if (o.estado === 'borrador' && puede('ordencompra.aprobar')) {
        botones = (
            <Button loading={paso.processing} onClick={() => accion('aprobacion')}>
                <CircleCheck className="h-4 w-4" />
                Aprobar
            </Button>
        );
    } else if (o.estado === 'aprobada' && puede('ordencompra.edit')) {
        botones = (
            <Button loading={paso.processing} onClick={() => accion('envio')}>
                <Send className="h-4 w-4" />
                Marcar enviada
            </Button>
        );
    } else if (porRecibir(o) && puede('ordencompra.recibir')) {
        botones = (
            <Button onClick={onRecibir}>
                <PackageCheck className="h-4 w-4" />
                Registrar recepción
            </Button>
        );
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={`Orden de compra #${o.id}`}
            size="3xl"
            footer={
                <>
                    <Button
                        variant="secondary"
                        className="mr-auto"
                        onClick={() =>
                            abrirPdf({
                                titulo: `Orden de compra #${o.id}`,
                                formatos: [{ key: 'a4', label: 'A4', url: `/ordenes-compra/${o.id}/pdf` }],
                            })
                        }
                    >
                        <FileText className="h-4 w-4" />
                        Imprimir
                    </Button>
                    <Button variant="secondary" onClick={onClose}>
                        Cerrar
                    </Button>
                    {botones}
                </>
            }
        >
            <div className="space-y-4">
                <div className="flex flex-wrap items-center gap-2 text-sm">
                    <Badge variant={ESTADOS[o.estado].variant}>{ESTADOS[o.estado].label}</Badge>
                    <span className="font-semibold text-warm-900">{o.proveedor?.razon_social}</span>
                    <span className="text-warm-500">
                        · {o.condicion === 'credito' ? 'Crédito' : 'Contado'}
                        {o.entrega_en && ` · entrega ${fechaCorta(o.entrega_en)}`}
                    </span>
                    {(o.requerimientos ?? []).map((r) => (
                        <Badge key={r.id} variant="blue">
                            Req. #{r.id}
                        </Badge>
                    ))}
                    <span className="ml-auto text-warm-600">
                        Total: <strong>{soles(o.total)}</strong>
                    </span>
                </div>
                {o.nota && <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-warm-700">“{o.nota}”</p>}
                {o.estado === 'anulada' && o.motivo_anulacion && (
                    <Alert variant="error">Anulada: {o.motivo_anulacion}</Alert>
                )}
                {errores.orden && <Alert variant="error">{errores.orden}</Alert>}

                {sucursales.map((s) => {
                    const filas = items.flatMap((i) =>
                        (i.destinos ?? []).filter((d) => d.sucursal_id === s.id).map((d) => ({ i, d })),
                    );
                    const falta = filas.reduce((t, { i, d }) => t + pendiente(d) * Number(i.costo), 0);
                    return (
                        <div key={s.id} className="rounded-xl border border-slate-200">
                            <div className="flex items-center justify-between border-b border-slate-100 px-3 py-2 text-sm">
                                <span className="font-semibold text-warm-900">{s.nombre}</span>
                                {o.estado !== 'borrador' && o.estado !== 'anulada' && (
                                    <span className={cn(falta > 0 ? 'text-amber-700' : 'text-emerald-700')}>
                                        {falta > 0 ? `Falta ${soles(falta)}` : 'Todo recibido'}
                                    </span>
                                )}
                            </div>
                            <table className="w-full text-sm">
                                <thead>
                                    <tr className="text-left text-xs text-warm-500">
                                        <th className="px-3 py-1.5 font-semibold">Insumo</th>
                                        <th className="px-3 py-1.5 text-right font-semibold">Pedido</th>
                                        <th className="px-3 py-1.5 text-right font-semibold">Precio</th>
                                        <th className="px-3 py-1.5 text-right font-semibold">Recibido</th>
                                        <th className="px-3 py-1.5 text-right font-semibold">Pendiente</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {filas.map(({ i, d }) => (
                                        <tr key={d.id} className="border-t border-slate-100">
                                            <td className="px-3 py-1.5 font-medium text-warm-900">{i.descripcion}</td>
                                            <td className="px-3 py-1.5 text-right whitespace-nowrap">
                                                {cantidadTexto(d.cantidad)} {i.unidad}
                                            </td>
                                            <td className="px-3 py-1.5 text-right whitespace-nowrap">
                                                {soles(i.costo)}
                                            </td>
                                            <td className="px-3 py-1.5 text-right whitespace-nowrap">
                                                {cantidadTexto(d.recibida)} {i.unidad}
                                            </td>
                                            <td
                                                className={cn(
                                                    'px-3 py-1.5 text-right whitespace-nowrap',
                                                    pendiente(d) > 0 && 'font-semibold text-amber-700',
                                                )}
                                            >
                                                {pendiente(d) > 0 ? `${cantidadTexto(pendiente(d))} ${i.unidad}` : '—'}
                                            </td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    );
                })}

                {(o.recepciones ?? []).length > 0 && (
                    <div>
                        <h3 className="mb-1.5 text-sm font-semibold text-warm-900">Recepciones</h3>
                        <ul className="space-y-1 text-sm">
                            {(o.recepciones ?? []).map((r) => (
                                <li key={r.id} className="flex flex-wrap items-center gap-2">
                                    <PackageCheck className="h-4 w-4 text-emerald-600" />
                                    <span className="font-medium text-warm-900">{r.sucursal?.nombre}</span>
                                    <span className="text-warm-500">
                                        · {fechaHora(r.created_at)} · {r.user?.name}
                                    </span>
                                    {r.compra && (
                                        <span
                                            className={cn(r.compra.estado === 'anulada' && 'line-through opacity-60')}
                                        >
                                            Compra #{r.compra.id} ·{' '}
                                            {DOCS_COMPRA[r.compra.tipo_doc] ?? r.compra.tipo_doc}
                                            {r.compra.numero && ` ${r.compra.numero}`} · {soles(r.compra.total)}
                                        </span>
                                    )}
                                    {r.compra?.estado === 'anulada' && <Badge variant="red">Anulada</Badge>}
                                </li>
                            ))}
                        </ul>
                    </div>
                )}

                <ol className="space-y-1.5 border-t border-slate-100 pt-3 text-sm">
                    <Paso titulo="Creó" quien={o.user?.name} cuando={o.created_at} />
                    <Paso titulo="Aprobó" quien={o.aprobador?.name} cuando={o.aprobado_en} />
                    <Paso titulo="Envió" quien={o.enviador?.name} cuando={o.enviado_en} />
                    <Paso titulo="Anuló" quien={o.anulador?.name} cuando={o.anulado_en} />
                </ol>
            </div>
        </Modal>
    );
}

interface LineaRecibida {
    destino_id: number;
    cantidad: string;
    costo: string;
    vence_en: string;
    codigo: string;
}

function Recibir({
    orden: o,
    sucursales,
    cajas_abiertas,
    cuentas,
    metodos,
    detracciones,
    retencion,
    hoy,
    onClose,
}: Props & { orden: Orden; onClose: () => void }) {
    const disponibles = sucursalesDe(o).filter(
        (s) =>
            sucursales.some((x) => x.id === s.id) &&
            (o.items ?? []).some((i) => (i.destinos ?? []).some((d) => d.sucursal_id === s.id && pendiente(d) > 0)),
    );
    const lineasDe = (sucursalId: number): LineaRecibida[] =>
        (o.items ?? []).flatMap((i) =>
            (i.destinos ?? [])
                .filter((d) => d.sucursal_id === sucursalId && pendiente(d) > 0)
                .map((d) => ({
                    destino_id: d.id,
                    cantidad: String(pendiente(d)),
                    costo: String(Number(i.costo)),
                    vence_en: '',
                    codigo: '',
                })),
        );
    const primera = disponibles[0]?.id ?? 0;
    const form = useForm({
        sucursal_id: primera,
        tipo_doc: 'factura',
        numero: '',
        fecha: hoy,
        condicion: o.condicion,
        vence_en: '',
        metodo: 'efectivo',
        desde_caja: false,
        cuenta_id: '' as number | '',
        operacion: '',
        partes: [] as Parte[],
        nota: '',
        igv: '',
        detraccion_codigo: '',
        detraccion_porcentaje: '',
        items: lineasDe(primera),
    });
    const d = form.data;
    const errores = form.errors as Record<string, string>;
    const cajaAbierta = cajas_abiertas.includes(d.sucursal_id);
    const factura = d.tipo_doc === 'factura';
    const total = d.items.reduce((t, l) => t + Number(l.cantidad || 0) * Number(l.costo || 0), 0);
    const codigo = factura ? detracciones.find((c) => c.codigo === d.detraccion_codigo) : undefined;
    const pct = Number(d.detraccion_porcentaje || codigo?.porcentaje || 0);
    const montoDetraccion = codigo && total > Number(codigo.minimo) ? Math.round((total * pct) / 100) : 0;
    const proveedor = o.proveedor;
    const retiene =
        retencion !== null &&
        factura &&
        !codigo &&
        proveedor?.tipo_doc === 'ruc' &&
        !proveedor.exento_retencion &&
        total > Number(retencion.minimo);
    const montoRetencion = retiene ? Math.round(total * Number(retencion.tasa)) / 100 : 0;
    const neto = total - montoDetraccion - montoRetencion;

    const destino = (id: number) => {
        for (const i of o.items ?? []) {
            const x = (i.destinos ?? []).find((dd) => dd.id === id);
            if (x) return { item: i, destino: x };
        }
        return null;
    };
    const cambiar = (n: number, cambio: Partial<LineaRecibida>) =>
        form.setData(
            'items',
            d.items.map((l, i) => (i === n ? { ...l, ...cambio } : l)),
        );

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            sucursal_id: x.sucursal_id,
            tipo_doc: x.tipo_doc,
            numero: x.numero || null,
            fecha: x.fecha || null,
            condicion: x.condicion,
            vence_en: x.condicion === 'credito' && x.vence_en ? x.vence_en : null,
            ...(x.condicion === 'contado'
                ? pagoParaEnviar(x, cajaAbierta)
                : { metodo: null, desde_caja: false, cuenta_id: null, operacion: null, pagos: [] }),
            nota: x.nota || null,
            igv: factura && x.igv ? x.igv : null,
            detraccion_codigo: factura && x.detraccion_codigo ? x.detraccion_codigo : null,
            detraccion_porcentaje:
                factura && x.detraccion_codigo && x.detraccion_porcentaje ? x.detraccion_porcentaje : null,
            items: x.items.map((l) => ({
                destino_id: l.destino_id,
                cantidad: l.cantidad || '0',
                costo: l.costo || null,
                vence_en: l.vence_en || null,
                codigo: l.codigo || null,
            })),
        }));
        form.post(`/ordenes-compra/${o.id}/recepciones`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={`Recepción · OC #${o.id}`}
            size="3xl"
            footer={
                <>
                    <span className="mr-auto text-sm text-warm-500">
                        Total <strong className="text-lg text-warm-900">{soles(total)}</strong>
                        {neto !== total && (
                            <>
                                {' '}
                                · al proveedor <strong className="text-warm-900">{soles(neto)}</strong>
                            </>
                        )}
                    </span>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button
                        type="submit"
                        form="form-recepcion-orden"
                        loading={form.processing}
                        disabled={disponibles.length === 0}
                    >
                        <PackageCheck className="h-4 w-4" />
                        Registrar recepción
                    </Button>
                </>
            }
        >
            {disponibles.length === 0 ? (
                <p className="py-6 text-center text-sm text-warm-500">No hay nada pendiente en tus sucursales</p>
            ) : (
                <form id="form-recepcion-orden" onSubmit={guardar} className="space-y-4">
                    {errores.orden && <Alert variant="error">{errores.orden}</Alert>}
                    <div className="grid grid-cols-4 gap-3">
                        <div className="col-span-2">
                            <SearchSelect
                                label="Llegó a"
                                value={d.sucursal_id || ''}
                                onChange={(id: number) =>
                                    form.setData({ ...d, sucursal_id: Number(id), items: lineasDe(Number(id)) })
                                }
                                error={errores.sucursal_id}
                                options={disponibles.map((s) => ({ value: s.id, label: s.nombre }))}
                            />
                        </div>
                        <Select
                            label="Comprobante"
                            icon={null}
                            value={d.tipo_doc}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo_doc', e.target.value)}
                            error={errores.tipo_doc}
                            options={Object.entries(DOCS_COMPRA).map(([value, label]) => ({ value, label }))}
                        />
                        <Input
                            label="Número"
                            opcional={!factura}
                            placeholder="F001-123"
                            value={d.numero}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('numero', e.target.value)}
                            error={errores.numero}
                        />
                        <Input
                            label="Fecha"
                            type="date"
                            max={hoy}
                            value={d.fecha}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('fecha', e.target.value)}
                            error={errores.fecha}
                        />
                        <div>
                            <span className="mb-1 block text-sm font-medium text-warm-700">Condición</span>
                            <div className="grid grid-cols-2 gap-1 rounded-lg border border-slate-200 p-1">
                                {(['contado', 'credito'] as const).map((c) => (
                                    <button
                                        key={c}
                                        type="button"
                                        aria-pressed={d.condicion === c}
                                        onClick={() => form.setData('condicion', c)}
                                        className={cn(
                                            'cursor-pointer rounded-md py-1.5 text-sm font-semibold transition',
                                            d.condicion === c
                                                ? 'bg-primary-600 text-white'
                                                : 'text-slate-600 hover:bg-slate-100',
                                        )}
                                    >
                                        {c === 'contado' ? 'Contado' : 'Crédito'}
                                    </button>
                                ))}
                            </div>
                        </div>
                        {d.condicion === 'contado' ? (
                            <PagoEnPartes
                                className={d.partes.length > 0 ? 'col-span-4' : 'col-span-2'}
                                datos={d}
                                onCambiar={(c) => form.setData((x) => ({ ...x, ...c }))}
                                total={neto}
                                metodos={metodos}
                                cajaAbierta={cajaAbierta}
                                cuentas={cuentas}
                                errores={errores}
                            />
                        ) : (
                            <div className="col-span-2">
                                <Input
                                    label="Vence"
                                    type="date"
                                    opcional
                                    value={d.vence_en}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        form.setData('vence_en', e.target.value)
                                    }
                                    error={errores.vence_en}
                                />
                                {!d.vence_en && proveedor && proveedor.dias_credito > 0 && (
                                    <p className="mt-1 text-xs text-warm-500">
                                        Vacío: {proveedor.dias_credito} días de crédito del proveedor.
                                    </p>
                                )}
                            </div>
                        )}
                    </div>
                    {factura && (
                        <div className="grid grid-cols-4 gap-3">
                            <Input
                                label="IGV"
                                opcional
                                type="number"
                                step="0.01"
                                min="0"
                                placeholder={(total - total / 1.18).toFixed(2)}
                                value={d.igv}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('igv', e.target.value)}
                                error={errores.igv}
                            />
                            <div className="col-span-2">
                                <Select
                                    label="Detracción"
                                    icon={null}
                                    value={d.detraccion_codigo}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        form.setData((x) => ({
                                            ...x,
                                            detraccion_codigo: e.target.value,
                                            detraccion_porcentaje: '',
                                        }))
                                    }
                                    error={errores.detraccion_codigo}
                                    options={[
                                        { value: '', label: 'No sujeta' },
                                        ...detracciones.map((c) => ({
                                            value: c.codigo,
                                            label: `${c.codigo} · ${c.descripcion} (${Number(c.porcentaje)}%)`,
                                        })),
                                    ]}
                                />
                            </div>
                            {codigo ? (
                                <Input
                                    label="%"
                                    type="number"
                                    step="0.01"
                                    min="0"
                                    max="100"
                                    placeholder={String(Number(codigo.porcentaje))}
                                    value={d.detraccion_porcentaje}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        form.setData('detraccion_porcentaje', e.target.value)
                                    }
                                    error={errores.detraccion_porcentaje}
                                />
                            ) : (
                                <div />
                            )}
                        </div>
                    )}

                    {errores.items && <Alert variant="error">{errores.items}</Alert>}
                    <div className="space-y-2">
                        {d.items.map((l, n) => {
                            const x = destino(l.destino_id);
                            if (!x) return null;
                            const perecible = x.item.insumo?.perecible ?? false;
                            return (
                                <div
                                    key={l.destino_id}
                                    className="grid grid-cols-[1fr_7rem_7rem_9rem_7rem] items-start gap-2 rounded-xl border border-slate-200 p-3"
                                >
                                    <div>
                                        <span className="mb-1 block text-sm font-medium text-warm-700">
                                            {x.item.descripcion}
                                        </span>
                                        <p className="py-2 text-xs text-warm-500">
                                            Falta {cantidadTexto(pendiente(x.destino))} {x.item.unidad}
                                        </p>
                                    </div>
                                    <Input
                                        label={`Llegó (${x.item.unidad})`}
                                        type="number"
                                        step="0.001"
                                        min="0"
                                        max={pendiente(x.destino)}
                                        icon={null}
                                        value={l.cantidad}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(n, { cantidad: e.target.value })
                                        }
                                        error={errores[`items.${n}.cantidad`] ?? errores[`items.${n}.destino_id`]}
                                    />
                                    <Input
                                        label="Costo unit."
                                        type="number"
                                        step="0.0001"
                                        min="0"
                                        icon={null}
                                        value={l.costo}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(n, { costo: e.target.value })
                                        }
                                        error={errores[`items.${n}.costo`]}
                                    />
                                    <Input
                                        label="Vence"
                                        type="date"
                                        min={hoy}
                                        opcional={!perecible}
                                        value={l.vence_en}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(n, { vence_en: e.target.value })
                                        }
                                        error={errores[`items.${n}.vence_en`]}
                                    />
                                    <Input
                                        label="Lote"
                                        opcional
                                        placeholder="L-2412"
                                        value={l.codigo}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(n, { codigo: e.target.value })
                                        }
                                        error={errores[`items.${n}.codigo`]}
                                    />
                                </div>
                            );
                        })}
                    </div>

                    <Input
                        label="Nota"
                        opcional
                        maxLength={200}
                        value={d.nota}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                        error={errores.nota}
                    />
                </form>
            )}
        </Modal>
    );
}

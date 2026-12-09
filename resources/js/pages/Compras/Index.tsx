import { Head, router, useForm } from '@inertiajs/react';
import {
    Ban,
    CalendarClock,
    CircleDollarSign,
    Eye,
    FileText,
    Landmark,
    Plus,
    ReceiptText,
    ShoppingCart,
    Trash2,
    Wallet,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import FuentePago, { fuente, type CuentaPago } from '@/components/FuentePago';
import PagoEnPartes, { pagoParaEnviar, type Parte } from '@/components/PagoEnPartes';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { DOCS_COMPRA, METODOS, soles } from '@/lib/compras';
import { UNIDADES, cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

interface Proveedor {
    id: number;
    tipo_doc: string;
    razon_social: string;
    num_doc: string | null;
    dias_credito: number;
    exento_retencion: boolean;
}

interface CodigoDetraccion {
    codigo: string;
    descripcion: string;
    porcentaje: string;
    minimo: string;
}

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
    perecible: boolean;
    costo: string;
}

interface Item {
    id: number;
    insumo_id: number | null;
    descripcion: string;
    unidad: string;
    cantidad: string;
    costo: string;
    subtotal: string;
    activo_id: number | null;
}

interface Pago {
    id: number;
    metodo: string;
    monto: string;
    caja_movimiento_id: number | null;
    nota: string | null;
    created_at: string;
    user?: { name: string } | null;
}

interface Compra {
    id: number;
    proveedor_id: number | null;
    requerimiento_id: number | null;
    tipo_doc: string;
    numero: string | null;
    fecha: string;
    condicion: 'contado' | 'credito';
    vence_en: string | null;
    total: string;
    igv: string | null;
    pagado: string;
    detraccion_codigo: string | null;
    detraccion_porcentaje: string | null;
    detraccion_monto: string;
    detraccion_constancia: string | null;
    detraccion_fecha: string | null;
    retencion_porcentaje: string | null;
    retencion_monto: string;
    retencion_comprobante: string | null;
    retencion_fecha: string | null;
    estado: 'registrada' | 'anulada';
    nota: string | null;
    motivo_anulacion: string | null;
    proveedor?: Proveedor | null;
    user?: { name: string } | null;
    items?: Item[] | null;
    pagos?: Pago[] | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    compras: Compra[];
    proveedores: Proveedor[];
    insumos: Insumo[];
    caja_abierta: boolean;
    cuentas: CuentaPago[];
    unidades: string[];
    metodos: string[];
    hoy: string;
    detracciones: CodigoDetraccion[];
    retencion: { tasa: string; minimo: string } | null;
}

type Situacion = 'pagada' | 'por_pagar' | 'vencida' | 'anulada';

const SITUACION: Record<Situacion, { label: string; variant: 'green' | 'amber' | 'red' | 'gray' }> = {
    pagada: { label: 'Pagada', variant: 'green' },
    por_pagar: { label: 'Por pagar', variant: 'amber' },
    vencida: { label: 'Vencida', variant: 'red' },
    anulada: { label: 'Anulada', variant: 'gray' },
};

const OTRO = -1;
/** Al proveedor se le paga el total sin la detracción ni la retención. */
const neto = (c: Compra) => Number(c.total) - Number(c.detraccion_monto) - Number(c.retencion_monto);
const debe = (c: Compra) => (c.estado === 'anulada' ? 0 : neto(c) - Number(c.pagado));
const detraccionPendiente = (c: Compra) =>
    c.estado !== 'anulada' && Number(c.detraccion_monto) > 0 && !c.detraccion_constancia;
const fechaCorta = (s: string) => s.slice(8, 10) + '/' + s.slice(5, 7) + '/' + s.slice(0, 4);
const fechaHora = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const comprobante = (c: Compra) => `${DOCS_COMPRA[c.tipo_doc] ?? c.tipo_doc}${c.numero ? ` ${c.numero}` : ''}`;

export default function ComprasIndex(props: Props) {
    const { sucursal, sucursales, compras, hoy } = props;
    const puede = usePermisos();
    const [nueva, setNueva] = useState(false);
    const [viendo, setViendo] = useState<Compra | null>(null);

    const situacion = (c: Compra): Situacion => {
        if (c.estado === 'anulada') return 'anulada';
        if (debe(c) <= 0) return 'pagada';
        if (c.vence_en && c.vence_en < hoy) return 'vencida';
        return 'por_pagar';
    };

    const mes = hoy.slice(0, 7);
    const vigentes = compras.filter((c) => c.estado !== 'anulada');
    const deuda = vigentes.reduce((t, c) => t + debe(c), 0);
    const total = compras.length;
    const contar = (f: (c: Compra) => boolean) => compras.filter(f).length;
    const porProveedor = new Map<string, number>();
    vigentes
        .filter((c) => c.fecha.startsWith(mes))
        .forEach((c) => {
            const n = c.proveedor?.razon_social ?? 'Sin proveedor';
            porProveedor.set(n, (porProveedor.get(n) ?? 0) + Number(c.total));
        });
    const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#94a3b8'];
    const tarjeta = (label: string, icono: unknown, tono: string, f: (c: Compra) => boolean, valor?: string) => {
        const n = contar(f);
        return { label, valor: valor ?? n, icono, tono, filtro: f, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Compras', valor: total, icono: ShoppingCart, tono: 'modulo', todas: true },
            tarjeta(
                'Este mes',
                ReceiptText,
                'neutro',
                (c) => c.estado !== 'anulada' && c.fecha.startsWith(mes),
                soles(vigentes.filter((c) => c.fecha.startsWith(mes)).reduce((t, c) => t + Number(c.total), 0)),
            ),
            tarjeta('Por pagar', Wallet, 'ambar', (c) => debe(c) > 0, soles(deuda)),
            tarjeta('Vencidas', CalendarClock, 'rojo', (c) => situacion(c) === 'vencida'),
            tarjeta('Anuladas', Ban, 'neutro', (c) => c.estado === 'anulada'),
        ],
        reparto: {
            titulo: 'Compras del mes por proveedor',
            formato: soles,
            partes: [...porProveedor]
                .sort((a, b) => b[1] - a[1])
                .slice(0, 5)
                .map(([nombre, valor], i) => ({ nombre, valor, color: colores[i] })),
        },
    };

    const columnas = [
        {
            key: 'id',
            label: 'N.°',
            render: (c: Compra) => (
                <span className="inline-flex items-center gap-2 font-mono text-xs whitespace-nowrap">
                    <FileText className="h-4 w-4 shrink-0 text-primary-600" />#{c.id}
                </span>
            ),
        },
        {
            key: 'fecha',
            label: 'Fecha',
            render: (c: Compra) => <span className="whitespace-nowrap">{fechaCorta(c.fecha)}</span>,
        },
        {
            key: 'proveedor',
            label: 'Proveedor',
            getSearchValue: (c: Compra) => c.proveedor?.razon_social ?? '',
            render: (c: Compra) => (
                <span className="font-medium whitespace-nowrap text-warm-900">
                    {c.proveedor?.razon_social ?? 'Sin proveedor'}
                </span>
            ),
        },
        {
            key: 'comprobante',
            label: 'Comprobante',
            getSearchValue: comprobante,
            render: (c: Compra) => <span className="whitespace-nowrap">{comprobante(c)}</span>,
        },
        {
            key: 'condicion',
            label: 'Condición',
            render: (c: Compra) =>
                c.condicion === 'credito' ? (
                    <span className="whitespace-nowrap">
                        Crédito{c.vence_en ? ` · vence ${fechaCorta(c.vence_en)}` : ''}
                    </span>
                ) : (
                    'Contado'
                ),
        },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            getSortValue: (c: Compra) => Number(c.total),
            render: (c: Compra) => <span className="font-semibold whitespace-nowrap">{soles(c.total)}</span>,
        },
        {
            key: 'debe',
            label: 'Debe',
            align: 'right',
            getSortValue: debe,
            render: (c: Compra) => (
                <span className={cn('whitespace-nowrap', debe(c) > 0 && 'font-semibold text-amber-600')}>
                    {debe(c) > 0 ? soles(debe(c)) : '—'}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (c: Compra) => SITUACION[situacion(c)].label,
            render: (c: Compra) => {
                const s = SITUACION[situacion(c)];
                return (
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        <Badge variant={s.variant}>{s.label}</Badge>
                        {detraccionPendiente(c) && <Badge variant="blue">Detracción pendiente</Badge>}
                    </span>
                );
            },
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Compra) => (
                <button
                    aria-label="Ver"
                    title="Ver detalle"
                    onClick={() => setViendo(c)}
                    className={claseAccion('ver')}
                >
                    <Eye className="h-4 w-4" />
                </button>
            ),
        },
    ];

    const actual = viendo ? (compras.find((c) => c.id === viendo.id) ?? viendo) : null;

    return (
        <AppLayout title="Compras">
            <Head title="Compras" />
            <PageHeader
                title={`Compras · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/compras`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('compra.create') && (
                            <CreateButton onClick={() => setNueva(true)}>Nueva compra</CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={compras}
                    searchPlaceholder="Buscar por proveedor o comprobante..."
                />
            </ConResumen>

            {nueva && <NuevaCompra {...props} onClose={() => setNueva(false)} />}
            {actual && (
                <Detalle
                    compra={actual}
                    situacion={SITUACION[situacion(actual)]}
                    cajaAbierta={props.caja_abierta}
                    cuentas={props.cuentas}
                    metodos={props.metodos}
                    onClose={() => setViendo(null)}
                />
            )}
        </AppLayout>
    );
}

interface Linea {
    insumo_id: number;
    descripcion: string;
    unidad: string;
    cantidad: string;
    costo: string;
    vence_en: string;
    codigo: string;
}

const lineaVacia: Linea = {
    insumo_id: 0,
    descripcion: '',
    unidad: 'und',
    cantidad: '',
    costo: '',
    vence_en: '',
    codigo: '',
};

function NuevaCompra({
    sucursal,
    proveedores,
    insumos,
    caja_abierta,
    cuentas,
    unidades,
    metodos,
    hoy,
    detracciones,
    retencion,
    onClose,
}: Props & { onClose: () => void }) {
    const form = useForm({
        proveedor_id: '' as number | '',
        tipo_doc: 'factura',
        numero: '',
        fecha: hoy,
        condicion: 'contado' as 'contado' | 'credito',
        vence_en: '',
        metodo: 'efectivo',
        desde_caja: false,
        cuenta_id: '' as number | '',
        operacion: '',
        partes: [] as Parte[],
        nota: '',
        items: [{ ...lineaVacia }] as Linea[],
        igv: '',
        detraccion_codigo: '',
        detraccion_porcentaje: '',
    });
    const errores = form.errors as Record<string, string>;
    const d = form.data;
    const proveedor = proveedores.find((p) => p.id === d.proveedor_id);
    const total = d.items.reduce((t, l) => t + Number(l.cantidad || 0) * Number(l.costo || 0), 0);
    const factura = d.tipo_doc === 'factura';
    const codigo = factura ? detracciones.find((c) => c.codigo === d.detraccion_codigo) : undefined;
    const pctDetraccion = Number(d.detraccion_porcentaje || codigo?.porcentaje || 0);
    const montoDetraccion = codigo && total > Number(codigo.minimo) ? Math.round((total * pctDetraccion) / 100) : 0;
    const retiene =
        retencion !== null &&
        factura &&
        !codigo &&
        proveedor?.tipo_doc === 'ruc' &&
        !proveedor.exento_retencion &&
        total > Number(retencion.minimo);
    const montoRetencion = retiene ? Math.round(total * Number(retencion.tasa)) / 100 : 0;
    const netoProveedor = total - montoDetraccion - montoRetencion;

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

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            proveedor_id: x.proveedor_id || null,
            tipo_doc: x.tipo_doc,
            numero: x.numero || null,
            fecha: x.fecha || null,
            condicion: x.condicion,
            vence_en: x.condicion === 'credito' && x.vence_en ? x.vence_en : null,
            ...(x.condicion === 'contado'
                ? pagoParaEnviar(x, caja_abierta)
                : { metodo: null, ...fuente(null, caja_abierta, false, '', '') }),
            nota: x.nota || null,
            igv: factura && x.igv ? x.igv : null,
            detraccion_codigo: factura && x.detraccion_codigo ? x.detraccion_codigo : null,
            detraccion_porcentaje:
                factura && x.detraccion_codigo && x.detraccion_porcentaje ? x.detraccion_porcentaje : null,
            items: x.items.map((l) => ({
                insumo_id: l.insumo_id > 0 ? l.insumo_id : null,
                descripcion: l.insumo_id > 0 ? null : l.descripcion,
                unidad: l.insumo_id > 0 ? null : l.unidad,
                cantidad: l.cantidad || '0',
                costo: l.costo || '0',
                vence_en: l.insumo_id > 0 && l.vence_en ? l.vence_en : null,
                codigo: l.insumo_id > 0 && l.codigo ? l.codigo : null,
            })),
        }));
        form.post(`/sucursales/${sucursal.id}/compras`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title="Nueva compra"
            size="3xl"
            footer={
                <>
                    <span className="mr-auto text-sm text-warm-500">
                        Total <strong className="text-lg text-warm-900">{soles(total)}</strong>
                        {netoProveedor !== total && (
                            <>
                                {' '}
                                · al proveedor <strong className="text-warm-900">{soles(netoProveedor)}</strong>
                            </>
                        )}
                    </span>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-compra" loading={form.processing}>
                        Registrar compra
                    </Button>
                </>
            }
        >
            <form id="form-compra" onSubmit={guardar} className="space-y-4">
                <div className="grid grid-cols-4 gap-3">
                    <div className="col-span-2">
                        <SearchSelect
                            label="Proveedor"
                            value={d.proveedor_id}
                            onChange={(id: number) => form.setData('proveedor_id', id ? Number(id) : '')}
                            placeholder="Sin proveedor (mercado, bodega…)"
                            error={errores.proveedor_id}
                            options={proveedores.map((p) => ({
                                value: p.id,
                                label: p.razon_social,
                                detalle: p.num_doc ?? undefined,
                            }))}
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
                        opcional={d.tipo_doc !== 'factura'}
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
                            total={netoProveedor}
                            metodos={metodos}
                            cajaAbierta={caja_abierta}
                            cuentas={cuentas}
                            errores={errores}
                        />
                    ) : (
                        <div className="col-span-2">
                            <Input
                                label="Vence"
                                type="date"
                                opcional
                                placeholder=""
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
                        {(montoDetraccion > 0 || montoRetencion > 0) && (
                            <p className="col-span-4 text-sm text-warm-600">
                                {montoDetraccion > 0 &&
                                    `Detracción ${soles(montoDetraccion)} al Banco de la Nación del proveedor. `}
                                {montoRetencion > 0 &&
                                    `Retención ${soles(montoRetencion)} (${Number(retencion?.tasa)}%). `}
                                Al proveedor: <strong>{soles(netoProveedor)}</strong>
                            </p>
                        )}
                    </div>
                )}
                {errores.items && <Alert variant="error">{errores.items}</Alert>}

                <div className="space-y-2">
                    {d.items.map((l, n) => {
                        const insumo = insumos.find((i) => i.id === l.insumo_id);
                        const otro = l.insumo_id === OTRO;
                        const subtotal = Number(l.cantidad || 0) * Number(l.costo || 0);
                        return (
                            <div key={n} className="rounded-xl border border-slate-200 p-3">
                                <div className="grid grid-cols-[1fr_7rem_8rem_7rem_auto] items-start gap-2">
                                    <SearchSelect
                                        label="Qué se compró"
                                        value={l.insumo_id || ''}
                                        onChange={(id: number) => cambiar(n, { insumo_id: Number(id) })}
                                        placeholder="Busca un insumo…"
                                        error={errores[`items.${n}.insumo_id`] ?? errores[`items.${n}.descripcion`]}
                                        options={[
                                            ...insumos.map((i) => ({
                                                value: i.id,
                                                label: i.nombre,
                                                detalle: i.unidad,
                                            })),
                                            {
                                                value: OTRO,
                                                label: 'Un bien (va a Activos fijos)',
                                                detalle: 'Licuadora, sillas, televisor…',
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
                                    <div>
                                        <span className="mb-1 block text-sm font-medium text-warm-700">Subtotal</span>
                                        <p className="py-2 text-right font-semibold text-warm-900">{soles(subtotal)}</p>
                                    </div>
                                    <button
                                        type="button"
                                        aria-label="Quitar"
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
                                {otro && (
                                    <div className="mt-2 grid grid-cols-[1fr_10rem] gap-2">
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
                                    </div>
                                )}
                                {insumo && (
                                    <div className="mt-2 grid grid-cols-2 gap-2">
                                        <Input
                                            label="Vence"
                                            type="date"
                                            min={hoy}
                                            opcional={!insumo.perecible}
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
                                )}
                            </div>
                        );
                    })}
                </div>

                <Button
                    type="button"
                    variant="secondary"
                    onClick={() => form.setData('items', [...d.items, { ...lineaVacia }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar ítem
                </Button>

                <Input
                    label="Nota"
                    opcional
                    value={d.nota}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                    error={errores.nota}
                />
            </form>
        </Modal>
    );
}

function Detalle({
    compra: c,
    situacion,
    cajaAbierta,
    cuentas,
    metodos,
    onClose,
}: {
    compra: Compra;
    situacion: { label: string; variant: 'green' | 'amber' | 'red' | 'gray' };
    cajaAbierta: boolean;
    cuentas: CuentaPago[];
    metodos: string[];
    onClose: () => void;
}) {
    const puede = usePermisos();
    const falta = debe(c);
    const pago = useForm({
        metodo: 'efectivo',
        monto: falta > 0 ? falta.toFixed(2) : '',
        desde_caja: false,
        cuenta_id: '' as number | '',
        operacion: '',
        nota: '',
    });
    const anulacion = useForm({ motivo: '' });
    const [anulando, setAnulando] = useState(false);

    function pagar(e: FormEvent) {
        e.preventDefault();
        pago.transform((x) => ({
            ...x,
            ...fuente(x.metodo, cajaAbierta, x.desde_caja, x.cuenta_id, x.operacion),
            nota: x.nota || null,
        }));
        pago.post(`/compras/${c.id}/pagos`, { preserveScroll: true, onSuccess: () => pago.reset('nota') });
    }

    function anular(e: FormEvent) {
        e.preventDefault();
        anulacion.post(`/compras/${c.id}/anulacion`, { preserveScroll: true, onSuccess: () => setAnulando(false) });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={`Compra #${c.id}`}
            size="2xl"
            footer={
                <>
                    {c.estado !== 'anulada' && puede('compra.anular') && !anulando && (
                        <Button variant="danger" className="mr-auto" onClick={() => setAnulando(true)}>
                            <Ban className="h-4 w-4" />
                            Anular
                        </Button>
                    )}
                    <Button variant="secondary" onClick={onClose}>
                        Cerrar
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                <div className="flex flex-wrap items-center gap-x-6 gap-y-1 text-sm">
                    <span className="font-semibold text-warm-900">{c.proveedor?.razon_social ?? 'Sin proveedor'}</span>
                    <span>{comprobante(c)}</span>
                    <span>{fechaCorta(c.fecha)}</span>
                    <span>
                        {c.condicion === 'credito' ? 'Crédito' : 'Contado'}
                        {c.vence_en && ` · vence ${fechaCorta(c.vence_en)}`}
                    </span>
                    {c.requerimiento_id && <span>Requerimiento #{c.requerimiento_id}</span>}
                    <Badge variant={situacion.variant}>{situacion.label}</Badge>
                </div>
                {c.estado === 'anulada' && <Alert variant="warning">Anulada: {c.motivo_anulacion}</Alert>}
                {c.nota && <p className="text-sm text-warm-600">{c.nota}</p>}

                <table className="w-full text-sm">
                    <thead>
                        <tr className="border-b border-slate-200 text-left text-xs text-warm-500 uppercase">
                            <th className="py-1.5">Ítem</th>
                            <th className="py-1.5 text-right">Cantidad</th>
                            <th className="py-1.5 text-right">Costo</th>
                            <th className="py-1.5 text-right">Subtotal</th>
                        </tr>
                    </thead>
                    <tbody>
                        {c.items?.map((i) => (
                            <tr key={i.id} className="border-b border-slate-100">
                                <td className="py-1.5">
                                    {i.descripcion}
                                    {i.activo_id && (
                                        <Badge variant="blue" className="ml-2">
                                            Activo fijo
                                        </Badge>
                                    )}
                                </td>
                                <td className="py-1.5 text-right whitespace-nowrap">
                                    {cantidadTexto(i.cantidad)} {i.unidad}
                                </td>
                                <td className="py-1.5 text-right whitespace-nowrap">{soles(i.costo)}</td>
                                <td className="py-1.5 text-right font-semibold whitespace-nowrap">
                                    {soles(i.subtotal)}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                    <tfoot>
                        <tr>
                            <td colSpan={3} className="py-1.5 text-right text-warm-500">
                                Total
                            </td>
                            <td className="py-1.5 text-right font-bold text-warm-900">{soles(c.total)}</td>
                        </tr>
                        {Number(c.detraccion_monto) > 0 && (
                            <tr>
                                <td colSpan={3} className="py-0.5 text-right text-warm-500">
                                    Detracción {c.detraccion_codigo} ({Number(c.detraccion_porcentaje)}%)
                                </td>
                                <td className="py-0.5 text-right">−{soles(c.detraccion_monto)}</td>
                            </tr>
                        )}
                        {Number(c.retencion_monto) > 0 && (
                            <tr>
                                <td colSpan={3} className="py-0.5 text-right text-warm-500">
                                    Retención ({Number(c.retencion_porcentaje)}%)
                                </td>
                                <td className="py-0.5 text-right">−{soles(c.retencion_monto)}</td>
                            </tr>
                        )}
                        <tr>
                            <td colSpan={3} className="py-0.5 text-right text-warm-500">
                                Pagado
                            </td>
                            <td className="py-0.5 text-right">{soles(c.pagado)}</td>
                        </tr>
                        {falta > 0 && (
                            <tr>
                                <td colSpan={3} className="py-0.5 text-right text-warm-500">
                                    Debe
                                </td>
                                <td className="py-0.5 text-right font-bold text-amber-600">{soles(falta)}</td>
                            </tr>
                        )}
                    </tfoot>
                </table>

                {(c.pagos?.length ?? 0) > 0 && (
                    <div>
                        <h3 className="mb-1 text-sm font-semibold text-warm-900">Pagos</h3>
                        <ul className="space-y-1 text-sm">
                            {c.pagos?.map((p) => (
                                <li key={p.id} className="flex items-center gap-2">
                                    <CircleDollarSign className="h-4 w-4 text-emerald-600" />
                                    <span className="font-semibold">{soles(p.monto)}</span>
                                    <span>{METODOS[p.metodo] ?? p.metodo}</span>
                                    {p.caja_movimiento_id && <Badge variant="gray">De la caja</Badge>}
                                    <span className="ml-auto text-xs text-warm-500">
                                        {fechaHora(p.created_at)} · {p.user?.name ?? '—'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </div>
                )}

                {c.estado !== 'anulada' && <TributosCompra compra={c} cuentas={cuentas} />}

                {falta > 0 && puede('compra.pagar') && (
                    <form
                        onSubmit={pagar}
                        className="grid grid-cols-[9rem_8rem_1fr_auto] items-end gap-2 rounded-xl bg-slate-50 p-3"
                    >
                        <Select
                            label="Pagar con"
                            icon={null}
                            value={pago.data.metodo}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => pago.setData('metodo', e.target.value)}
                            options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                        />
                        <Input
                            label="Monto"
                            type="number"
                            step="0.01"
                            min="0"
                            icon={null}
                            value={pago.data.monto}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => pago.setData('monto', e.target.value)}
                            error={pago.errors.monto}
                        />
                        <FuentePago
                            className={pago.data.metodo === 'efectivo' ? 'mb-2' : ''}
                            metodo={pago.data.metodo}
                            cajaAbierta={cajaAbierta}
                            cuentas={cuentas}
                            desdeCaja={pago.data.desde_caja}
                            cuentaId={pago.data.cuenta_id}
                            operacion={pago.data.operacion}
                            onCaja={(v) => pago.setData('desde_caja', v)}
                            onCuenta={(v) => pago.setData('cuenta_id', v)}
                            onOperacion={(v) => pago.setData('operacion', v)}
                            errorOperacion={pago.errors.operacion}
                        />
                        <Button type="submit" loading={pago.processing}>
                            Registrar pago
                        </Button>
                        {(pago.errors.desde_caja ?? pago.errors.cuenta_id) && (
                            <p className="col-span-4 text-sm text-red-600">
                                {pago.errors.desde_caja ?? pago.errors.cuenta_id}
                            </p>
                        )}
                    </form>
                )}

                {anulando && (
                    <form onSubmit={anular} className="space-y-2 rounded-xl border border-red-200 bg-red-50/50 p-3">
                        <p className="text-sm text-warm-700">
                            Los insumos salen del stock, los bienes se dan de baja y el efectivo vuelve a la caja si
                            sigue abierta.
                        </p>
                        <Input
                            label="Motivo"
                            placeholder="Registrada por error, devolución al proveedor…"
                            value={anulacion.data.motivo}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => anulacion.setData('motivo', e.target.value)}
                            error={anulacion.errors.motivo}
                            autoFocus
                        />
                        <div className="flex justify-end gap-2">
                            <Button type="button" variant="secondary" onClick={() => setAnulando(false)}>
                                No anular
                            </Button>
                            <Button type="submit" variant="danger" loading={anulacion.processing}>
                                Anular compra
                            </Button>
                        </div>
                    </form>
                )}
            </div>
        </Modal>
    );
}

/** La detracción por depositar (con su constancia) y el comprobante de lo retenido. */
function TributosCompra({ compra: c, cuentas }: { compra: Compra; cuentas: CuentaPago[] }) {
    const puede = usePermisos();
    const deposito = useForm({ cuenta_id: '' as number | '', operacion: '', constancia: '', fecha: '' });
    const retencion = useForm({
        comprobante: c.retencion_comprobante ?? '',
        fecha: c.retencion_fecha?.slice(0, 10) ?? '',
    });
    const conDetraccion = Number(c.detraccion_monto) > 0;
    const conRetencion = Number(c.retencion_monto) > 0;
    if (!conDetraccion && !conRetencion) return null;

    function depositar(e: FormEvent) {
        e.preventDefault();
        deposito.transform((x) => ({ ...x, fecha: x.fecha || null, operacion: x.operacion || null }));
        deposito.post(`/compras/${c.id}/detraccion`, { preserveScroll: true });
    }

    function retener(e: FormEvent) {
        e.preventDefault();
        retencion.transform((x) => ({ ...x, fecha: x.fecha || null }));
        retencion.post(`/compras/${c.id}/retencion`, { preserveScroll: true });
    }

    return (
        <div className="space-y-3">
            {conDetraccion && (
                <div className="rounded-xl border border-slate-200 p-3">
                    <h3 className="mb-2 flex items-center gap-2 text-sm font-semibold text-warm-900">
                        <Landmark className="h-4 w-4 text-primary-600" /> Detracción {soles(c.detraccion_monto)}
                        {c.detraccion_constancia ? (
                            <Badge variant="green">Depositada</Badge>
                        ) : (
                            <Badge variant="blue">Pendiente</Badge>
                        )}
                    </h3>
                    {c.detraccion_constancia ? (
                        <p className="text-sm text-warm-600">
                            Constancia {c.detraccion_constancia}
                            {c.detraccion_fecha && ` · ${fechaCorta(c.detraccion_fecha)}`}
                        </p>
                    ) : (
                        puede('compra.pagar') && (
                            <form onSubmit={depositar} className="grid grid-cols-4 items-start gap-2">
                                <Select
                                    label="Desde la cuenta"
                                    icon={null}
                                    value={deposito.data.cuenta_id}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        deposito.setData('cuenta_id', e.target.value ? Number(e.target.value) : '')
                                    }
                                    error={deposito.errors.cuenta_id}
                                    options={[
                                        { value: '', label: 'Elige…' },
                                        ...cuentas.map((x) => ({ value: x.id, label: x.nombre })),
                                    ]}
                                />
                                <Input
                                    label="N° de operación"
                                    value={deposito.data.operacion}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        deposito.setData('operacion', e.target.value)
                                    }
                                    error={deposito.errors.operacion}
                                />
                                <Input
                                    label="Constancia"
                                    value={deposito.data.constancia}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        deposito.setData('constancia', e.target.value)
                                    }
                                    error={deposito.errors.constancia}
                                />
                                <Input
                                    label="Fecha"
                                    type="date"
                                    opcional
                                    value={deposito.data.fecha}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        deposito.setData('fecha', e.target.value)
                                    }
                                    error={deposito.errors.fecha}
                                />
                                <div className="col-span-4 flex justify-end">
                                    <Button type="submit" loading={deposito.processing}>
                                        Registrar depósito
                                    </Button>
                                </div>
                            </form>
                        )
                    )}
                </div>
            )}
            {conRetencion && (
                <div className="rounded-xl border border-slate-200 p-3">
                    <h3 className="mb-2 flex items-center gap-2 text-sm font-semibold text-warm-900">
                        <ReceiptText className="h-4 w-4 text-primary-600" /> Retención {soles(c.retencion_monto)}
                        {c.retencion_comprobante && <Badge variant="green">{c.retencion_comprobante}</Badge>}
                    </h3>
                    {puede('compra.pagar') && (
                        <form onSubmit={retener} className="grid grid-cols-[1fr_1fr_auto] items-end gap-2">
                            <Input
                                label="Comprobante de retención"
                                placeholder="R001-123"
                                value={retencion.data.comprobante}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    retencion.setData('comprobante', e.target.value)
                                }
                                error={retencion.errors.comprobante}
                            />
                            <Input
                                label="Fecha"
                                type="date"
                                opcional
                                value={retencion.data.fecha}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    retencion.setData('fecha', e.target.value)
                                }
                                error={retencion.errors.fecha}
                            />
                            <Button type="submit" variant="secondary" loading={retencion.processing}>
                                Guardar
                            </Button>
                        </form>
                    )}
                </div>
            )}
        </div>
    );
}

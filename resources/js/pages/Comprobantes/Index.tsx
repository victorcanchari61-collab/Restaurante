import { Head, router, usePage } from '@inertiajs/react';
import { FileCode2, FileDiff, FileText, Plus, Printer, RefreshCw, ShieldCheck, Trash2 } from 'lucide-react';
import { useEffect, useState, type ChangeEvent } from 'react';
import { ImprimirModal, imprimir, type ComprobanteFlash } from '@/components/Imprimir';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

type Estado = 'pendiente' | 'enviando' | 'aceptado' | 'observado' | 'rechazado' | 'error' | 'emitido';

type Tipo = 'NV' | '03' | '01' | '07' | '08';

interface Linea {
    id: number;
    descripcion: string;
    cantidad: string;
    precio_unitario: string;
    total: string;
}

interface Comprobante {
    id: number;
    tipo: Tipo;
    serie: string;
    numero: number;
    entorno: string;
    emitido_en: string;
    cliente_num_doc: string;
    cliente_nombre: string;
    total: string;
    estado: Estado;
    sunat_codigo: string | null;
    sunat_mensaje: string | null;
    tiene_xml: boolean;
    tiene_cdr: boolean;
    afectado_id: number | null;
    motivo_codigo: string | null;
    motivo_descripcion: string | null;
    lineas?: Linea[];
    notas?: Comprobante[];
    afectado?: Comprobante;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    comprobantes: Comprobante[];
    entorno: string;
    vista: 'ventas' | 'notas';
    cuentas: { id: number; nombre: string }[];
}

const TIPOS: Record<Tipo, string> = {
    NV: 'Nota de venta',
    '03': 'Boleta',
    '01': 'Factura',
    '07': 'Nota de crédito',
    '08': 'Nota de débito',
};

// Catálogos 09 y 10 de SUNAT: los motivos que se pueden emitir.
const MOTIVOS_CREDITO: Record<string, string> = {
    '01': 'Anulación de la operación',
    '02': 'Anulación por error en el RUC',
    '06': 'Devolución total',
    '07': 'Devolución por ítem',
    '05': 'Descuento por ítem',
    '09': 'Disminución en el valor',
};
const MOTIVOS_DEBITO: Record<string, string> = {
    '01': 'Intereses por mora',
    '02': 'Aumento en el valor',
    '03': 'Penalidades u otros conceptos',
};
const TOTALES = ['01', '02', '06'];

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'green' | 'red' | 'amber' | 'blue' }> = {
    emitido: { label: 'Emitida', variant: 'gray' },
    pendiente: { label: 'Por enviar', variant: 'amber' },
    enviando: { label: 'Enviando', variant: 'blue' },
    aceptado: { label: 'Aceptada', variant: 'green' },
    observado: { label: 'Con observaciones', variant: 'green' },
    rechazado: { label: 'Rechazada', variant: 'red' },
    error: { label: 'Sin respuesta', variant: 'amber' },
};

const reenviable = (c: Comprobante) => c.tipo !== 'NV' && ['pendiente', 'error', 'enviando'].includes(c.estado);
const corregible = (c: Comprobante) => ['01', '03'].includes(c.tipo) && ['aceptado', 'observado'].includes(c.estado);
const cent = (v: string | number) => Math.round(Number(v || 0) * 100);
const soles = (c: number) => `S/ ${(c / 100).toFixed(2)}`;

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

export default function ComprobantesIndex({ sucursal, sucursales, comprobantes, entorno, vista, cuentas }: Props) {
    const puede = usePermisos();
    const [enviando, setEnviando] = useState<number | null>(null);
    const [corrigiendo, setCorrigiendo] = useState<Comprobante | null>(null);
    const [emitido, setEmitido] = useState<ComprobanteFlash | null>(null);
    const { flash } = usePage();
    useEffect(() => {
        if (flash.comprobante) setEmitido(flash.comprobante as ComprobanteFlash);
    }, [flash]);

    const reenviar = (c: Comprobante) =>
        router.post(
            `/comprobantes/${c.id}/envio`,
            {},
            { preserveScroll: true, onStart: () => setEnviando(c.id), onFinish: () => setEnviando(null) },
        );

    const relacionado = (c: Comprobante) => {
        if (c.afectado) return documento(c.afectado);
        return (c.notas ?? []).map((n) => `${n.tipo === '07' ? 'NC' : 'ND'} ${documento(n)}`).join(', ');
    };

    const columnas = [
        {
            key: 'serie',
            label: 'Comprobante',
            getSearchValue: (c: Comprobante) => `${c.serie}-${c.numero}`,
            render: (c: Comprobante) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <FileText className="h-4 w-4 text-primary-600" />
                    {c.serie}-{c.numero}
                </span>
            ),
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (c: Comprobante) => TIPOS[c.tipo],
            render: (c: Comprobante) => <span className="whitespace-nowrap">{TIPOS[c.tipo]}</span>,
        },
        {
            key: 'relacionado',
            label: vista === 'notas' ? 'Modifica a' : 'Notas',
            getSearchValue: relacionado,
            render: (c: Comprobante) => {
                const texto = relacionado(c);
                if (!texto) return <span className="text-warm-400">—</span>;
                return (
                    <span
                        className={cn(
                            'rounded px-1.5 py-0.5 text-xs font-semibold whitespace-nowrap',
                            c.tipo === '08' || texto.startsWith('ND')
                                ? 'bg-indigo-50 text-indigo-700'
                                : 'bg-rose-50 text-rose-700',
                        )}
                    >
                        {texto}
                    </span>
                );
            },
        },
        ...(vista === 'notas'
            ? [
                  {
                      key: 'motivo_descripcion',
                      label: 'Motivo',
                      render: (c: Comprobante) => (
                          <span className="block max-w-56 truncate" title={c.motivo_descripcion ?? undefined}>
                              {c.motivo_descripcion}
                          </span>
                      ),
                  },
              ]
            : []),
        {
            key: 'emitido_en',
            label: 'Fecha',
            render: (c: Comprobante) => <span className="whitespace-nowrap">{fecha(c.emitido_en)}</span>,
        },
        {
            key: 'cliente_num_doc',
            label: 'Documento',
            render: (c: Comprobante) =>
                c.cliente_num_doc === '00000000' ? <span className="text-warm-400">—</span> : c.cliente_num_doc,
        },
        { key: 'cliente_nombre', label: 'Cliente' },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            render: (c: Comprobante) => (
                <span className={cn('font-semibold whitespace-nowrap', c.tipo === '07' && 'text-rose-700')}>
                    {c.tipo === '07' && '− '}S/ {Number(c.total).toFixed(2)}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'SUNAT',
            getSearchValue: (c: Comprobante) => ESTADOS[c.estado].label,
            render: (c: Comprobante) => (
                <span
                    title={
                        c.sunat_mensaje && c.estado !== 'aceptado'
                            ? `${c.sunat_codigo ? `${c.sunat_codigo} · ` : ''}${c.sunat_mensaje}`
                            : undefined
                    }
                >
                    <Badge variant={ESTADOS[c.estado].variant}>{ESTADOS[c.estado].label}</Badge>
                </span>
            ),
        },
        {
            type: 'actions',
            width: '230px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Comprobante) => (
                <>
                    <button
                        aria-label="Imprimir ticket"
                        title="Ticket 80 mm"
                        onClick={() => imprimir(c.id, 'ticket')}
                        className={claseAccion('imprimir')}
                    >
                        <Printer className="h-4 w-4" />
                    </button>
                    <button
                        aria-label="Imprimir A4"
                        title="Hoja A4"
                        onClick={() => imprimir(c.id, 'a4')}
                        className={claseAccion('documento')}
                    >
                        <FileText className="h-4 w-4" />
                    </button>
                    {corregible(c) && puede('comprobante.nota') && (
                        <button
                            aria-label="Nota de crédito o débito"
                            title="Nota de crédito o débito"
                            onClick={() => setCorrigiendo(c)}
                            className={claseAccion('anular')}
                        >
                            <FileDiff className="h-4 w-4" />
                        </button>
                    )}
                    {reenviable(c) && puede('comprobante.enviar') && (
                        <button
                            aria-label="Enviar a SUNAT"
                            title="Enviar a SUNAT"
                            disabled={enviando !== null}
                            onClick={() => reenviar(c)}
                            className={claseAccion('enviar')}
                        >
                            <RefreshCw className={`h-4 w-4 ${enviando === c.id ? 'animate-spin' : ''}`} />
                        </button>
                    )}
                    {c.tiene_xml && (
                        <a
                            href={`/comprobantes/${c.id}/archivos/xml`}
                            aria-label="Descargar XML"
                            title="XML firmado"
                            className={claseAccion('codigo')}
                        >
                            <FileCode2 className="h-4 w-4" />
                        </a>
                    )}
                    {c.tiene_cdr && (
                        <a
                            href={`/comprobantes/${c.id}/archivos/cdr`}
                            aria-label="Descargar CDR"
                            title="Constancia de SUNAT (CDR)"
                            className={claseAccion('confirmar')}
                        >
                            <ShieldCheck className="h-4 w-4" />
                        </a>
                    )}
                </>
            ),
        },
    ];

    const titulo = vista === 'notas' ? 'Notas de crédito y débito' : 'Comprobantes';

    return (
        <AppLayout title={titulo}>
            <Head title={titulo} />
            <PageHeader
                title={`${titulo} · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <div className="w-48">
                            <Select
                                value={sucursal.id}
                                icon={null}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    router.get(
                                        `/sucursales/${e.target.value}/${vista === 'notas' ? 'notas' : 'comprobantes'}`,
                                    )
                                }
                                options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                            />
                        </div>
                    )
                }
            />

            {entorno === 'beta' && (
                <Alert variant="warning" className="mb-4">
                    La facturación está en modo <strong>beta</strong>: las boletas y facturas se envían al servidor de
                    pruebas de SUNAT y no tienen validez tributaria.
                </Alert>
            )}

            <ConResumen cifras={cifrasDe.comprobantes(comprobantes, (t: Comprobante['tipo']) => TIPOS[t])}>
                <DataTable columns={columnas} rows={comprobantes} searchPlaceholder="Buscar por número o cliente..." />
            </ConResumen>

            {corrigiendo && (
                <NotaModal
                    origen={corrigiendo}
                    acreditado={(corrigiendo.notas ?? [])
                        .filter((n) => n.tipo === '07' && n.estado !== 'rechazado')
                        .reduce((s, n) => s + cent(n.total), 0)}
                    cuentas={cuentas}
                    onClose={() => setCorrigiendo(null)}
                />
            )}
            {emitido && <ImprimirModal comprobante={emitido} onClose={() => setEmitido(null)} />}
        </AppLayout>
    );
}

const documento = (c: Comprobante) => `${c.serie}-${c.numero}`;

interface Item {
    linea_id: number;
    elegido: boolean;
    cantidad: string;
    precio_unitario: string;
}

function NotaModal({
    origen,
    acreditado,
    cuentas,
    onClose,
}: {
    origen: Comprobante;
    acreditado: number;
    cuentas: Props['cuentas'];
    onClose: () => void;
}) {
    const [tipo, setTipo] = useState<'07' | '08'>('07');
    const [motivo, setMotivo] = useState('01');
    const [descripcion, setDescripcion] = useState('');
    // Por dónde va la plata: nada, la caja abierta o una cuenta ("c:<id>"), con su N° de operación.
    const [via, setVia] = useState('');
    const [operacion, setOperacion] = useState('');
    const cuentaId = via.startsWith('c:') ? Number(via.slice(2)) : null;
    const [items, setItems] = useState<Item[]>(() =>
        (origen.lineas ?? []).map((l) => ({
            linea_id: l.id,
            elegido: false,
            cantidad: String(Number(l.cantidad)),
            precio_unitario: Number(l.precio_unitario).toFixed(2),
        })),
    );
    const [conceptos, setConceptos] = useState([{ descripcion: '', monto: '' }]);
    const [error, setError] = useState<string>();
    const [enviando, setEnviando] = useState(false);

    const motivos = Object.entries(tipo === '07' ? MOTIVOS_CREDITO : MOTIVOS_DEBITO).filter(
        ([m]) => tipo === '08' || m !== '02' || origen.tipo === '01',
    );
    const total = tipo === '07' && TOTALES.includes(motivo);
    const saldo = cent(origen.total) - acreditado;
    const lineas = origen.lineas ?? [];

    const importe =
        tipo === '08'
            ? conceptos.reduce((s, c) => s + cent(c.monto), 0)
            : total
              ? cent(origen.total)
              : items
                    .filter((i) => i.elegido)
                    .reduce((s, i) => s + Math.round(Number(i.cantidad) * cent(i.precio_unitario)), 0);

    const cambiarTipo = (t: '07' | '08') => {
        setTipo(t);
        setMotivo(t === '07' ? '01' : '03');
        setError(undefined);
    };
    const cambiarItem = (k: number, cambio: Partial<Item>) =>
        setItems((is) => is.map((i, n) => (n === k ? { ...i, ...cambio } : i)));

    const emitir = () =>
        router.post(
            `/comprobantes/${origen.id}/notas`,
            {
                tipo,
                motivo,
                descripcion: descripcion.trim() || null,
                caja: via === 'caja',
                cuenta_id: cuentaId,
                operacion: cuentaId ? operacion.trim() || null : null,
                items:
                    tipo === '07' && !total
                        ? items
                              .filter((i) => i.elegido)
                              .map(({ linea_id, cantidad, precio_unitario }) => ({
                                  linea_id,
                                  cantidad,
                                  precio_unitario,
                              }))
                        : [],
                conceptos: tipo === '08' ? conceptos : [],
            },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: onClose,
                onError: (errores) => setError(Object.values(errores)[0]),
            },
        );

    return (
        <Modal
            open
            onClose={onClose}
            title={`Nota sobre ${documento(origen)}`}
            size="2xl"
            footer={
                <div className="flex w-full items-center justify-between gap-3">
                    <span className="text-sm">
                        {tipo === '07' ? 'Se devuelve' : 'Se cobra'}{' '}
                        <strong className="text-slate-900">{soles(importe)}</strong>
                        {tipo === '07' && (
                            <span className="ml-2 text-xs text-slate-500">Saldo del comprobante: {soles(saldo)}</span>
                        )}
                    </span>
                    <div className="flex gap-2">
                        <Button variant="secondary" onClick={onClose}>
                            Cancelar
                        </Button>
                        <Button onClick={emitir} loading={enviando} disabled={importe <= 0}>
                            <FileDiff className="h-4 w-4" /> Emitir nota
                        </Button>
                    </div>
                </div>
            }
        >
            <div className="space-y-4">
                <p className="text-sm text-slate-600">
                    {TIPOS[origen.tipo]} {documento(origen)} · {origen.cliente_nombre} · {soles(cent(origen.total))}
                </p>

                <div className="grid grid-cols-2 gap-2">
                    {(
                        [
                            ['07', 'Nota de crédito', 'Anula, devuelve o rebaja.'],
                            ['08', 'Nota de débito', 'Cobra un monto adicional.'],
                        ] as const
                    ).map(([t, label, ayuda]) => (
                        <button
                            key={t}
                            type="button"
                            onClick={() => cambiarTipo(t)}
                            className={cn(
                                'cursor-pointer rounded-xl border p-3 text-left transition',
                                tipo === t
                                    ? 'border-primary-600 bg-primary-50 ring-2 ring-primary-600/30'
                                    : 'border-slate-200 hover:border-slate-300',
                            )}
                        >
                            <span className="block text-sm font-semibold text-slate-900">{label}</span>
                            <span className="block text-xs text-slate-500">{ayuda}</span>
                        </button>
                    ))}
                </div>

                <div className="grid gap-3 sm:grid-cols-2">
                    <Select
                        label="Motivo"
                        icon={null}
                        value={motivo}
                        onChange={(e) => setMotivo(e.target.value)}
                        options={motivos.map(([m, nombre]) => ({ value: m, label: `${m} · ${nombre}` }))}
                    />
                    <Input
                        label="Sustento"
                        opcional
                        maxLength={250}
                        placeholder={(tipo === '07' ? MOTIVOS_CREDITO : MOTIVOS_DEBITO)[motivo]}
                        value={descripcion}
                        onChange={(e) => setDescripcion(e.target.value)}
                    />
                </div>

                {error && <Alert variant="error">{error}</Alert>}

                {total && (
                    <p className="rounded-xl bg-rose-50 p-3 text-sm text-rose-800">
                        La nota deja sin efecto todo {documento(origen)} por {soles(cent(origen.total))}.
                    </p>
                )}

                {tipo === '07' && !total && (
                    <div className="overflow-hidden rounded-xl border border-slate-200">
                        <table className="w-full text-sm">
                            <thead className="bg-slate-50 text-xs text-slate-500">
                                <tr>
                                    <th className="px-3 py-2 text-left font-semibold">Plato</th>
                                    <th className="w-24 px-2 py-2 text-right font-semibold">Cant.</th>
                                    <th className="w-28 px-2 py-2 text-right font-semibold">
                                        {motivo === '07' ? 'P. unit.' : 'Rebaja c/u'}
                                    </th>
                                </tr>
                            </thead>
                            <tbody className="divide-y divide-slate-100">
                                {lineas.map((l, k) => (
                                    <tr key={l.id} className={cn(!items[k].elegido && 'text-slate-400')}>
                                        <td className="px-3 py-1.5">
                                            <label className="flex cursor-pointer items-center gap-2">
                                                <input
                                                    type="checkbox"
                                                    checked={items[k].elegido}
                                                    onChange={(e) => cambiarItem(k, { elegido: e.target.checked })}
                                                    className="h-4 w-4 accent-primary-600"
                                                />
                                                {Number(l.cantidad)}× {l.descripcion}
                                            </label>
                                        </td>
                                        <td className="px-2 py-1.5">
                                            <input
                                                type="number"
                                                min="1"
                                                max={Number(l.cantidad)}
                                                disabled={!items[k].elegido}
                                                value={items[k].cantidad}
                                                onChange={(e) => cambiarItem(k, { cantidad: e.target.value })}
                                                className="h-8 w-full rounded-md bg-field px-2 text-right text-sm disabled:opacity-50"
                                            />
                                        </td>
                                        <td className="px-2 py-1.5">
                                            <input
                                                type="number"
                                                min="0"
                                                step="0.10"
                                                disabled={!items[k].elegido || motivo === '07'}
                                                value={items[k].precio_unitario}
                                                onChange={(e) => cambiarItem(k, { precio_unitario: e.target.value })}
                                                className="h-8 w-full rounded-md bg-field px-2 text-right text-sm disabled:opacity-50"
                                            />
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}

                {tipo === '08' && (
                    <div className="space-y-2">
                        {conceptos.map((c, k) => (
                            <div key={k} className="grid grid-cols-[1fr_8rem_auto] items-end gap-2">
                                <Input
                                    label={k === 0 ? 'Concepto' : undefined}
                                    placeholder="Recargo por servicio"
                                    value={c.descripcion}
                                    onChange={(e) =>
                                        setConceptos((cs) =>
                                            cs.map((x, n) => (n === k ? { ...x, descripcion: e.target.value } : x)),
                                        )
                                    }
                                />
                                <Input
                                    label={k === 0 ? 'Monto (S/)' : undefined}
                                    type="number"
                                    min="0"
                                    step="0.10"
                                    value={c.monto}
                                    onChange={(e) =>
                                        setConceptos((cs) =>
                                            cs.map((x, n) => (n === k ? { ...x, monto: e.target.value } : x)),
                                        )
                                    }
                                />
                                <button
                                    type="button"
                                    aria-label="Quitar concepto"
                                    disabled={conceptos.length === 1}
                                    onClick={() => setConceptos((cs) => cs.filter((_, n) => n !== k))}
                                    className="mb-2 cursor-pointer rounded p-1 text-slate-400 hover:text-red-600 disabled:invisible"
                                >
                                    <Trash2 className="h-4 w-4" />
                                </button>
                            </div>
                        ))}
                        <button
                            type="button"
                            onClick={() => setConceptos((cs) => [...cs, { descripcion: '', monto: '' }])}
                            className="inline-flex cursor-pointer items-center gap-1 text-xs font-semibold text-primary-700"
                        >
                            <Plus className="h-3.5 w-3.5" /> Otro concepto
                        </button>
                    </div>
                )}

                <div className={cn('grid gap-3', cuentaId && 'sm:grid-cols-2')}>
                    <Select
                        label={tipo === '07' ? 'Devolver el dinero' : 'Cobrar el dinero'}
                        icon={null}
                        value={via}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => setVia(e.target.value)}
                        options={[
                            { value: '', label: 'Ahora no' },
                            {
                                value: 'caja',
                                label:
                                    tipo === '07' ? 'En efectivo (sale de la caja)' : 'En efectivo (entra a la caja)',
                            },
                            ...cuentas.map((c) => ({
                                value: `c:${c.id}`,
                                label: `${tipo === '07' ? 'Desde' : 'A'} ${c.nombre} (Yape, transferencia…)`,
                            })),
                        ]}
                    />
                    {cuentaId && (
                        <Input
                            label="N° de operación"
                            maxLength={40}
                            value={operacion}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => setOperacion(e.target.value)}
                        />
                    )}
                </div>
            </div>
        </Modal>
    );
}

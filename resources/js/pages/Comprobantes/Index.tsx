import { Head, router } from '@inertiajs/react';
import { FileCode2, FileText, Printer, RefreshCw, ShieldCheck } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import { imprimir } from '@/components/Imprimir';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, ConResumen, DataTable, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

type Estado = 'pendiente' | 'enviando' | 'aceptado' | 'observado' | 'rechazado' | 'error' | 'emitido';

interface Comprobante {
    id: number;
    tipo: 'NV' | '03' | '01';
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
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    comprobantes: Comprobante[];
    entorno: string;
}

const TIPOS: Record<Comprobante['tipo'], string> = { NV: 'Nota de venta', '03': 'Boleta', '01': 'Factura' };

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

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

export default function ComprobantesIndex({ sucursal, sucursales, comprobantes, entorno }: Props) {
    const puede = usePermisos();
    const [enviando, setEnviando] = useState<number | null>(null);

    const reenviar = (c: Comprobante) =>
        router.post(
            `/comprobantes/${c.id}/envio`,
            {},
            { preserveScroll: true, onStart: () => setEnviando(c.id), onFinish: () => setEnviando(null) },
        );

    const columnas = [
        {
            key: 'serie',
            label: 'Comprobante',
            render: (c: Comprobante) => (
                <span className="inline-flex items-center gap-2">
                    <FileText className="h-4 w-4 text-primary-600" />
                    <span>
                        <span className="block font-semibold text-warm-900">
                            {c.serie}-{c.numero}
                        </span>
                        <span className="block text-xs text-warm-500">{TIPOS[c.tipo]}</span>
                    </span>
                </span>
            ),
        },
        { key: 'emitido_en', label: 'Fecha', render: (c: Comprobante) => fecha(c.emitido_en) },
        {
            key: 'cliente_nombre',
            label: 'Cliente',
            render: (c: Comprobante) => (
                <span>
                    <span className="block">{c.cliente_nombre}</span>
                    {c.cliente_num_doc !== '00000000' && (
                        <span className="block text-xs text-warm-500">{c.cliente_num_doc}</span>
                    )}
                </span>
            ),
        },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            render: (c: Comprobante) => <span className="font-semibold">S/ {Number(c.total).toFixed(2)}</span>,
        },
        {
            key: 'estado',
            label: 'SUNAT',
            render: (c: Comprobante) => (
                <span className="block max-w-xs">
                    <Badge variant={ESTADOS[c.estado].variant}>{ESTADOS[c.estado].label}</Badge>
                    {c.sunat_mensaje && c.estado !== 'aceptado' && (
                        <span className="mt-0.5 block truncate text-xs text-warm-500" title={c.sunat_mensaje}>
                            {c.sunat_codigo && `${c.sunat_codigo} · `}
                            {c.sunat_mensaje}
                        </span>
                    )}
                </span>
            ),
        },
        {
            type: 'actions',
            width: '200px',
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

    return (
        <AppLayout title="Comprobantes">
            <Head title="Comprobantes" />
            <PageHeader
                title={`Comprobantes · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <div className="w-48">
                            <Select
                                value={sucursal.id}
                                icon={null}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    router.get(`/sucursales/${e.target.value}/comprobantes`)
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
        </AppLayout>
    );
}

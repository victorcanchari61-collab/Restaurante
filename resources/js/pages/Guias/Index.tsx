import { Head, router, useForm } from '@inertiajs/react';
import {
    Ban,
    CircleCheck,
    CircleX,
    Clock,
    Eye,
    FileCode2,
    FileText,
    PackageCheck,
    Pencil,
    Plus,
    Printer,
    RefreshCw,
    Send,
    ShieldCheck,
    Trash2,
    Truck,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    Alert,
    Badge,
    Button,
    ConResumen,
    DataTable,
    DetalleSheet,
    Input,
    LineCards,
    Modal,
    SearchSelect,
    Select,
    TarjetaResumen,
} from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado =
    | 'borrador'
    | 'pendiente'
    | 'enviando'
    | 'enviada'
    | 'aceptada'
    | 'observada'
    | 'rechazada'
    | 'error'
    | 'anulada';

interface Sucursal {
    id: number;
    nombre: string;
    direccion: string;
    ubigeo: string | null;
    codigo_establecimiento: string | null;
}

interface Item {
    id: number;
    insumo_id: number | null;
    codigo: string | null;
    descripcion: string;
    cantidad: string;
    unidad: string;
}

interface Guia {
    id: number;
    sucursal_id: number;
    documento: string;
    estado: Estado;
    entorno: string | null;
    emitida_en: string | null;
    traslado_en: string;
    motivo: string;
    motivo_descripcion: string | null;
    modalidad: '01' | '02';
    transportista_ruc: string | null;
    transportista_nombre: string | null;
    transportista_mtc: string | null;
    conductor_doc: string | null;
    conductor_nombres: string | null;
    conductor_apellidos: string | null;
    conductor_licencia: string | null;
    vehiculo_placa: string | null;
    peso_bruto: string;
    peso_unidad: string;
    bultos: number | null;
    partida_ubigeo: string;
    partida_direccion: string;
    partida_codigo: string | null;
    llegada_ubigeo: string;
    llegada_direccion: string;
    llegada_codigo: string | null;
    destino_sucursal_id: number | null;
    destinatario_tipo_doc: string;
    destinatario_num_doc: string;
    destinatario_nombre: string;
    proveedor_id: number | null;
    compra_id: number | null;
    doc_tipo: string | null;
    doc_numero: string | null;
    doc_ruc: string | null;
    observaciones: string | null;
    mover_stock: boolean;
    sunat_codigo: string | null;
    sunat_mensaje: string | null;
    tiene_xml: boolean;
    tiene_cdr: boolean;
    recibida_en: string | null;
    motivo_anulacion: string | null;
    items?: Item[];
    sucursal?: Sucursal | null;
    destino_sucursal?: Sucursal | null;
    user?: { name: string } | null;
    recibida_por?: { name: string } | null;
}

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
}

interface Proveedor {
    id: number;
    tipo_doc: string;
    num_doc: string | null;
    razon_social: string;
    direccion?: string | null;
}

interface Compra {
    id: number;
    tipo_doc: string;
    numero: string;
    proveedor_id: number | null;
    proveedor?: Proveedor | null;
}

interface Filtros {
    desde: string;
    hasta: string;
    motivo: string;
    estado: string;
}

interface Props {
    sucursal: Sucursal;
    sucursales: { id: number; nombre: string }[];
    guias: Guia[];
    filtros: Filtros;
    destinos: Sucursal[];
    empresa: { ruc: string; razon_social: string; entorno: string; lista: boolean } | null;
    proveedores: Proveedor[];
    compras: Compra[];
    insumos: Insumo[];
    motivos: Record<string, string>;
    unidades: string[];
    hoy: string;
}

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'green' | 'red' | 'amber' | 'blue' }> = {
    borrador: { label: 'Borrador', variant: 'gray' },
    pendiente: { label: 'Por enviar', variant: 'amber' },
    enviando: { label: 'Enviando', variant: 'blue' },
    enviada: { label: 'Esperando SUNAT', variant: 'blue' },
    aceptada: { label: 'Aceptada', variant: 'green' },
    observada: { label: 'Con observaciones', variant: 'green' },
    rechazada: { label: 'Rechazada', variant: 'red' },
    error: { label: 'Sin respuesta', variant: 'amber' },
    anulada: { label: 'Anulada', variant: 'gray' },
};

const MODALIDADES = { '01': 'Transporte público', '02': 'Transporte privado' };

const UNIDADES_GUIA: Record<string, string> = {
    KGM: 'Kilogramo',
    GRM: 'Gramo',
    LTR: 'Litro',
    MLT: 'Mililitro',
    NIU: 'Unidad',
    BX: 'Caja',
    PK: 'Paquete',
    ZZ: 'Otro',
};

const DOCS: Record<string, string> = { '01': 'Factura', '03': 'Boleta', '09': 'Guía de remisión' };
const TIPOS_DOC: Record<string, string> = { '6': 'RUC', '1': 'DNI', '4': 'Carné de extranjería' };

const porEnviar = (g: Guia) => ['borrador', 'pendiente', 'error', 'enviando'].includes(g.estado);
const valida = (g: Guia) => ['aceptada', 'observada'].includes(g.estado);
const anulable = (g: Guia) => ['pendiente', 'error', 'rechazada'].includes(g.estado);
const fecha = (s: string) => s.slice(0, 10).split('-').reverse().join('/');
const numero = (v: string) => String(Number(v));

export default function GuiasIndex(props: Props) {
    const { sucursal, sucursales, guias, filtros, empresa, motivos } = props;
    const puede = usePermisos();
    const [f, setF] = useState(filtros);
    const [editando, setEditando] = useState<Guia | 'nueva' | null>(null);
    const [viendo, setViendo] = useState<Guia | null>(null);
    const [anulando, setAnulando] = useState<Guia | null>(null);
    const [ocupada, setOcupada] = useState<number | null>(null);

    const filtrosPuestos = Object.values(f).filter((v) => v !== '').length;

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== ''));
        router.get(`/sucursales/${sucursal.id}/guias`, query, { preserveState: true, preserveScroll: true });
    }

    const accion = (g: Guia, ruta: string) =>
        router.post(
            `/guias/${g.id}/${ruta}`,
            {},
            { preserveScroll: true, onStart: () => setOcupada(g.id), onFinish: () => setOcupada(null) },
        );

    const sale = (g: Guia) => g.sucursal_id === sucursal.id;
    const porRecibir = (g: Guia) =>
        g.destino_sucursal_id === sucursal.id && valida(g) && !g.recibida_en && g.motivo === '04';
    const hacia = (g: Guia) => g.destino_sucursal?.nombre ?? (g.destinatario_nombre || g.llegada_direccion);

    const columnas = [
        {
            key: 'documento',
            label: 'Guía',
            getSearchValue: (g: Guia) => g.documento || 'Borrador',
            render: (g: Guia) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <Truck className="h-4 w-4 shrink-0 text-primary-600" />
                    {g.documento || <span className="text-warm-400">Borrador</span>}
                </span>
            ),
        },
        {
            key: 'traslado_en',
            label: 'Traslado',
            render: (g: Guia) => <span className="whitespace-nowrap">{fecha(g.traslado_en)}</span>,
        },
        {
            key: 'motivo',
            label: 'Motivo',
            getSearchValue: (g: Guia) => motivos[g.motivo],
            render: (g: Guia) => (
                <span className="block max-w-48 truncate" title={g.motivo_descripcion ?? motivos[g.motivo]}>
                    {g.motivo_descripcion ?? motivos[g.motivo]}
                </span>
            ),
        },
        {
            key: 'destino',
            label: 'Origen / destino',
            getSearchValue: (g: Guia) => `${g.sucursal?.nombre ?? ''} ${hacia(g)}`,
            render: (g: Guia) =>
                sale(g) ? (
                    <span className="whitespace-nowrap">→ {hacia(g)}</span>
                ) : (
                    <span className="whitespace-nowrap text-sky-700">← {g.sucursal?.nombre}</span>
                ),
        },
        {
            key: 'modalidad',
            label: 'Transporte',
            getSearchValue: (g: Guia) => `${MODALIDADES[g.modalidad]} ${g.vehiculo_placa ?? ''}`,
            render: (g: Guia) => (
                <span className="whitespace-nowrap">
                    {g.modalidad === '02' ? `Privado · ${g.vehiculo_placa}` : `Público · ${g.transportista_nombre}`}
                </span>
            ),
        },
        {
            key: 'peso_bruto',
            label: 'Peso',
            align: 'right',
            render: (g: Guia) => (
                <span className="whitespace-nowrap">
                    {numero(g.peso_bruto)} {g.peso_unidad === 'KGM' ? 'kg' : 't'}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'SUNAT',
            getSearchValue: (g: Guia) => ESTADOS[g.estado].label,
            render: (g: Guia) => (
                <span
                    className="inline-flex items-center gap-1"
                    title={
                        g.sunat_mensaje && !valida(g)
                            ? `${g.sunat_codigo ? `${g.sunat_codigo} · ` : ''}${g.sunat_mensaje}`
                            : undefined
                    }
                >
                    <Badge variant={ESTADOS[g.estado].variant}>{ESTADOS[g.estado].label}</Badge>
                    {g.recibida_en && <Badge variant="green">Recibida</Badge>}
                </span>
            ),
        },
        {
            type: 'actions',
            width: '260px',
            key: 'actions',
            label: 'Acciones',
            actions: (g: Guia) => (
                <>
                    <button
                        aria-label="Ver guía"
                        title="Ver guía"
                        onClick={() => setViendo(g)}
                        className={claseAccion('ver')}
                    >
                        <Eye className="h-4 w-4" />
                    </button>
                    {g.estado === 'borrador' && sale(g) && puede('guia.create') && (
                        <button
                            aria-label="Editar borrador"
                            title="Editar borrador"
                            onClick={() => setEditando(g)}
                            className={claseAccion('editar')}
                        >
                            <Pencil className="h-4 w-4" />
                        </button>
                    )}
                    {porEnviar(g) && sale(g) && puede('guia.emitir') && (
                        <button
                            aria-label={g.estado === 'borrador' ? 'Emitir y enviar' : 'Reenviar a SUNAT'}
                            title={g.estado === 'borrador' ? 'Emitir y enviar a SUNAT' : 'Reenviar a SUNAT'}
                            disabled={ocupada !== null || !empresa?.lista}
                            onClick={() => accion(g, 'envio')}
                            className={claseAccion('enviar')}
                        >
                            <Send className={cn('h-4 w-4', ocupada === g.id && 'animate-pulse')} />
                        </button>
                    )}
                    {g.estado === 'enviada' && sale(g) && puede('guia.emitir') && (
                        <button
                            aria-label="Consultar estado"
                            title="Consultar estado en SUNAT"
                            disabled={ocupada !== null}
                            onClick={() => accion(g, 'consulta')}
                            className={claseAccion('enviar')}
                        >
                            <RefreshCw className={cn('h-4 w-4', ocupada === g.id && 'animate-spin')} />
                        </button>
                    )}
                    {porRecibir(g) && puede('guia.recibir') && (
                        <button
                            aria-label="Confirmar recepción"
                            title="Confirmar que llegó"
                            disabled={ocupada !== null}
                            onClick={() => accion(g, 'recepcion')}
                            className={claseAccion('confirmar')}
                        >
                            <PackageCheck className="h-4 w-4" />
                        </button>
                    )}
                    <a
                        href={`/guias/${g.id}/archivos/a4`}
                        target="_blank"
                        rel="noreferrer"
                        aria-label="Imprimir A4"
                        title="Hoja A4"
                        className={claseAccion('documento')}
                    >
                        <FileText className="h-4 w-4" />
                    </a>
                    <a
                        href={`/guias/${g.id}/archivos/ticket`}
                        target="_blank"
                        rel="noreferrer"
                        aria-label="Imprimir ticket"
                        title="Ticket 80 mm"
                        className={claseAccion('imprimir')}
                    >
                        <Printer className="h-4 w-4" />
                    </a>
                    {g.tiene_xml && (
                        <a
                            href={`/guias/${g.id}/archivos/xml`}
                            aria-label="Descargar XML"
                            title="XML firmado"
                            className={claseAccion('codigo')}
                        >
                            <FileCode2 className="h-4 w-4" />
                        </a>
                    )}
                    {g.tiene_cdr && (
                        <a
                            href={`/guias/${g.id}/archivos/cdr`}
                            aria-label="Descargar CDR"
                            title="Constancia de SUNAT (CDR)"
                            className={claseAccion('confirmar')}
                        >
                            <ShieldCheck className="h-4 w-4" />
                        </a>
                    )}
                    {anulable(g) && sale(g) && puede('guia.anular') && (
                        <button
                            aria-label="Anular"
                            title="Anular en el sistema"
                            onClick={() => setAnulando(g)}
                            className={claseAccion('anular')}
                        >
                            <Ban className="h-4 w-4" />
                        </button>
                    )}
                    {g.estado === 'borrador' && sale(g) && puede('guia.create') && (
                        <button
                            aria-label="Eliminar borrador"
                            title="Eliminar borrador"
                            onClick={() => {
                                if (confirm('¿Eliminar este borrador?'))
                                    router.delete(`/guias/${g.id}`, { preserveScroll: true });
                            }}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    const cuenta = (condicion: (g: Guia) => boolean) => guias.filter(condicion).length;

    return (
        <AppLayout title="Guías de remisión">
            <Head title="Guías de remisión" />
            <PageHeader
                title={`Guías de remisión · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/guias`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('guia.create') && (
                            <CreateButton onClick={() => setEditando('nueva')}>Nueva guía</CreateButton>
                        )}
                    </div>
                }
            />

            {empresa?.entorno === 'beta' && (
                <Alert variant="warning" className="mb-4">
                    Las guías se envían al entorno de <strong>pruebas</strong>: no tienen validez tributaria.
                </Alert>
            )}
            {!empresa?.lista && (
                <Alert variant="info" className="mb-4">
                    Para emitir guías configura la clave SOL, el certificado y las credenciales de la API de SUNAT en
                    Configuración › Facturación.
                </Alert>
            )}

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen label="Guías" valor={guias.length} icono={Truck} tono="modulo" />
                        <TarjetaResumen
                            label="Por enviar"
                            valor={cuenta((g) => ['borrador', 'pendiente', 'error'].includes(g.estado))}
                            icono={Send}
                            tono="ambar"
                        />
                        <TarjetaResumen
                            label="Esperando SUNAT"
                            valor={cuenta((g) => ['enviando', 'enviada'].includes(g.estado))}
                            icono={Clock}
                        />
                        <TarjetaResumen label="Aceptadas" valor={cuenta(valida)} icono={CircleCheck} tono="verde" />
                        <TarjetaResumen
                            label="Rechazadas"
                            valor={cuenta((g) => g.estado === 'rechazada')}
                            icono={CircleX}
                            tono="rojo"
                        />
                        <TarjetaResumen label="Por recibir" valor={cuenta(porRecibir)} icono={PackageCheck} />
                    </>
                }
            >
                <DataTable
                    columns={columnas}
                    rows={guias}
                    searchPlaceholder="Buscar por guía, destino o placa..."
                    filtrosExtraActivos={filtrosPuestos}
                    onRestablecerFiltrosExtra={() => buscar({ desde: '', hasta: '', motivo: '', estado: '' })}
                    filtrosExtra={
                        <>
                            <div className="grid grid-cols-2 gap-2">
                                <Input
                                    label="Traslado desde"
                                    type="date"
                                    value={f.desde}
                                    max={f.hasta || undefined}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ desde: e.target.value })}
                                />
                                <Input
                                    label="Hasta"
                                    type="date"
                                    value={f.hasta}
                                    min={f.desde || undefined}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ hasta: e.target.value })}
                                />
                            </div>
                            <Select
                                label="Motivo"
                                value={f.motivo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ motivo: e.target.value })}
                                options={[
                                    { value: '', label: 'Todos' },
                                    ...Object.entries(motivos).map(([value, label]) => ({ value, label })),
                                ]}
                            />
                            <Select
                                label="Estado"
                                value={f.estado}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ estado: e.target.value })}
                                options={[
                                    { value: '', label: 'Todos' },
                                    ...Object.entries(ESTADOS).map(([value, e]) => ({ value, label: e.label })),
                                ]}
                            />
                        </>
                    }
                />
            </ConResumen>

            {editando && (
                <GuiaModal {...props} guia={editando === 'nueva' ? null : editando} onClose={() => setEditando(null)} />
            )}
            {viendo && <DetalleGuia guia={viendo} motivos={motivos} onClose={() => setViendo(null)} />}
            {anulando && <AnularModal guia={anulando} onClose={() => setAnulando(null)} />}
        </AppLayout>
    );
}

function DetalleGuia({
    guia: g,
    motivos,
    onClose,
}: {
    guia: Guia;
    motivos: Record<string, string>;
    onClose: () => void;
}) {
    const resumen = [
        { label: 'Estado', value: ESTADOS[g.estado].label + (g.recibida_en ? ' · recibida' : '') },
        { label: 'Fecha', value: fecha(g.traslado_en) },
        { label: 'Motivo', value: g.motivo_descripcion ?? motivos[g.motivo] },
        {
            label: 'Destinatario',
            value: `${TIPOS_DOC[g.destinatario_tipo_doc] ?? ''} ${g.destinatario_num_doc} · ${g.destinatario_nombre}`,
        },
        { label: 'Partida', value: `${g.partida_direccion} (${g.partida_ubigeo})` },
        { label: 'Llegada', value: `${g.llegada_direccion} (${g.llegada_ubigeo})` },
        g.modalidad === '02'
            ? {
                  label: 'Conductor',
                  value: `${g.conductor_nombres} ${g.conductor_apellidos} · DNI ${g.conductor_doc} · ${g.conductor_licencia}`,
              }
            : { label: 'Transporte', value: `${g.transportista_nombre} · RUC ${g.transportista_ruc}` },
        ...(g.vehiculo_placa ? [{ label: 'Placa', value: g.vehiculo_placa }] : []),
        { label: 'Peso', value: `${numero(g.peso_bruto)} ${g.peso_unidad}` },
        ...(g.bultos ? [{ label: 'Bultos', value: g.bultos }] : []),
        ...(g.doc_tipo ? [{ label: 'Doc.', value: `${DOCS[g.doc_tipo]} ${g.doc_numero}` }] : []),
        ...(g.observaciones ? [{ label: 'Obs.', value: g.observaciones }] : []),
        ...(g.sunat_mensaje
            ? [{ label: 'SUNAT', value: `${g.sunat_codigo ? `${g.sunat_codigo} · ` : ''}${g.sunat_mensaje}` }]
            : []),
        ...(g.recibida_por ? [{ label: 'Registró', value: `Recibió ${g.recibida_por.name}` }] : []),
        ...(g.motivo_anulacion ? [{ label: 'Anulada', value: g.motivo_anulacion }] : []),
    ];
    const items = g.items ?? [];

    return (
        <DetalleSheet open onClose={onClose} title={`Guía ${g.documento || '(borrador)'}`} summary={resumen}>
            <table className="hidden w-full text-sm md:table">
                <thead>
                    <tr className="border-b border-warm-200 text-left text-warm-500">
                        <th className="py-2">Código</th>
                        <th className="py-2">Descripción</th>
                        <th className="py-2 text-right">Cantidad</th>
                        <th className="py-2 text-right">Unidad</th>
                    </tr>
                </thead>
                <tbody>
                    {items.map((i) => (
                        <tr key={i.id} className="border-b border-warm-100">
                            <td className="py-2 text-warm-500">{i.codigo ?? '—'}</td>
                            <td className="py-2">{i.descripcion}</td>
                            <td className="py-2 text-right font-semibold">{numero(i.cantidad)}</td>
                            <td className="py-2 text-right">{UNIDADES_GUIA[i.unidad] ?? i.unidad}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
            <LineCards
                items={items.map((i) => ({
                    key: i.id,
                    title: i.descripcion,
                    subtitle: i.codigo ?? undefined,
                    fields: [
                        { label: 'Cantidad', value: numero(i.cantidad) },
                        { label: 'Unidad', value: UNIDADES_GUIA[i.unidad] ?? i.unidad },
                    ],
                }))}
            />
        </DetalleSheet>
    );
}

function AnularModal({ guia, onClose }: { guia: Guia; onClose: () => void }) {
    const form = useForm({ motivo: '' });

    function anular(e: FormEvent) {
        e.preventDefault();
        form.post(`/guias/${guia.id}/anulacion`, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title={`Anular guía ${guia.documento}`}
            size="md"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-anular" variant="danger" loading={form.processing}>
                        Anular
                    </Button>
                </>
            }
        >
            <form id="form-anular" onSubmit={anular} className="space-y-3">
                {(form.errors as Record<string, string>).guia && (
                    <Alert variant="error">{(form.errors as Record<string, string>).guia}</Alert>
                )}
                <Input
                    label="Motivo"
                    opcional
                    value={form.data.motivo}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('motivo', e.target.value)}
                    error={form.errors.motivo}
                />
            </form>
        </Modal>
    );
}

interface Linea {
    insumo_id: number | '';
    descripcion: string;
    unidad: string;
    cantidad: string;
}

const OTRO = -1;

function GuiaModal({
    sucursal,
    destinos,
    empresa,
    proveedores,
    compras,
    insumos,
    motivos,
    unidades,
    hoy,
    guia,
    onClose,
}: Props & { guia: Guia | null; onClose: () => void }) {
    const form = useForm({
        traslado_en: guia?.traslado_en.slice(0, 10) ?? hoy,
        motivo: guia?.motivo ?? '04',
        motivo_descripcion: guia?.motivo_descripcion ?? '',
        modalidad: guia?.modalidad ?? ('02' as '01' | '02'),
        transportista_ruc: guia?.transportista_ruc ?? '',
        transportista_nombre: guia?.transportista_nombre ?? '',
        transportista_mtc: guia?.transportista_mtc ?? '',
        conductor_doc: guia?.conductor_doc ?? '',
        conductor_nombres: guia?.conductor_nombres ?? '',
        conductor_apellidos: guia?.conductor_apellidos ?? '',
        conductor_licencia: guia?.conductor_licencia ?? '',
        vehiculo_placa: guia?.vehiculo_placa ?? '',
        peso_bruto: guia ? numero(guia.peso_bruto) : '',
        peso_unidad: guia?.peso_unidad ?? 'KGM',
        bultos: guia?.bultos ? String(guia.bultos) : '',
        partida_ubigeo: guia?.partida_ubigeo ?? sucursal.ubigeo ?? '',
        partida_direccion: guia?.partida_direccion ?? sucursal.direccion,
        partida_codigo: guia?.partida_codigo ?? sucursal.codigo_establecimiento ?? '',
        destino_sucursal_id: (guia?.destino_sucursal_id ?? '') as number | '',
        llegada_ubigeo: guia?.llegada_ubigeo ?? '',
        llegada_direccion: guia?.llegada_direccion ?? '',
        llegada_codigo: guia?.llegada_codigo ?? '',
        destinatario_tipo_doc: guia?.destinatario_tipo_doc ?? '6',
        destinatario_num_doc: guia?.destinatario_num_doc ?? '',
        destinatario_nombre: guia?.destinatario_nombre ?? '',
        proveedor_id: (guia?.proveedor_id ?? '') as number | '',
        compra_id: (guia?.compra_id ?? '') as number | '',
        doc_tipo: guia?.doc_tipo ?? '',
        doc_numero: guia?.doc_numero ?? '',
        doc_ruc: guia?.doc_ruc ?? '',
        observaciones: guia?.observaciones ?? '',
        mover_stock: guia?.mover_stock ?? true,
        items: (guia?.items?.map((i) => ({
            insumo_id: i.insumo_id ?? OTRO,
            descripcion: i.descripcion,
            unidad: i.unidad,
            cantidad: numero(i.cantidad),
        })) ?? [{ insumo_id: '', descripcion: '', unidad: 'NIU', cantidad: '' }]) as Linea[],
    });
    const errores = form.errors as Record<string, string>;
    const d = form.data;
    const propio = d.motivo === '04';
    const conCompra = d.compra_id !== '';

    const elegirDestino = (id: number) => {
        const s = destinos.find((x) => x.id === id);
        form.setData((x) => ({
            ...x,
            destino_sucursal_id: id || '',
            llegada_ubigeo: s?.ubigeo ?? x.llegada_ubigeo,
            llegada_direccion: s?.direccion ?? x.llegada_direccion,
            llegada_codigo: s?.codigo_establecimiento ?? '',
        }));
    };

    const elegirProveedor = (id: number) => {
        const p = proveedores.find((x) => x.id === id);
        form.setData((x) => ({
            ...x,
            proveedor_id: id || '',
            destinatario_tipo_doc: p?.tipo_doc === 'ruc' ? '6' : p?.tipo_doc === 'dni' ? '1' : x.destinatario_tipo_doc,
            destinatario_num_doc: p?.num_doc ?? x.destinatario_num_doc,
            destinatario_nombre: p?.razon_social ?? x.destinatario_nombre,
        }));
    };

    const cambiar = (n: number, cambio: Partial<Linea>) =>
        form.setData(
            'items',
            d.items.map((l, i) => (i === n ? { ...l, ...cambio } : l)),
        );

    function guardar(e: FormEvent) {
        e.preventDefault();
        const nulo = (v: string) => (v.trim() === '' ? null : v.trim());
        form.transform((x) => ({
            ...x,
            motivo_descripcion: x.motivo === '13' ? nulo(x.motivo_descripcion) : null,
            transportista_ruc: nulo(x.transportista_ruc),
            transportista_nombre: nulo(x.transportista_nombre),
            transportista_mtc: nulo(x.transportista_mtc),
            conductor_doc: nulo(x.conductor_doc),
            conductor_nombres: nulo(x.conductor_nombres),
            conductor_apellidos: nulo(x.conductor_apellidos),
            conductor_licencia: nulo(x.conductor_licencia),
            vehiculo_placa: nulo(x.vehiculo_placa),
            peso_bruto: x.peso_bruto || '0',
            bultos: x.bultos ? Number(x.bultos) : null,
            partida_codigo: nulo(x.partida_codigo),
            llegada_codigo: nulo(x.llegada_codigo),
            destino_sucursal_id: propio ? x.destino_sucursal_id || null : null,
            destinatario_tipo_doc: propio ? null : x.destinatario_tipo_doc,
            destinatario_num_doc: propio ? null : nulo(x.destinatario_num_doc),
            destinatario_nombre: propio ? null : nulo(x.destinatario_nombre),
            proveedor_id: x.proveedor_id || null,
            compra_id: x.compra_id || null,
            doc_tipo: conCompra ? null : nulo(x.doc_tipo),
            doc_numero: conCompra ? null : nulo(x.doc_numero),
            doc_ruc: conCompra ? null : nulo(x.doc_ruc),
            observaciones: nulo(x.observaciones),
            mover_stock: propio && x.mover_stock,
            items: x.items.map((l) => ({
                insumo_id: Number(l.insumo_id) > 0 ? l.insumo_id : null,
                descripcion: Number(l.insumo_id) > 0 ? null : l.descripcion,
                unidad: Number(l.insumo_id) > 0 ? null : l.unidad,
                cantidad: l.cantidad || '0',
            })),
        }));
        const opciones = { preserveScroll: true, onSuccess: onClose };
        if (guia) form.put(`/guias/${guia.id}`, opciones);
        else form.post(`/sucursales/${sucursal.id}/guias`, opciones);
    }

    type Datos = typeof d;
    type Texto = { [K in keyof Datos]: Datos[K] extends string ? K : never }[keyof Datos];
    const texto = (campo: Texto, label: string, extra: Record<string, unknown> = {}) => (
        <Input
            label={label}
            value={d[campo]}
            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData(campo, e.target.value)}
            error={errores[campo]}
            {...extra}
        />
    );

    return (
        <Modal
            open
            onClose={onClose}
            title={guia ? 'Editar borrador' : 'Nueva guía de remisión'}
            size="3xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-guia" loading={form.processing}>
                        Guardar borrador
                    </Button>
                </>
            }
        >
            <form id="form-guia" onSubmit={guardar} className="space-y-4">
                <div className="grid grid-cols-4 gap-3">
                    <div className="col-span-2">
                        <Select
                            label="Motivo"
                            icon={null}
                            value={d.motivo}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('motivo', e.target.value)}
                            error={errores.motivo}
                            options={Object.entries(motivos).map(([value, label]) => ({
                                value,
                                label: `${value} · ${label}`,
                            }))}
                        />
                    </div>
                    {texto('traslado_en', 'Inicio del traslado', { type: 'date', min: hoy })}
                    <Select
                        label="Modalidad"
                        icon={null}
                        value={d.modalidad}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            form.setData('modalidad', e.target.value as '01' | '02')
                        }
                        error={errores.modalidad}
                        options={Object.entries(MODALIDADES).map(([value, label]) => ({ value, label }))}
                    />
                    {d.motivo === '13' && (
                        <div className="col-span-4">{texto('motivo_descripcion', 'Descripción del motivo')}</div>
                    )}
                </div>

                {propio ? (
                    <div className="grid grid-cols-4 gap-3">
                        <div className="col-span-2">
                            <Select
                                label="Sucursal de destino"
                                icon={null}
                                value={d.destino_sucursal_id}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => elegirDestino(Number(e.target.value))}
                                error={errores.destino_sucursal_id}
                                options={[
                                    { value: '', label: 'Elige la sucursal' },
                                    ...destinos.map((s) => ({ value: s.id, label: s.nombre })),
                                ]}
                            />
                        </div>
                        <p className="col-span-2 self-end pb-2 text-sm text-warm-500">
                            Destinatario: {empresa ? `${empresa.razon_social} (RUC ${empresa.ruc})` : 'la empresa'}
                        </p>
                    </div>
                ) : (
                    <div className="grid grid-cols-4 gap-3">
                        <div className="col-span-4">
                            <SearchSelect
                                label="Proveedor"
                                opcional
                                value={d.proveedor_id}
                                onChange={(id: number) => elegirProveedor(Number(id))}
                                placeholder="Busca un proveedor para llenar el destinatario"
                                options={proveedores.map((p) => ({
                                    value: p.id,
                                    label: p.razon_social,
                                    detalle: p.num_doc ?? undefined,
                                }))}
                            />
                        </div>
                        <Select
                            label="Documento"
                            icon={null}
                            value={d.destinatario_tipo_doc}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                form.setData('destinatario_tipo_doc', e.target.value)
                            }
                            error={errores.destinatario_tipo_doc}
                            options={Object.entries(TIPOS_DOC).map(([value, label]) => ({ value, label }))}
                        />
                        {texto('destinatario_num_doc', 'Número')}
                        <div className="col-span-2">{texto('destinatario_nombre', 'Destinatario')}</div>
                    </div>
                )}

                <div className="grid grid-cols-[7rem_1fr_6rem] gap-3">
                    {texto('partida_ubigeo', 'Ubigeo partida', { placeholder: '150122', maxLength: 6 })}
                    {texto('partida_direccion', 'Dirección de partida')}
                    {texto('partida_codigo', 'Estab.', { opcional: true, placeholder: '0000', maxLength: 4 })}
                    {texto('llegada_ubigeo', 'Ubigeo llegada', { placeholder: '150131', maxLength: 6 })}
                    {texto('llegada_direccion', 'Dirección de llegada')}
                    {texto('llegada_codigo', 'Estab.', { opcional: true, placeholder: '0001', maxLength: 4 })}
                </div>

                {d.modalidad === '02' ? (
                    <div className="grid grid-cols-4 gap-3">
                        {texto('conductor_doc', 'DNI del conductor', { maxLength: 8 })}
                        {texto('conductor_nombres', 'Nombres')}
                        {texto('conductor_apellidos', 'Apellidos')}
                        {texto('conductor_licencia', 'Licencia', { placeholder: 'Q12345678' })}
                        {texto('vehiculo_placa', 'Placa', { placeholder: 'ABC-123' })}
                    </div>
                ) : (
                    <div className="grid grid-cols-4 gap-3">
                        {texto('transportista_ruc', 'RUC del transportista', { maxLength: 11 })}
                        <div className="col-span-2">{texto('transportista_nombre', 'Razón social')}</div>
                        {texto('transportista_mtc', 'Registro MTC', { opcional: true })}
                    </div>
                )}

                <div className="grid grid-cols-4 gap-3">
                    {texto('peso_bruto', 'Peso bruto', { type: 'number', step: '0.001', min: '0' })}
                    <Select
                        label="Unidad"
                        icon={null}
                        value={d.peso_unidad}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('peso_unidad', e.target.value)}
                        options={[
                            { value: 'KGM', label: 'Kilogramos' },
                            { value: 'TNE', label: 'Toneladas' },
                        ]}
                    />
                    {texto('bultos', 'Bultos', { type: 'number', min: '0', opcional: true })}
                    <Select
                        label="Compra relacionada"
                        icon={null}
                        opcional
                        value={d.compra_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            form.setData('compra_id', e.target.value ? Number(e.target.value) : '')
                        }
                        error={errores.compra_id}
                        options={[
                            { value: '', label: 'Ninguna' },
                            ...compras.map((c) => ({
                                value: c.id,
                                label: `${c.numero} · ${c.proveedor?.razon_social ?? ''}`,
                            })),
                        ]}
                    />
                    {!conCompra && (
                        <>
                            <Select
                                label="Documento relacionado"
                                icon={null}
                                opcional
                                value={d.doc_tipo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    form.setData('doc_tipo', e.target.value)
                                }
                                error={errores.doc_tipo}
                                options={[
                                    { value: '', label: 'Ninguno' },
                                    ...Object.entries(DOCS).map(([value, label]) => ({ value, label })),
                                ]}
                            />
                            {d.doc_tipo !== '' && (
                                <>
                                    {texto('doc_numero', 'Número', { placeholder: 'F001-123' })}
                                    {texto('doc_ruc', 'RUC del emisor', { opcional: true, maxLength: 11 })}
                                </>
                            )}
                        </>
                    )}
                </div>

                {errores.items && <Alert variant="error">{errores.items}</Alert>}
                <div className="space-y-2">
                    {d.items.map((l, n) => {
                        const insumo = insumos.find((i) => i.id === l.insumo_id);
                        return (
                            <div key={n} className="rounded-xl border border-slate-200 p-3">
                                <div className="grid grid-cols-[1fr_8rem_auto] items-start gap-2">
                                    <SearchSelect
                                        label="Bien"
                                        value={l.insumo_id}
                                        onChange={(id: number) => cambiar(n, { insumo_id: Number(id) || '' })}
                                        placeholder="Busca un insumo…"
                                        error={errores[`items.${n}.insumo_id`] ?? errores[`items.${n}.descripcion`]}
                                        options={[
                                            ...insumos.map((i) => ({
                                                value: i.id,
                                                label: i.nombre,
                                                detalle: i.unidad,
                                            })),
                                            { value: OTRO, label: 'Otro bien', detalle: 'Se describe a mano' },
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
                                {l.insumo_id === OTRO && (
                                    <div className="mt-2 grid grid-cols-[1fr_10rem] gap-2">
                                        <Input
                                            label="Descripción"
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
                                            options={unidades.map((u) => ({ value: u, label: UNIDADES_GUIA[u] ?? u }))}
                                        />
                                    </div>
                                )}
                            </div>
                        );
                    })}
                    <Button
                        type="button"
                        variant="ghost"
                        size="sm"
                        onClick={() =>
                            form.setData('items', [
                                ...d.items,
                                { insumo_id: '', descripcion: '', unidad: 'NIU', cantidad: '' },
                            ])
                        }
                    >
                        <Plus className="h-4 w-4" /> Agregar bien
                    </Button>
                </div>

                {propio && (
                    <label className="flex items-center gap-2 text-sm text-warm-700">
                        <input
                            type="checkbox"
                            checked={d.mover_stock}
                            onChange={(e) => form.setData('mover_stock', e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 text-primary-600"
                        />
                        Mover el stock al confirmar la recepción en el destino
                    </label>
                )}
                {texto('observaciones', 'Observaciones', { opcional: true, maxLength: 250 })}
            </form>
        </Modal>
    );
}

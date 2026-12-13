import { Head, router, useForm } from '@inertiajs/react';
import {
    BadgeCheck,
    Building2,
    FileKey2,
    FlaskConical,
    Hash,
    ImageIcon,
    KeyRound,
    Landmark,
    MapPin,
    Pencil,
    Percent,
    Plus,
    Rocket,
    Trash2,
    Upload,
    User,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, DataTable, Input, Modal, Seccion, Select, Tabs } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';

type Tipo = 'NV' | '03' | '01' | '07' | '08' | '09';

interface Emisor {
    ruc: string;
    razon_social: string;
    nombre_comercial: string | null;
    direccion: string;
    ubigeo: string;
    departamento: string;
    provincia: string;
    distrito: string;
    tasa_igv: string;
    cuenta_detracciones: string | null;
    agente_retencion: boolean;
    retencion_tasa: string;
    retencion_minimo: string;
    entorno: 'beta' | 'produccion';
    usuario_sol: string | null;
    certificado_titular: string | null;
    certificado_vence: string | null;
    gre_client_id: string | null;
}

interface Serie {
    id: number;
    tipo: Tipo;
    serie: string;
    ultimo: number;
}

interface Props {
    emisor: Emisor | null;
    tieneClave: boolean;
    tieneSecretoGre: boolean;
    listo: boolean;
    sucursales: { id: number; nombre: string; series: Serie[] }[];
    prueba: { ruc: string; usuario: string; clave: string };
    detracciones: CodigoDetraccion[];
    logo: string | null;
}

interface CodigoDetraccion {
    id: number;
    codigo: string;
    descripcion: string;
    porcentaje: string;
    minimo: string;
    activo: boolean;
}

const TIPOS: Record<Tipo, string> = {
    '01': 'Factura',
    '03': 'Boleta',
    NV: 'Nota de venta',
    '07': 'Nota de crédito',
    '08': 'Nota de débito',
    '09': 'Guía de remisión',
};
const EJEMPLO: Record<Tipo, string> = {
    '01': 'F001',
    '03': 'B001',
    NV: 'NV01',
    '07': 'FC01',
    '08': 'FD01',
    '09': 'T001',
};
const opciones = { preserveScroll: true };

export default function FacturacionIndex({
    emisor,
    tieneClave,
    tieneSecretoGre,
    listo,
    sucursales,
    prueba,
    detracciones,
    logo,
}: Props) {
    const form = useForm({
        ruc: emisor?.ruc ?? '',
        razon_social: emisor?.razon_social ?? '',
        nombre_comercial: emisor?.nombre_comercial ?? '',
        direccion: emisor?.direccion ?? '',
        ubigeo: emisor?.ubigeo ?? '',
        departamento: emisor?.departamento ?? '',
        provincia: emisor?.provincia ?? '',
        distrito: emisor?.distrito ?? '',
        tasa_igv: emisor?.tasa_igv ?? '18',
        entorno: emisor?.entorno ?? 'beta',
        usuario_sol: emisor?.usuario_sol ?? '',
        clave_sol: '',
    });

    const [editando, setEditando] = useState(false);
    const [vista, setVista] = useState('empresa');

    const abrirDatos = () => {
        form.clearErrors();
        form.setData('clave_sol', '');
        setEditando(true);
    };

    const guardar = (e: FormEvent) => {
        e.preventDefault();
        form.put('/facturacion', {
            ...opciones,
            onSuccess: () => {
                form.setData('clave_sol', '');
                setEditando(false);
            },
        });
    };

    const usarPrueba = () =>
        form.setData((d) => ({
            ...d,
            entorno: 'beta',
            ruc: prueba.ruc,
            usuario_sol: prueba.usuario,
            clave_sol: prueba.clave,
        }));

    return (
        <AppLayout title="Facturación">
            <Head title="Facturación electrónica" />
            <PageHeader
                title="Facturación electrónica"
                actions={
                    emisor && (
                        <Badge variant={emisor.entorno === 'beta' ? 'amber' : 'green'}>
                            {emisor.entorno === 'beta' ? 'Modo beta (pruebas)' : 'Producción'}
                        </Badge>
                    )
                }
            />

            {!listo ? (
                <Alert variant="warning" className="mb-4">
                    Para emitir boletas y facturas completa los datos de la empresa, la clave SOL y el certificado. Las
                    notas de venta funcionan sin esto.
                </Alert>
            ) : (
                emisor?.entorno === 'beta' && (
                    <Alert variant="info" className="mb-4">
                        Estás en <strong>beta</strong>: SUNAT recibe los comprobantes en su servidor de pruebas y no
                        tienen validez. Cuando tengas tu certificado y clave SOL reales, cambia a producción.
                    </Alert>
                )
            )}

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'empresa', label: 'Empresa y SUNAT', icon: Building2 },
                        { key: 'detracciones', label: 'Detracciones', icon: Landmark },
                        { key: 'logo', label: 'Logo', icon: ImageIcon },
                    ]}
                    value={vista}
                    onChange={setVista}
                />
            </div>

            {vista === 'empresa' && (
                <div className="grid gap-4 xl:grid-cols-2">
                    <Seccion
                        title="Empresa y conexión con SUNAT"
                        extra={
                            <Button type="button" variant="secondary" size="sm" onClick={abrirDatos}>
                                <Pencil className="h-4 w-4" /> {emisor ? 'Editar datos' : 'Configurar'}
                            </Button>
                        }
                    >
                        {emisor ? (
                            <dl className="grid gap-x-4 gap-y-3 text-sm sm:grid-cols-2">
                                <Dato label="RUC" valor={emisor.ruc} />
                                <Dato label="IGV" valor={`${Number(emisor.tasa_igv)}%`} />
                                <Dato label="Razón social" valor={emisor.razon_social} ancho />
                                {emisor.nombre_comercial && (
                                    <Dato label="Nombre comercial" valor={emisor.nombre_comercial} ancho />
                                )}
                                <Dato
                                    label="Dirección fiscal"
                                    valor={`${emisor.direccion} · ${emisor.distrito}, ${emisor.provincia}, ${emisor.departamento} (${emisor.ubigeo})`}
                                    ancho
                                />
                                <Dato
                                    label="Entorno"
                                    valor={emisor.entorno === 'beta' ? 'Beta (pruebas)' : 'Producción'}
                                />
                                <Dato
                                    label="Usuario SOL"
                                    valor={`${emisor.usuario_sol ?? '—'} · clave ${tieneClave ? 'guardada' : 'pendiente'}`}
                                />
                            </dl>
                        ) : (
                            <p className="text-sm text-slate-500">Aún no hay datos de la empresa.</p>
                        )}
                    </Seccion>

                    <div className="space-y-4">
                        <Certificado emisor={emisor} />
                        <CredencialesGre emisor={emisor} tieneSecreto={tieneSecretoGre} />
                        <Series sucursales={sucursales} />
                    </div>
                </div>
            )}

            {vista === 'detracciones' && <Tributos emisor={emisor} codigos={detracciones} />}
            {vista === 'logo' && <Logo emisor={emisor} logo={logo} />}

            <Modal
                open={editando}
                onClose={() => setEditando(false)}
                title="Empresa y conexión con SUNAT"
                size="2xl"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEditando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-emisor" loading={form.processing}>
                            Guardar datos
                        </Button>
                    </>
                }
            >
                <form id="form-emisor" onSubmit={guardar} className="space-y-4">
                    <Seccion title="Empresa">
                        <div className="grid gap-3 sm:grid-cols-2">
                            <Input
                                label="RUC"
                                icon={Hash}
                                inputMode="numeric"
                                maxLength={11}
                                value={form.data.ruc}
                                onChange={(e) => form.setData('ruc', e.target.value.trim())}
                                error={form.errors.ruc}
                            />
                            <Input
                                label="IGV (%)"
                                icon={Percent}
                                type="number"
                                min="0"
                                max="50"
                                step="0.01"
                                value={form.data.tasa_igv}
                                onChange={(e) => form.setData('tasa_igv', e.target.value)}
                                error={form.errors.tasa_igv}
                            />
                            <div className="sm:col-span-2">
                                <Input
                                    label="Razón social"
                                    icon={Building2}
                                    value={form.data.razon_social}
                                    onChange={(e) => form.setData('razon_social', e.target.value)}
                                    error={form.errors.razon_social}
                                />
                            </div>
                            <div className="sm:col-span-2">
                                <Input
                                    label="Nombre comercial"
                                    opcional
                                    value={form.data.nombre_comercial}
                                    onChange={(e) => form.setData('nombre_comercial', e.target.value)}
                                    error={form.errors.nombre_comercial}
                                />
                            </div>
                            <div className="sm:col-span-2">
                                <Input
                                    label="Dirección fiscal"
                                    icon={MapPin}
                                    value={form.data.direccion}
                                    onChange={(e) => form.setData('direccion', e.target.value)}
                                    error={form.errors.direccion}
                                />
                            </div>
                            <Input
                                label="Ubigeo"
                                inputMode="numeric"
                                maxLength={6}
                                placeholder="150122"
                                value={form.data.ubigeo}
                                onChange={(e) => form.setData('ubigeo', e.target.value.trim())}
                                error={form.errors.ubigeo}
                            />
                            <Input
                                label="Departamento"
                                value={form.data.departamento}
                                onChange={(e) => form.setData('departamento', e.target.value)}
                                error={form.errors.departamento}
                            />
                            <Input
                                label="Provincia"
                                value={form.data.provincia}
                                onChange={(e) => form.setData('provincia', e.target.value)}
                                error={form.errors.provincia}
                            />
                            <Input
                                label="Distrito"
                                value={form.data.distrito}
                                onChange={(e) => form.setData('distrito', e.target.value)}
                                error={form.errors.distrito}
                            />
                        </div>
                    </Seccion>

                    <Seccion
                        title="Conexión con SUNAT"
                        extra={
                            form.data.entorno === 'beta' && (
                                <Button type="button" variant="secondary" size="sm" onClick={usarPrueba}>
                                    <FlaskConical className="h-4 w-4" /> Usar datos de prueba
                                </Button>
                            )
                        }
                    >
                        <div className="mb-3 grid grid-cols-2 gap-2">
                            {(
                                [
                                    ['beta', 'Beta (pruebas)', FlaskConical, 'Para probar: SUNAT no le da validez.'],
                                    ['produccion', 'Producción', Rocket, 'Comprobantes reales, con validez.'],
                                ] as const
                            ).map(([valor, label, Icono, ayuda]) => (
                                <button
                                    key={valor}
                                    type="button"
                                    onClick={() => form.setData('entorno', valor)}
                                    className={cn(
                                        'cursor-pointer rounded-xl border p-3 text-left transition',
                                        form.data.entorno === valor
                                            ? 'border-primary-600 bg-primary-50 ring-2 ring-primary-600/30'
                                            : 'border-slate-200 hover:border-slate-300',
                                    )}
                                >
                                    <span className="flex items-center gap-2 text-sm font-semibold text-slate-900">
                                        <Icono className="h-4 w-4 text-primary-600" /> {label}
                                    </span>
                                    <span className="mt-0.5 block text-xs text-slate-500">{ayuda}</span>
                                </button>
                            ))}
                        </div>
                        <div className="grid gap-3 sm:grid-cols-2">
                            <Input
                                label="Usuario SOL"
                                icon={User}
                                placeholder="MODDATOS"
                                value={form.data.usuario_sol}
                                onChange={(e) => form.setData('usuario_sol', e.target.value)}
                                error={form.errors.usuario_sol}
                            />
                            <Input
                                label="Clave SOL"
                                icon={KeyRound}
                                type="password"
                                autoComplete="new-password"
                                placeholder={tieneClave ? '•••••••• (guardada)' : ''}
                                value={form.data.clave_sol}
                                onChange={(e) => form.setData('clave_sol', e.target.value)}
                                error={form.errors.clave_sol}
                            />
                        </div>
                    </Seccion>
                </form>
            </Modal>
        </AppLayout>
    );
}

function Certificado({ emisor }: { emisor: Emisor | null }) {
    const form = useForm<{ archivo: File | null; clave: string; prueba: boolean }>({
        archivo: null,
        clave: '',
        prueba: false,
    });
    const [generando, setGenerando] = useState(false);

    const [subiendo, setSubiendo] = useState(false);

    const subir = (e: FormEvent) => {
        e.preventDefault();
        form.post('/facturacion/certificado', {
            ...opciones,
            forceFormData: true,
            onSuccess: () => {
                form.reset();
                setSubiendo(false);
            },
        });
    };

    const generar = () =>
        router.post(
            '/facturacion/certificado',
            { prueba: true },
            { ...opciones, onStart: () => setGenerando(true), onFinish: () => setGenerando(false) },
        );

    const vence = emisor?.certificado_vence ? new Date(emisor.certificado_vence) : null;
    const vencido = vence !== null && vence < new Date();

    return (
        <Seccion
            title="Certificado digital"
            extra={
                <div className="flex gap-2">
                    {emisor?.entorno === 'beta' && (
                        <Button type="button" variant="secondary" size="sm" loading={generando} onClick={generar}>
                            <FlaskConical className="h-4 w-4" /> Generar de prueba
                        </Button>
                    )}
                    <Button
                        type="button"
                        variant="secondary"
                        size="sm"
                        disabled={!emisor}
                        title={emisor ? '' : 'Primero guarda los datos de la empresa'}
                        onClick={() => {
                            form.reset();
                            form.clearErrors();
                            setSubiendo(true);
                        }}
                    >
                        <Upload className="h-4 w-4" /> Subir certificado
                    </Button>
                </div>
            }
        >
            {emisor?.certificado_titular ? (
                <div className="mb-4 flex items-start gap-3 rounded-xl bg-slate-50 p-3 text-sm">
                    <BadgeCheck className={cn('mt-0.5 h-5 w-5', vencido ? 'text-red-600' : 'text-emerald-600')} />
                    <div>
                        <p className="font-semibold text-slate-900">{emisor.certificado_titular}</p>
                        {vence && (
                            <p className={cn('text-xs', vencido ? 'font-semibold text-red-600' : 'text-slate-500')}>
                                {vencido ? 'Venció el ' : 'Vence el '}
                                {vence.toLocaleDateString('es-PE')}
                            </p>
                        )}
                    </div>
                </div>
            ) : (
                <p className="mb-4 text-sm text-slate-500">Aún no hay certificado.</p>
            )}

            <Modal
                open={subiendo}
                onClose={() => setSubiendo(false)}
                title="Subir certificado digital"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setSubiendo(false)}>
                            Cancelar
                        </Button>
                        <Button
                            type="submit"
                            form="form-certificado"
                            loading={form.processing}
                            disabled={!form.data.archivo}
                        >
                            <Upload className="h-4 w-4" /> Subir
                        </Button>
                    </>
                }
            >
                {form.errors.archivo && (
                    <Alert variant="error" className="mb-3">
                        {form.errors.archivo}
                    </Alert>
                )}
                <form id="form-certificado" onSubmit={subir} className="grid gap-3">
                    <label className="block">
                        <span className="mb-1 block text-sm font-semibold text-slate-700">Archivo .pem o .pfx</span>
                        <input
                            type="file"
                            accept=".pem,.pfx,.p12,.crt,.key"
                            onChange={(e) => form.setData('archivo', e.target.files?.[0] ?? null)}
                            className="block h-9 w-full cursor-pointer rounded-lg bg-field text-sm text-slate-600 file:mr-3 file:h-9 file:cursor-pointer file:border-0 file:bg-primary-600 file:px-3 file:text-sm file:font-semibold file:text-white"
                        />
                    </label>
                    <Input
                        label="Contraseña"
                        icon={FileKey2}
                        opcional
                        type="password"
                        autoComplete="new-password"
                        value={form.data.clave}
                        onChange={(e) => form.setData('clave', e.target.value)}
                    />
                </form>
            </Modal>
            {!emisor && <p className="text-xs text-slate-500">Primero guarda los datos de la empresa.</p>}
        </Seccion>
    );
}

function Series({ sucursales }: { sucursales: Props['sucursales'] }) {
    const [agregando, setAgregando] = useState<number | null>(null);
    const form = useForm({ tipo: '03' as Tipo, serie: '', ultimo: '0' });

    const crear = (e: FormEvent, sucursalId: number) => {
        e.preventDefault();
        form.post(`/sucursales/${sucursalId}/series`, {
            ...opciones,
            onSuccess: () => {
                form.reset();
                setAgregando(null);
            },
        });
    };

    const eliminar = (s: Serie) => router.delete(`/series/${s.id}`, opciones);

    return (
        <Seccion title="Series por sucursal">
            <div className="space-y-4">
                {sucursales.map((suc) => (
                    <div key={suc.id}>
                        <div className="mb-2 flex items-center justify-between">
                            <h3 className="text-sm font-bold text-slate-800">{suc.nombre}</h3>
                            <Button
                                type="button"
                                variant="ghost"
                                size="sm"
                                onClick={() => {
                                    form.reset();
                                    form.clearErrors();
                                    setAgregando(suc.id);
                                }}
                            >
                                <Plus className="h-4 w-4" /> Serie
                            </Button>
                        </div>
                        {suc.series.length === 0 ? (
                            <p className="text-xs text-slate-500">
                                Sin series: esta sucursal no puede emitir comprobantes.
                            </p>
                        ) : (
                            <div className="flex flex-wrap gap-2">
                                {suc.series.map((s) => (
                                    <span
                                        key={s.id}
                                        className="inline-flex items-center gap-2 rounded-lg border border-slate-200 py-1 pr-1 pl-2.5 text-sm"
                                    >
                                        <span className="font-bold text-slate-900">{s.serie}</span>
                                        <span className="text-xs text-slate-500">
                                            {TIPOS[s.tipo]} · último {s.ultimo}
                                        </span>
                                        {s.ultimo === 0 && (
                                            <button
                                                type="button"
                                                aria-label={`Eliminar serie ${s.serie}`}
                                                onClick={() => eliminar(s)}
                                                className="cursor-pointer rounded p-1 text-slate-400 hover:bg-red-50 hover:text-red-600"
                                            >
                                                <Trash2 className="h-3.5 w-3.5" />
                                            </button>
                                        )}
                                    </span>
                                ))}
                            </div>
                        )}
                    </div>
                ))}
            </div>
            <Modal
                open={agregando !== null}
                onClose={() => setAgregando(null)}
                title={`Nueva serie · ${sucursales.find((x) => x.id === agregando)?.nombre ?? ''}`}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAgregando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-serie" loading={form.processing}>
                            Crear
                        </Button>
                    </>
                }
            >
                <form
                    id="form-serie"
                    onSubmit={(e) => agregando !== null && crear(e, agregando)}
                    className="grid grid-cols-3 gap-3"
                >
                    <Select
                        label="Tipo"
                        icon={null}
                        value={form.data.tipo}
                        onChange={(e) => form.setData('tipo', e.target.value as Tipo)}
                        options={(Object.keys(TIPOS) as Tipo[]).map((t) => ({ value: t, label: TIPOS[t] }))}
                    />
                    <Input
                        label="Serie"
                        maxLength={4}
                        placeholder={EJEMPLO[form.data.tipo]}
                        value={form.data.serie}
                        onChange={(e) => form.setData('serie', e.target.value.toUpperCase())}
                        error={form.errors.serie}
                    />
                    <Input
                        label="Último N°"
                        type="number"
                        min="0"
                        value={form.data.ultimo}
                        onChange={(e) => form.setData('ultimo', e.target.value)}
                        error={form.errors.ultimo}
                    />
                </form>
            </Modal>
        </Seccion>
    );
}

function CredencialesGre({ emisor, tieneSecreto }: { emisor: Emisor | null; tieneSecreto: boolean }) {
    const form = useForm({ gre_client_id: emisor?.gre_client_id ?? '', gre_client_secret: '' });
    const [editando, setEditando] = useState(false);

    const guardar = (e: FormEvent) => {
        e.preventDefault();
        form.put('/facturacion/gre', {
            ...opciones,
            onSuccess: () => {
                form.setData('gre_client_secret', '');
                setEditando(false);
            },
        });
    };

    return (
        <Seccion
            title="Guías de remisión (API SUNAT)"
            extra={
                <Button
                    type="button"
                    variant="secondary"
                    size="sm"
                    disabled={!emisor}
                    title={emisor ? '' : 'Primero guarda los datos de la empresa'}
                    onClick={() => {
                        form.clearErrors();
                        form.setData({ gre_client_id: emisor?.gre_client_id ?? '', gre_client_secret: '' });
                        setEditando(true);
                    }}
                >
                    <KeyRound className="h-4 w-4" /> Credenciales
                </Button>
            }
        >
            <dl className="grid gap-x-4 gap-y-3 text-sm sm:grid-cols-2">
                <Dato label="client_id" valor={emisor?.gre_client_id || '—'} />
                <Dato label="client_secret" valor={tieneSecreto ? 'guardado' : 'pendiente'} />
            </dl>

            <Modal
                open={editando}
                onClose={() => setEditando(false)}
                title="Credenciales de la API de guías"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEditando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-gre" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-gre" onSubmit={guardar} className="grid gap-3">
                    <Input
                        label="client_id"
                        icon={Hash}
                        value={form.data.gre_client_id}
                        onChange={(e) => form.setData('gre_client_id', e.target.value)}
                        error={form.errors.gre_client_id}
                    />
                    <Input
                        label="client_secret"
                        icon={KeyRound}
                        type="password"
                        autoComplete="new-password"
                        placeholder={tieneSecreto ? '•••••••• (guardado)' : ''}
                        value={form.data.gre_client_secret}
                        onChange={(e) => form.setData('gre_client_secret', e.target.value)}
                        error={form.errors.gre_client_secret}
                    />
                </form>
            </Modal>
        </Seccion>
    );
}

function Logo({ emisor, logo }: { emisor: Emisor | null; logo: string | null }) {
    const form = useForm<{ archivo: File | null }>({ archivo: null });
    const [elegido, setElegido] = useState<string | null>(null);
    const [quitando, setQuitando] = useState(false);

    const elegir = (archivo: File | null) => {
        form.clearErrors();
        form.setData('archivo', archivo);
        setElegido(archivo ? URL.createObjectURL(archivo) : null);
    };

    const subir = (e: FormEvent) => {
        e.preventDefault();
        form.post('/facturacion/logo', {
            ...opciones,
            forceFormData: true,
            onSuccess: () => elegir(null),
        });
    };

    const quitar = () =>
        router.delete('/facturacion/logo', {
            ...opciones,
            onStart: () => setQuitando(true),
            onFinish: () => setQuitando(false),
        });

    const imagen = elegido ?? logo;

    return (
        <Seccion
            title="Logo de los comprobantes"
            extra={
                logo && (
                    <Button type="button" variant="secondary" size="sm" loading={quitando} onClick={quitar}>
                        <Trash2 className="h-4 w-4" /> Quitar logo
                    </Button>
                )
            }
        >
            <div className="grid gap-6 lg:grid-cols-2">
                <form onSubmit={subir} className="space-y-3">
                    <label
                        className={cn(
                            'flex cursor-pointer flex-col items-center justify-center gap-2 rounded-xl border-2 border-dashed border-slate-300 bg-slate-50 px-4 py-10 text-center transition hover:border-primary-500',
                            !emisor && 'pointer-events-none opacity-60',
                        )}
                    >
                        <Upload className="h-7 w-7 text-primary-600" />
                        <span className="text-sm font-semibold text-slate-700">
                            {form.data.archivo ? form.data.archivo.name : 'Elegir imagen'}
                        </span>
                        <span className="text-xs text-slate-500">PNG o JPG, hasta 1 MB</span>
                        <input
                            type="file"
                            accept="image/png,image/jpeg"
                            className="sr-only"
                            disabled={!emisor}
                            onChange={(e) => elegir(e.target.files?.[0] ?? null)}
                        />
                    </label>
                    {form.errors.archivo && <Alert variant="error">{form.errors.archivo}</Alert>}
                    {!emisor && <p className="text-xs text-slate-500">Primero guarda los datos de la empresa.</p>}
                    <div className="flex justify-end gap-2">
                        {form.data.archivo && (
                            <Button type="button" variant="secondary" onClick={() => elegir(null)}>
                                Cancelar
                            </Button>
                        )}
                        <Button type="submit" loading={form.processing} disabled={!form.data.archivo}>
                            <Upload className="h-4 w-4" /> Guardar logo
                        </Button>
                    </div>
                </form>

                <div>
                    <p className="mb-2 text-xs font-semibold tracking-wide text-slate-500 uppercase">
                        Vista en la hoja A4
                    </p>
                    <div className="rounded-xl border border-slate-200 bg-[#fff] p-5 shadow-sm">
                        <div className="flex items-center gap-4">
                            {imagen ? (
                                <img src={imagen} alt="Logo" className="max-h-20 max-w-32 object-contain" />
                            ) : (
                                <div className="flex h-16 w-24 items-center justify-center rounded-lg bg-[#f1f5f9] text-[#94a3b8]">
                                    <ImageIcon className="h-6 w-6" />
                                </div>
                            )}
                            <div className="min-w-0">
                                <p className="truncate font-bold text-[#111827]">
                                    {emisor?.razon_social ?? 'Tu empresa'}
                                </p>
                                {emisor?.nombre_comercial && (
                                    <p className="truncate text-sm font-semibold text-[#1e3a5f]">
                                        {emisor.nombre_comercial}
                                    </p>
                                )}
                                {emisor && <p className="text-xs text-[#64748b]">RUC {emisor.ruc}</p>}
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </Seccion>
    );
}

function Dato({ label, valor, ancho }: { label: string; valor: string; ancho?: boolean }) {
    return (
        <div className={cn(ancho && 'sm:col-span-2')}>
            <dt className="text-xs font-semibold text-slate-500">{label}</dt>
            <dd className="text-slate-900">{valor}</dd>
        </div>
    );
}

const codigoVacio = { codigo: '', descripcion: '', porcentaje: '', minimo: '700', activo: true };

function Tributos({ emisor, codigos }: { emisor: Emisor | null; codigos: CodigoDetraccion[] }) {
    const [configurando, setConfigurando] = useState(false);
    const [editando, setEditando] = useState<CodigoDetraccion | 'nuevo' | null>(null);
    const config = useForm({
        cuenta_detracciones: emisor?.cuenta_detracciones ?? '',
        agente_retencion: emisor?.agente_retencion ?? false,
        retencion_tasa: emisor?.retencion_tasa ?? '3',
        retencion_minimo: emisor?.retencion_minimo ?? '700',
    });
    const codigo = useForm(codigoVacio);

    const abrirConfig = () => {
        config.clearErrors();
        config.setData({
            cuenta_detracciones: emisor?.cuenta_detracciones ?? '',
            agente_retencion: emisor?.agente_retencion ?? false,
            retencion_tasa: emisor?.retencion_tasa ?? '3',
            retencion_minimo: emisor?.retencion_minimo ?? '700',
        });
        setConfigurando(true);
    };

    const guardarConfig = (e: FormEvent) => {
        e.preventDefault();
        config.transform((d) => ({ ...d, cuenta_detracciones: d.cuenta_detracciones.trim() || null }));
        config.put('/facturacion/tributos', { ...opciones, onSuccess: () => setConfigurando(false) });
    };

    const abrirCodigo = (c: CodigoDetraccion | null) => {
        codigo.clearErrors();
        codigo.setData(
            c
                ? {
                      codigo: c.codigo,
                      descripcion: c.descripcion,
                      porcentaje: c.porcentaje,
                      minimo: c.minimo,
                      activo: c.activo,
                  }
                : codigoVacio,
        );
        setEditando(c ?? 'nuevo');
    };

    const guardarCodigo = (e: FormEvent) => {
        e.preventDefault();
        const cerrar = { ...opciones, onSuccess: () => setEditando(null) };
        if (editando && editando !== 'nuevo') codigo.put(`/detracciones/${editando.id}`, cerrar);
        else codigo.post('/detracciones', cerrar);
    };

    const eliminar = (c: CodigoDetraccion) =>
        router.delete(`/detracciones/${c.id}`, { ...opciones, onSuccess: () => setEditando(null) });

    return (
        <Seccion
            title="Detracciones y retenciones"
            extra={
                <div className="flex gap-2">
                    <Button type="button" variant="secondary" size="sm" disabled={!emisor} onClick={abrirConfig}>
                        <Pencil className="h-4 w-4" /> Configurar
                    </Button>
                    <Button type="button" variant="secondary" size="sm" onClick={() => abrirCodigo(null)}>
                        <Plus className="h-4 w-4" /> Código
                    </Button>
                </div>
            }
        >
            <dl className="mb-4 grid gap-x-4 gap-y-3 text-sm sm:grid-cols-3">
                <Dato label="Cuenta de detracciones (Banco de la Nación)" valor={emisor?.cuenta_detracciones ?? '—'} />
                <Dato label="Agente de retención" valor={emisor?.agente_retencion ? 'Sí' : 'No'} />
                {emisor?.agente_retencion && (
                    <Dato
                        label="Retención"
                        valor={`${Number(emisor.retencion_tasa)}% desde S/ ${Number(emisor.retencion_minimo).toFixed(2)}`}
                    />
                )}
            </dl>
            <DataTable
                columns={[
                    {
                        key: 'codigo',
                        label: 'Código',
                        render: (c: CodigoDetraccion) => (
                            <span className="inline-flex items-center gap-2 font-mono font-semibold">
                                <Landmark className="h-4 w-4 text-primary-600" />
                                {c.codigo}
                            </span>
                        ),
                    },
                    {
                        key: 'descripcion',
                        label: 'Bien o servicio',
                        render: (c: CodigoDetraccion) => (
                            <span className={cn(!c.activo && 'text-slate-400')}>
                                {c.descripcion}
                                {!c.activo && (
                                    <Badge variant="gray" className="ml-2">
                                        Inactivo
                                    </Badge>
                                )}
                            </span>
                        ),
                    },
                    {
                        key: 'porcentaje',
                        label: '%',
                        align: 'right',
                        getSortValue: (c: CodigoDetraccion) => Number(c.porcentaje),
                        render: (c: CodigoDetraccion) => `${Number(c.porcentaje)}%`,
                    },
                    {
                        key: 'minimo',
                        label: 'Desde',
                        align: 'right',
                        getSortValue: (c: CodigoDetraccion) => Number(c.minimo),
                        render: (c: CodigoDetraccion) => (
                            <span className="whitespace-nowrap">S/ {Number(c.minimo).toFixed(2)}</span>
                        ),
                    },
                    {
                        type: 'actions',
                        key: 'actions',
                        label: 'Acciones',
                        actions: (c: CodigoDetraccion) => (
                            <button
                                type="button"
                                aria-label={`Editar código ${c.codigo}`}
                                title="Editar"
                                onClick={() => abrirCodigo(c)}
                                className={claseAccion('editar')}
                            >
                                <Pencil className="h-4 w-4" />
                            </button>
                        ),
                    },
                ]}
                rows={codigos}
                filtros={[
                    {
                        key: 'activo',
                        label: 'Estado',
                        opciones: [
                            { value: '1', label: 'Activos' },
                            { value: '0', label: 'Inactivos' },
                        ],
                        coincide: (c: CodigoDetraccion, v: string) => (c.activo ? '1' : '0') === v,
                    },
                ]}
                numbered={false}
                searchPlaceholder="Buscar código o bien..."
            />

            <Modal
                open={configurando}
                onClose={() => setConfigurando(false)}
                title="Detracciones y retenciones"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setConfigurando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-tributos" loading={config.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-tributos" onSubmit={guardarConfig} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <Input
                            label="Cuenta de detracciones (Banco de la Nación)"
                            icon={Landmark}
                            opcional
                            placeholder="00-099-025344"
                            value={config.data.cuenta_detracciones}
                            onChange={(e) => config.setData('cuenta_detracciones', e.target.value)}
                            error={config.errors.cuenta_detracciones}
                        />
                    </div>
                    <label className="col-span-2 flex items-center gap-2 text-sm text-slate-700">
                        <input
                            type="checkbox"
                            checked={config.data.agente_retencion}
                            onChange={(e) => config.setData('agente_retencion', e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 accent-primary-600"
                        />
                        La empresa es agente de retención
                    </label>
                    {config.data.agente_retencion && (
                        <>
                            <Input
                                label="Tasa (%)"
                                icon={Percent}
                                type="number"
                                min="0"
                                max="100"
                                step="0.01"
                                value={config.data.retencion_tasa}
                                onChange={(e) => config.setData('retencion_tasa', e.target.value)}
                                error={config.errors.retencion_tasa}
                            />
                            <Input
                                label="Retiene desde (S/)"
                                type="number"
                                min="0"
                                step="0.01"
                                value={config.data.retencion_minimo}
                                onChange={(e) => config.setData('retencion_minimo', e.target.value)}
                                error={config.errors.retencion_minimo}
                            />
                        </>
                    )}
                </form>
            </Modal>

            <Modal
                open={editando !== null}
                onClose={() => setEditando(null)}
                title={editando === 'nuevo' ? 'Nuevo código de detracción' : `Código ${codigo.data.codigo}`}
                size="md"
                footer={
                    <>
                        {editando && editando !== 'nuevo' && (
                            <Button variant="danger" className="mr-auto" onClick={() => eliminar(editando)}>
                                <Trash2 className="h-4 w-4" /> Eliminar
                            </Button>
                        )}
                        <Button variant="secondary" onClick={() => setEditando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-codigo" loading={codigo.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                {codigo.errors.codigo && editando !== 'nuevo' && (
                    <Alert variant="error" className="mb-3">
                        {codigo.errors.codigo}
                    </Alert>
                )}
                <form id="form-codigo" onSubmit={guardarCodigo} className="grid grid-cols-3 gap-3">
                    <Input
                        label="Código"
                        icon={Hash}
                        inputMode="numeric"
                        maxLength={3}
                        placeholder="037"
                        value={codigo.data.codigo}
                        onChange={(e) => codigo.setData('codigo', e.target.value.trim())}
                        error={editando === 'nuevo' ? codigo.errors.codigo : undefined}
                    />
                    <Input
                        label="%"
                        icon={Percent}
                        type="number"
                        min="0"
                        max="100"
                        step="0.01"
                        value={codigo.data.porcentaje}
                        onChange={(e) => codigo.setData('porcentaje', e.target.value)}
                        error={codigo.errors.porcentaje}
                    />
                    <Input
                        label="Desde (S/)"
                        type="number"
                        min="0"
                        step="0.01"
                        value={codigo.data.minimo}
                        onChange={(e) => codigo.setData('minimo', e.target.value)}
                        error={codigo.errors.minimo}
                    />
                    <div className="col-span-3">
                        <Input
                            label="Bien o servicio"
                            value={codigo.data.descripcion}
                            onChange={(e) => codigo.setData('descripcion', e.target.value)}
                            error={codigo.errors.descripcion}
                        />
                    </div>
                    <label className="col-span-3 flex items-center gap-2 text-sm text-slate-700">
                        <input
                            type="checkbox"
                            checked={codigo.data.activo}
                            onChange={(e) => codigo.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-slate-300 accent-primary-600"
                        />
                        Se puede elegir en compras y facturas
                    </label>
                </form>
            </Modal>
        </Seccion>
    );
}

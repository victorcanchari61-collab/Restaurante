import { Head, router, useForm } from '@inertiajs/react';
import {
    BadgeCheck,
    Building2,
    FileKey2,
    FlaskConical,
    Hash,
    KeyRound,
    MapPin,
    Percent,
    Plus,
    Rocket,
    Trash2,
    Upload,
    User,
} from 'lucide-react';
import { useState, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, Input, Seccion, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';

type Tipo = 'NV' | '03' | '01' | '07' | '08';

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
    entorno: 'beta' | 'produccion';
    usuario_sol: string | null;
    certificado_titular: string | null;
    certificado_vence: string | null;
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
    listo: boolean;
    sucursales: { id: number; nombre: string; series: Serie[] }[];
    prueba: { ruc: string; usuario: string; clave: string };
}

const TIPOS: Record<Tipo, string> = {
    '01': 'Factura',
    '03': 'Boleta',
    NV: 'Nota de venta',
    '07': 'Nota de crédito',
    '08': 'Nota de débito',
};
const EJEMPLO: Record<Tipo, string> = { '01': 'F001', '03': 'B001', NV: 'NV01', '07': 'FC01', '08': 'FD01' };
const opciones = { preserveScroll: true };

export default function FacturacionIndex({ emisor, tieneClave, listo, sucursales, prueba }: Props) {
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

    const guardar = (e: FormEvent) => {
        e.preventDefault();
        form.put('/facturacion', { ...opciones, onSuccess: () => form.setData('clave_sol', '') });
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

            <div className="grid gap-4 xl:grid-cols-2">
                <form onSubmit={guardar} className="space-y-4">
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
                        <div className="mt-4 flex justify-end">
                            <Button type="submit" loading={form.processing}>
                                Guardar datos
                            </Button>
                        </div>
                    </Seccion>
                </form>

                <div className="space-y-4">
                    <Certificado emisor={emisor} />
                    <Series sucursales={sucursales} />
                </div>
            </div>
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

    const subir = (e: FormEvent) => {
        e.preventDefault();
        form.post('/facturacion/certificado', { ...opciones, forceFormData: true, onSuccess: () => form.reset() });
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
                emisor?.entorno === 'beta' && (
                    <Button type="button" variant="secondary" size="sm" loading={generando} onClick={generar}>
                        <FlaskConical className="h-4 w-4" /> Generar de prueba
                    </Button>
                )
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

            {form.errors.archivo && (
                <Alert variant="error" className="mb-3">
                    {form.errors.archivo}
                </Alert>
            )}

            <form onSubmit={subir} className="grid gap-3 sm:grid-cols-[1fr_12rem_auto] sm:items-end">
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
                <Button type="submit" loading={form.processing} disabled={!emisor || !form.data.archivo}>
                    <Upload className="h-4 w-4" /> Subir
                </Button>
            </form>
            {!emisor && <p className="mt-2 text-xs text-slate-500">Primero guarda los datos de la empresa.</p>}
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
                            {agregando !== suc.id && (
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
                            )}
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
                        {agregando === suc.id && (
                            <form
                                onSubmit={(e) => crear(e, suc.id)}
                                className="mt-3 grid gap-2 rounded-xl bg-slate-50 p-3 sm:grid-cols-[10rem_1fr_8rem_auto] sm:items-end"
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
                                <div className="flex gap-1">
                                    <Button type="button" variant="secondary" onClick={() => setAgregando(null)}>
                                        Cancelar
                                    </Button>
                                    <Button type="submit" loading={form.processing}>
                                        Crear
                                    </Button>
                                </div>
                            </form>
                        )}
                    </div>
                ))}
            </div>
        </Seccion>
    );
}

import { Head, router, usePage } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import {
    ArrowDownCircle,
    ArrowUpCircle,
    Banknote,
    CalendarCheck,
    CheckCircle2,
    CreditCard,
    Gift,
    HandCoins,
    Handshake,
    Hash,
    Landmark,
    Lock,
    MinusCircle,
    Percent,
    Plus,
    Receipt,
    Smartphone,
    Tag,
    Ticket,
    Trash2,
    Users,
    Vault,
    Wallet,
    type LucideIcon,
} from 'lucide-react';
import { useEffect, useState, type ChangeEvent, type FormEvent, type ReactNode } from 'react';
import BotonesImprimir, { ImprimirModal, type ComprobanteFlash } from '@/components/Imprimir';
import PageHeader from '@/components/PageHeader';
import SucursalDePagina from '@/components/SucursalDePagina';
import { Alert, Button, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { nombreComensal } from '@/lib/comensales';
import { detalleElecciones, type Eleccion } from '@/lib/modificadores';
import { nombrePedido } from '@/lib/pedidos';
import { usePermisos } from '@/lib/permisos';

type Metodo = 'efectivo' | 'tarjeta' | 'yape' | 'plin' | 'transferencia' | 'credito' | 'adelanto';

interface Item {
    id: number;
    nombre: string;
    precio: string;
    opciones: Eleccion[] | null;
    cantidad: number;
    comensal: number | null;
    estado: 'enviado' | 'preparando' | 'listo' | 'entregado' | 'anulado';
}

interface Pago {
    id: number;
    metodo: Metodo;
    monto: string;
    vuelto: string;
}

interface Pedido {
    id: number;
    estado: 'abierto' | 'por_cobrar' | 'pagado';
    personas: number;
    ninos: number;
    total: string;
    rondas: number;
    descuento: string;
    propina: string;
    envio?: string;
    cliente_id?: number | null;
    cobrado_en: string | null;
    mesa?: { numero: string } | null;
    user?: { name: string };
    items?: Item[] | null;
    pagos?: Pago[] | null;
    comprobantes?: ComprobanteEmitido[] | null;
}

interface ComprobanteEmitido {
    id: number;
    tipo: string;
    serie: string;
    numero: number;
    estado: string;
}

interface Movimiento {
    id: number;
    tipo: 'ingreso' | 'egreso';
    monto: string;
    concepto: string;
    created_at: string;
    user?: { name: string };
}

interface Conteo {
    denominacion: string;
    cantidad: number;
}

interface Caja {
    id: number;
    monto_inicial: string;
    desde_boveda: string;
    nota_apertura: string | null;
    monto_esperado: string | null;
    monto_contado: string | null;
    arqueo: Conteo[] | null;
    fondo_siguiente: string | null;
    nota: string | null;
    created_at: string;
    cerrada_en: string | null;
    user?: { name: string };
}

/** Lo que se sabe antes de abrir: el fondo que dejó el último cierre y lo que hay en la bóveda. */
interface Apertura {
    fondo_anterior: string | null;
    boveda: string;
}

interface Turno {
    caja: Caja;
    resumen: {
        inicial: string;
        por_metodo: Partial<Record<Metodo, string>>;
        ventas: string;
        cuentas: number;
        descuentos: string;
        propinas: string;
        ingresos: string;
        egresos: string;
        efectivo_esperado: string;
    };
    movimientos: Movimiento[];
    cobrados: Pedido[];
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    turno: Turno | null;
    ultima: Caja | null;
    apertura: Apertura;
    denominaciones: string[];
    pendientes: Pedido[];
    metodos: Metodo[];
    facturacion: Facturacion;
    clientes: ClienteConDoc[];
    medios: MedioCobro[];
}

/** Un Yape, Plin o POS de la sucursal; si un método tiene varios, el cajero elige a cuál entró. */
interface MedioCobro {
    id: number;
    metodo: Metodo;
    nombre: string;
}

interface ClienteConDoc {
    id: number;
    tipo_doc: string;
    num_doc: string | null;
    nombre: string;
    telefono: string | null;
    direccion: string | null;
    puntos: number;
}

interface Descuentos {
    promociones: { nombre: string; monto: string }[];
    promocion: string;
    programa: { activo: boolean; valor_punto: string; minimo_canje: number; soles_por_punto: string };
    cliente: { id: number; nombre: string; puntos: number } | null;
    credito?: { limite: string; disponible: string; dias: number };
    cupon_descuento?: string;
    cupon_error?: string;
    /** El adelanto que el cliente dejó al reservar: se descuenta de lo que queda por pagar. */
    adelanto?: { reserva_id: number; nombre: string; monto: string } | null;
}

/** Pregunta al servidor qué promociones tocan a la cuenta, cuánto da un cupón y los puntos del cliente. */
async function consultarDescuentos(
    pedidoId: number,
    cupon: string,
    clienteId: number | null,
): Promise<Descuentos | null> {
    const q = new URLSearchParams();
    if (cupon) q.set('cupon', cupon);
    if (clienteId) q.set('cliente_id', String(clienteId));
    const r = await fetch(`/pedidos/${pedidoId}/descuentos?${q}`, { headers: { Accept: 'application/json' } });
    return r.ok ? ((await r.json()) as { data: Descuentos }).data : null;
}

type TipoComprobante = 'NV' | '03' | '01';

interface Facturacion {
    tipos: TipoComprobante[];
    entorno: string;
    detracciones: { codigo: string; descripcion: string; porcentaje: string; minimo: string }[];
}

interface DatosComprobante {
    tipo: TipoComprobante | '';
    cliente_tipo_doc: string;
    cliente_num_doc: string;
    cliente_nombre: string;
    cliente_direccion: string;
    detraccion_codigo: string;
}

const TIPOS_COMPROBANTE: Record<TipoComprobante, string> = { NV: 'Nota de venta', '03': 'Boleta', '01': 'Factura' };

const METODOS: Record<Metodo, { label: string; icono: LucideIcon; tono: string }> = {
    efectivo: { label: 'Efectivo', icono: Banknote, tono: 'bg-emerald-50 text-emerald-700 ring-emerald-200' },
    tarjeta: { label: 'Tarjeta', icono: CreditCard, tono: 'bg-sky-50 text-sky-700 ring-sky-200' },
    yape: { label: 'Yape', icono: Smartphone, tono: 'bg-violet-50 text-violet-700 ring-violet-200' },
    plin: { label: 'Plin', icono: Smartphone, tono: 'bg-cyan-50 text-cyan-700 ring-cyan-200' },
    transferencia: { label: 'Transf.', icono: Landmark, tono: 'bg-slate-100 text-slate-700 ring-slate-200' },
    credito: { label: 'Crédito', icono: Handshake, tono: 'bg-orange-50 text-orange-700 ring-orange-200' },
    adelanto: { label: 'Adelanto', icono: CalendarCheck, tono: 'bg-rose-50 text-rose-700 ring-rose-200' },
};

/**
 * Con estos métodos no hay N° de operación ni medio de cobro: el efectivo va a la caja, el crédito lo
 * debe el cliente y el adelanto de la reserva ya entró al reservar.
 */
const sinOperacion = (m: Metodo) => m === 'efectivo' || m === 'credito' || m === 'adelanto';

/** El dinero se calcula en céntimos: así 0.1 + 0.2 no da 0.30000000000000004. */
const cent = (v: string | number | null | undefined) => Math.round(Number(v || 0) * 100);
const soles = (c: number) => `S/ ${(c / 100).toFixed(2)}`;
const aTexto = (c: number) => (c / 100).toFixed(2);
const hora = (s: string | null) =>
    s ? new Date(s).toLocaleTimeString('es-PE', { hour: '2-digit', minute: '2-digit' }) : '';

const platosDe = (p: Pedido) => (p.items ?? []).filter((i) => i.estado !== 'anulado');
const mesaDe = (p: Pedido) => nombrePedido(p);

/** Reparte un total en partes proporcionales a los pesos; los céntimos que sobran van a las primeras. */
function repartir(pesos: number[], total: number) {
    const suma = pesos.reduce((a, b) => a + b, 0);
    const base = pesos.map((p) => (suma > 0 ? Math.floor((total * p) / suma) : Math.floor(total / pesos.length)));
    let resto = total - base.reduce((a, b) => a + b, 0);
    for (let i = 0; resto > 0; i = (i + 1) % base.length, resto--) base[i]++;
    return base;
}

export default function CajaIndex({
    sucursal,
    sucursales,
    turno,
    ultima,
    apertura,
    denominaciones,
    pendientes,
    metodos,
    facturacion,
    clientes,
    medios,
}: Props) {
    const puede = usePermisos();
    const [cobrando, setCobrando] = useState<Pedido | null>(null);
    const [movimiento, setMovimiento] = useState(false);
    const [cerrando, setCerrando] = useState(false);
    const { flash } = usePage();
    const [emitido, setEmitido] = useState<ComprobanteFlash | null>(null);

    // Recién cobrada con comprobante: se ofrece imprimirlo.
    useEffect(() => {
        if (flash.comprobante) setEmitido(flash.comprobante as ComprobanteFlash);
    }, [flash]);

    useRespaldo(10000, { only: ['pendientes', 'turno'] });

    // Desde el salón se llega con ?cobrar=ID: se abre directo el cobro de esa cuenta.
    useEffect(() => {
        const id = Number(new URLSearchParams(window.location.search).get('cobrar'));
        const pedido = pendientes.find((p) => p.id === id);
        if (pedido && turno) setCobrando(pedido);
        // Solo al llegar a la vista.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    const porCobrar = pendientes
        .filter((p) => p.rondas > 0)
        .sort((a, b) => Number(b.estado === 'por_cobrar') - Number(a.estado === 'por_cobrar'));

    return (
        <AppLayout title="Caja">
            <Head title="Caja" />
            <PageHeader
                title={`Caja · ${sucursal.nombre}`}
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/caja`)}
                            />
                        )}
                        {turno && puede('caja.movimiento') && (
                            <Button variant="secondary" onClick={() => setMovimiento(true)}>
                                <HandCoins className="h-4 w-4" /> Ingreso / egreso
                            </Button>
                        )}
                        {turno && puede('caja.cerrar') && (
                            <Button onClick={() => setCerrando(true)}>
                                <Lock className="h-4 w-4" /> Cerrar caja
                            </Button>
                        )}
                    </div>
                }
            />

            {turno ? (
                <>
                    <Resumen turno={turno} />

                    <div className="mt-4 grid gap-4 xl:grid-cols-[1fr_24rem]">
                        <section>
                            <h2 className="mb-2 flex items-center gap-2 text-sm font-bold text-slate-800">
                                <Receipt className="h-4 w-4 text-primary-600" /> Por cobrar
                                <span className="rounded-full bg-slate-200 px-2 text-xs">{porCobrar.length}</span>
                            </h2>
                            {porCobrar.length === 0 ? (
                                <Vacio>No hay cuentas por cobrar. Las mesas que pidan la cuenta aparecerán aquí.</Vacio>
                            ) : (
                                <div className="grid gap-3 sm:grid-cols-2 2xl:grid-cols-3">
                                    {porCobrar.map((p) => (
                                        <TarjetaCuenta
                                            key={p.id}
                                            pedido={p}
                                            puedeCobrar={puede('pedido.cobrar')}
                                            onCobrar={() => setCobrando(p)}
                                        />
                                    ))}
                                </div>
                            )}
                        </section>

                        <aside className="space-y-4">
                            <Cobradas cobrados={turno.cobrados} />
                            <Movimientos movimientos={turno.movimientos} />
                        </aside>
                    </div>
                </>
            ) : (
                <CajaCerrada
                    sucursalId={sucursal.id}
                    ultima={ultima}
                    apertura={apertura}
                    puedeAbrir={puede('caja.abrir')}
                />
            )}

            {cobrando && turno && (
                <CobroModal
                    pedido={cobrando}
                    metodos={metodos}
                    medios={medios}
                    facturacion={facturacion}
                    clientes={clientes}
                    onClose={() => setCobrando(null)}
                />
            )}
            {emitido && <ImprimirModal comprobante={emitido} onClose={() => setEmitido(null)} />}
            {movimiento && turno && <MovimientoModal cajaId={turno.caja.id} onClose={() => setMovimiento(false)} />}
            {cerrando && turno && (
                <CierreModal
                    turno={turno}
                    pendientes={porCobrar.length}
                    denominaciones={denominaciones}
                    onClose={() => setCerrando(false)}
                />
            )}
        </AppLayout>
    );
}

function Vacio({ children }: { children: ReactNode }) {
    return (
        <p className="rounded-2xl border border-dashed border-slate-300 bg-white/60 px-4 py-8 text-center text-sm text-slate-500">
            {children}
        </p>
    );
}

function Cifra({
    etiqueta,
    valor,
    detalle,
    icono: Icono,
    tono,
}: {
    etiqueta: string;
    valor: string;
    detalle?: string;
    icono: LucideIcon;
    tono: string;
}) {
    return (
        <div className="flex items-center gap-3 rounded-2xl border border-slate-200 bg-white p-3.5 shadow-sm">
            <span className={cn('flex h-10 w-10 shrink-0 items-center justify-center rounded-xl', tono)}>
                <Icono className="h-5 w-5" />
            </span>
            <div className="min-w-0">
                <p className="text-xs font-medium text-slate-500">{etiqueta}</p>
                <p className="text-lg font-extrabold leading-tight text-slate-900">{valor}</p>
                {detalle && <p className="truncate text-[11px] text-slate-400">{detalle}</p>}
            </div>
        </div>
    );
}

function Resumen({ turno }: { turno: Turno }) {
    const r = turno.resumen;
    const digital = Object.entries(r.por_metodo)
        .filter(([m]) => !sinOperacion(m as Metodo))
        .reduce((s, [, v]) => s + cent(v), 0);

    return (
        <>
            <p className="mb-3 text-xs text-slate-500">
                Abierta por <strong className="text-slate-700">{turno.caja.user?.name}</strong> a las{' '}
                {hora(turno.caja.created_at)} · fondo inicial {soles(cent(r.inicial))}
            </p>
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                <Cifra
                    etiqueta="Vendido"
                    valor={soles(cent(r.ventas))}
                    detalle={`${r.cuentas} ${r.cuentas === 1 ? 'cuenta cobrada' : 'cuentas cobradas'}`}
                    icono={Receipt}
                    tono="bg-primary-50 text-primary-600"
                />
                <Cifra
                    etiqueta="Efectivo en caja"
                    valor={soles(cent(r.efectivo_esperado))}
                    detalle={`+${soles(cent(r.ingresos))} ingresos · −${soles(cent(r.egresos))} egresos`}
                    icono={Banknote}
                    tono="bg-emerald-50 text-emerald-600"
                />
                <Cifra
                    etiqueta="Tarjeta y digital"
                    valor={soles(digital)}
                    detalle="Tarjeta, Yape, Plin y transferencias"
                    icono={CreditCard}
                    tono="bg-sky-50 text-sky-600"
                />
                <Cifra
                    etiqueta="Propinas"
                    valor={soles(cent(r.propinas))}
                    detalle={`Descuentos: ${soles(cent(r.descuentos))}`}
                    icono={HandCoins}
                    tono="bg-amber-50 text-amber-600"
                />
            </div>
            {Object.keys(r.por_metodo).length > 0 && (
                <div className="mt-3 flex flex-wrap gap-2">
                    {(Object.entries(r.por_metodo) as [Metodo, string][]).map(([m, v]) => (
                        <ChipMetodo key={m} metodo={m}>
                            {soles(cent(v))}
                        </ChipMetodo>
                    ))}
                </div>
            )}
        </>
    );
}

function ChipMetodo({ metodo, children }: { metodo: Metodo; children?: ReactNode }) {
    const m = METODOS[metodo] ?? METODOS.efectivo;
    const Icono = m.icono;
    return (
        <span
            className={cn(
                'inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[11px] font-semibold ring-1',
                m.tono,
            )}
        >
            <Icono className="h-3 w-3" /> {m.label}
            {children && <span className="font-bold">{children}</span>}
        </span>
    );
}

function TarjetaCuenta({
    pedido,
    puedeCobrar,
    onCobrar,
}: {
    pedido: Pedido;
    puedeCobrar: boolean;
    onCobrar: () => void;
}) {
    const pidio = pedido.estado === 'por_cobrar';
    const platos = platosDe(pedido).reduce((n, i) => n + i.cantidad, 0);

    return (
        <div
            className={cn(
                'flex flex-col rounded-2xl border bg-white p-4 shadow-sm',
                pidio ? 'border-sky-200 ring-2 ring-sky-100' : 'border-slate-200',
            )}
        >
            <div className="flex items-start justify-between gap-2">
                <div>
                    <p className="text-base font-extrabold text-slate-900">{mesaDe(pedido)}</p>
                    <p className="text-xs text-slate-500">{pedido.user?.name}</p>
                </div>
                <span
                    className={cn(
                        'rounded-full px-2 py-0.5 text-[10px] font-bold',
                        pidio ? 'bg-sky-100 text-sky-700' : 'bg-amber-100 text-amber-700',
                    )}
                >
                    {pidio ? 'Pidió la cuenta' : 'En mesa'}
                </span>
            </div>
            <p className="mt-3 text-2xl font-extrabold text-slate-900">
                {soles(cent(pedido.total) + cent(pedido.envio ?? '0'))}
            </p>
            <p className="mt-0.5 flex items-center gap-3 text-xs text-slate-500">
                <span className="flex items-center gap-1">
                    <Users className="h-3.5 w-3.5" /> {pedido.personas}
                </span>
                <span>
                    {platos} {platos === 1 ? 'plato' : 'platos'}
                </span>
            </p>
            {puedeCobrar && (
                <Button className="mt-4 w-full" onClick={onCobrar}>
                    <Wallet className="h-4 w-4" /> Cobrar
                </Button>
            )}
        </div>
    );
}

function Cobradas({ cobrados }: { cobrados: Pedido[] }) {
    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
            <h2 className="mb-2 flex items-center gap-2 text-sm font-bold text-slate-800">
                <CheckCircle2 className="h-4 w-4 text-emerald-600" /> Cobradas
            </h2>
            {cobrados.length === 0 ? (
                <p className="py-3 text-center text-xs text-slate-400">Aún no se cobra ninguna cuenta.</p>
            ) : (
                <ul className="max-h-80 divide-y divide-slate-100 overflow-y-auto">
                    {cobrados.map((p) => (
                        <li key={p.id} className="py-2">
                            <div className="flex items-center justify-between text-sm">
                                <span className="font-semibold text-slate-800">
                                    {mesaDe(p)}{' '}
                                    <span className="text-xs font-normal text-slate-400">{hora(p.cobrado_en)}</span>
                                </span>
                                <span className="font-bold text-slate-900">
                                    {soles(cent(p.total) - cent(p.descuento) + cent(p.envio ?? '0') + cent(p.propina))}
                                </span>
                            </div>
                            <div className="mt-1 flex flex-wrap gap-1">
                                {(p.pagos ?? []).map((pago) => (
                                    <ChipMetodo key={pago.id} metodo={pago.metodo}>
                                        {soles(cent(pago.monto))}
                                    </ChipMetodo>
                                ))}
                            </div>
                            {(p.comprobantes ?? []).map((c) => (
                                <div key={c.id} className="mt-1.5 flex items-center justify-between gap-2">
                                    <span className="text-xs font-semibold text-slate-500">
                                        {c.serie}-{c.numero}
                                    </span>
                                    <BotonesImprimir id={c.id} />
                                </div>
                            ))}
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

function Movimientos({ movimientos }: { movimientos: Movimiento[] }) {
    return (
        <section className="rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
            <h2 className="mb-2 flex items-center gap-2 text-sm font-bold text-slate-800">
                <HandCoins className="h-4 w-4 text-amber-600" /> Ingresos y egresos
            </h2>
            {movimientos.length === 0 ? (
                <p className="py-3 text-center text-xs text-slate-400">Sin movimientos de efectivo.</p>
            ) : (
                <ul className="divide-y divide-slate-100">
                    {movimientos.map((m) => (
                        <li key={m.id} className="flex items-center gap-2 py-2 text-sm">
                            {m.tipo === 'ingreso' ? (
                                <ArrowDownCircle className="h-4 w-4 shrink-0 text-emerald-600" />
                            ) : (
                                <ArrowUpCircle className="h-4 w-4 shrink-0 text-red-500" />
                            )}
                            <span className="min-w-0 flex-1 truncate text-slate-700">
                                {m.concepto}
                                <span className="ml-1 text-xs text-slate-400">{hora(m.created_at)}</span>
                            </span>
                            <span
                                className={cn('font-bold', m.tipo === 'ingreso' ? 'text-emerald-700' : 'text-red-600')}
                            >
                                {m.tipo === 'ingreso' ? '+' : '−'}
                                {soles(cent(m.monto))}
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

function CajaCerrada({
    sucursalId,
    ultima,
    apertura,
    puedeAbrir,
}: {
    sucursalId: number;
    ultima: Caja | null;
    apertura: Apertura;
    puedeAbrir: boolean;
}) {
    const fondoAnterior = apertura.fondo_anterior;
    const enBoveda = cent(apertura.boveda);
    const [monto, setMonto] = useState(fondoAnterior ? aTexto(cent(fondoAnterior)) : '');
    const [desdeBoveda, setDesdeBoveda] = useState('');
    const [nota, setNota] = useState('');
    const [errores, setErrores] = useState<Record<string, string>>({});
    const [enviando, setEnviando] = useState(false);
    const distinto = fondoAnterior !== null && cent(monto) !== cent(fondoAnterior);
    const total = cent(monto) + cent(desdeBoveda);

    const abrir = (e: FormEvent) => {
        e.preventDefault();
        router.post(
            `/sucursales/${sucursalId}/caja`,
            { monto_inicial: monto || '0', desde_boveda: desdeBoveda || '0', nota: nota || null },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onError: setErrores,
            },
        );
    };

    return (
        <div className="mx-auto mt-6 max-w-md space-y-4">
            <form onSubmit={abrir} className="rounded-2xl border border-slate-200 bg-white p-6 text-center shadow-sm">
                <span className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl bg-primary-50 text-primary-600">
                    <Wallet className="h-6 w-6" />
                </span>
                <h2 className="mt-3 text-lg font-extrabold text-slate-900">La caja está cerrada</h2>
                <p className="mt-1 text-sm text-slate-500">
                    Ábrela con el sencillo que hay en el cajón para empezar a cobrar.
                </p>
                {puedeAbrir ? (
                    <div className="mt-5 space-y-3 text-left">
                        {fondoAnterior !== null && (
                            <p className="rounded-xl bg-slate-50 px-3 py-2 text-sm text-slate-600">
                                Fondo dejado en el cierre anterior:{' '}
                                <span className="font-bold text-slate-800">{soles(cent(fondoAnterior))}</span>
                            </p>
                        )}
                        <Input
                            label="Fondo en el cajón (S/)"
                            icon={Banknote}
                            type="number"
                            min="0"
                            step="0.10"
                            inputMode="decimal"
                            placeholder="0.00"
                            value={monto}
                            error={errores.monto_inicial}
                            autoFocus
                            onChange={(e) => setMonto(e.target.value)}
                        />
                        {enBoveda > 0 && (
                            <Input
                                label={`Traer de bóveda (hay ${soles(enBoveda)})`}
                                icon={Vault}
                                type="number"
                                min="0"
                                step="0.10"
                                inputMode="decimal"
                                placeholder="0.00"
                                opcional
                                value={desdeBoveda}
                                error={errores.desde_boveda}
                                onChange={(e) => setDesdeBoveda(e.target.value)}
                            />
                        )}
                        {(distinto || errores.nota) && (
                            <Input
                                label="Motivo de la diferencia"
                                icon={Receipt}
                                placeholder="Ej. se retiró sencillo para el banco"
                                value={nota}
                                error={errores.nota}
                                onChange={(e) => setNota(e.target.value)}
                            />
                        )}
                        {cent(desdeBoveda) > 0 && <Linea etiqueta="La caja empieza con" valor={soles(total)} fuerte />}
                        <Button type="submit" className="w-full" loading={enviando}>
                            <Wallet className="h-4 w-4" /> Abrir caja
                        </Button>
                    </div>
                ) : (
                    <Alert variant="info" className="mt-4">
                        Pide a un cajero que abra la caja.
                    </Alert>
                )}
            </form>

            {ultima && <UltimoCierre caja={ultima} />}
        </div>
    );
}

function UltimoCierre({ caja }: { caja: Caja }) {
    const contado = cent(caja.monto_contado);
    const diferencia = contado - cent(caja.monto_esperado);
    const fondo = caja.fondo_siguiente === null ? null : cent(caja.fondo_siguiente);

    return (
        <div className="rounded-2xl border border-slate-200 bg-white p-4 text-sm shadow-sm">
            <div className="mb-2 flex items-center justify-between gap-2">
                <p className="font-semibold text-slate-800">Último cierre</p>
                <BotonesImprimir id={caja.id} ruta={`/cajas/${caja.id}/cierre/archivos`} />
            </div>
            <Linea
                etiqueta="Cerrada"
                valor={caja.cerrada_en ? new Date(caja.cerrada_en).toLocaleString('es-PE') : ''}
            />
            <Linea etiqueta="Efectivo esperado" valor={soles(cent(caja.monto_esperado))} />
            <Linea etiqueta="Efectivo contado" valor={soles(contado)} />
            <Linea
                etiqueta="Diferencia"
                valor={
                    diferencia === 0
                        ? 'Cuadra'
                        : `${diferencia > 0 ? 'Sobran' : 'Faltan'} ${soles(Math.abs(diferencia))}`
                }
                tono={diferencia === 0 ? 'text-emerald-700' : diferencia > 0 ? 'text-sky-700' : 'text-red-600'}
            />
            {fondo !== null && (
                <>
                    <Linea etiqueta="Quedó de fondo" valor={soles(fondo)} />
                    <Linea etiqueta="A la bóveda" valor={soles(contado - fondo)} />
                </>
            )}
            {caja.nota && <Linea etiqueta="Nota" valor={caja.nota} />}
            {caja.arqueo && caja.arqueo.length > 0 && (
                <div className="mt-2 border-t border-slate-200 pt-2">
                    <p className="mb-1 font-semibold text-slate-800">Conteo por denominación</p>
                    {caja.arqueo.map((c) => (
                        <Linea
                            key={c.denominacion}
                            etiqueta={`${c.cantidad} × ${soles(cent(c.denominacion))}`}
                            valor={soles(cent(c.denominacion) * c.cantidad)}
                        />
                    ))}
                </div>
            )}
        </div>
    );
}

function Linea({
    etiqueta,
    valor,
    tono,
    fuerte,
}: {
    etiqueta: string;
    valor: string;
    tono?: string;
    fuerte?: boolean;
}) {
    return (
        <div className={cn('flex items-center justify-between py-1', fuerte && 'border-t border-slate-200 pt-2')}>
            <span className={cn('text-slate-500', fuerte && 'font-semibold text-slate-800')}>{etiqueta}</span>
            <span className={cn('font-semibold text-slate-800', fuerte && 'text-base font-extrabold', tono)}>
                {valor}
            </span>
        </div>
    );
}

/* ---------- Cobro ---------- */

interface Parte {
    etiqueta: string;
    metodo: Metodo;
    monto: string;
    recibido: string;
    operacion: string;
    medio: number | '';
}

type Modo = 'uno' | 'comensal' | 'iguales';

function CobroModal({
    pedido,
    metodos,
    medios,
    facturacion,
    clientes,
    onClose,
}: {
    pedido: Pedido;
    metodos: Metodo[];
    medios: MedioCobro[];
    facturacion: Facturacion;
    clientes: ClienteConDoc[];
    onClose: () => void;
}) {
    const platos = platosDe(pedido);
    const total = cent(pedido.total);
    const envio = cent(pedido.envio ?? '0');
    const [descuento, setDescuento] = useState('');
    const [propina, setPropina] = useState('');
    const [info, setInfo] = useState<Descuentos | null>(null);
    const [clienteId, setClienteId] = useState<number | null>(pedido.cliente_id ?? null);
    const [codigo, setCodigo] = useState('');
    const [cupon, setCupon] = useState<{ codigo: string; monto: number } | null>(null);
    const [cuponError, setCuponError] = useState<string>();
    const [puntos, setPuntos] = useState('');

    useEffect(() => {
        void consultarDescuentos(pedido.id, '', clienteId).then(setInfo);
    }, [pedido.id, clienteId]);

    const aplicarCupon = async () => {
        const d = await consultarDescuentos(pedido.id, codigo.trim(), clienteId);
        if (d?.cupon_descuento) {
            setCupon({ codigo: codigo.trim().toUpperCase(), monto: cent(d.cupon_descuento) });
            setCuponError(undefined);
        } else {
            setCupon(null);
            setCuponError(d?.cupon_error ?? 'No se pudo revisar el cupón.');
        }
    };

    const programa = info?.programa;
    const clienteInfo = info?.cliente && info.cliente.id === clienteId ? info.cliente : null;
    const credito = clienteInfo ? info?.credito : undefined;
    const puedeCanjear = Boolean(programa?.activo && clienteInfo && clienteInfo.puntos >= programa.minimo_canje);
    const nPuntos = puedeCanjear ? Math.min(Math.max(0, Math.floor(Number(puntos) || 0)), clienteInfo?.puntos ?? 0) : 0;
    const promo = cent(info?.promocion ?? '0');
    const valorPuntos = programa ? Math.round(nPuntos * Number(programa.valor_punto) * 100) : 0;
    const descTotal = promo + (cupon?.monto ?? 0) + cent(descuento) + valorPuntos;
    const [modo, setModo] = useState<Modo>('uno');
    const [iguales, setIguales] = useState(Math.max(2, Math.min(pedido.personas, 10)));
    const [partes, setPartes] = useState<Parte[]>([]);
    const [error, setError] = useState<string>();
    const [enviando, setEnviando] = useState(false);
    const [comprobante, setComprobante] = useState<DatosComprobante>({
        tipo: facturacion.tipos.includes('03') ? '03' : (facturacion.tipos[0] ?? ''),
        cliente_tipo_doc: '',
        cliente_num_doc: '',
        cliente_nombre: '',
        cliente_direccion: '',
        detraccion_codigo: '',
    });

    const cuenta = Math.max(0, total - descTotal + envio + cent(propina));
    const adelanto = Math.min(cent(info?.adelanto?.monto ?? '0'), cuenta);
    const porPagar = cuenta - adelanto;

    // Cada vez que cambia la forma de dividir o el monto, se vuelven a calcular las partes (los métodos se conservan).
    useEffect(() => {
        let nuevas: { etiqueta: string; monto: number }[];
        if (modo === 'comensal') {
            const n = Math.max(1, pedido.personas);
            const subtotal = (c: number | null) =>
                platos.filter((i) => i.comensal === c).reduce((s, i) => s + cent(i.precio) * i.cantidad, 0);
            const compartido = subtotal(null) / n;
            const grupos = Array.from({ length: n }, (_, k) => ({
                etiqueta: nombreComensal(k + 1, pedido.personas, pedido.ninos),
                peso: subtotal(k + 1) + compartido,
            })).filter((g) => g.peso > 0);
            const montos = repartir(
                grupos.map((g) => g.peso),
                porPagar,
            );
            nuevas = grupos.map((g, i) => ({ etiqueta: g.etiqueta, monto: montos[i] }));
        } else if (modo === 'iguales') {
            nuevas = repartir(Array(iguales).fill(1), porPagar).map((m, i) => ({
                etiqueta: `Parte ${i + 1}`,
                monto: m,
            }));
        } else {
            nuevas = [{ etiqueta: 'Pago', monto: porPagar }];
        }
        // Si el adelanto cubre la cuenta, no hay nada más que cobrar.
        if (porPagar === 0) nuevas = [];
        setPartes((antes) =>
            nuevas.map((n, i) => ({
                etiqueta: n.etiqueta,
                monto: aTexto(n.monto),
                metodo: antes[i]?.metodo ?? 'efectivo',
                recibido: '',
                operacion: '',
                medio: '',
            })),
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [modo, iguales, porPagar]);

    const pagado = partes.reduce((s, p) => s + cent(p.monto), 0);
    const alCredito = partes.filter((p) => p.metodo === 'credito').reduce((s, p) => s + cent(p.monto), 0);
    const falta = porPagar - pagado;
    const vuelto = partes.reduce(
        (s, p) => s + (p.metodo === 'efectivo' && p.recibido ? Math.max(0, cent(p.recibido) - cent(p.monto)) : 0),
        0,
    );

    const cambiar = (i: number, cambio: Partial<Parte>) =>
        setPartes((ps) => ps.map((p, k) => (k === i ? { ...p, ...cambio } : p)));

    const agregar = () =>
        setPartes((ps) => [
            ...ps,
            {
                etiqueta: `Pago ${ps.length + 1}`,
                metodo: 'tarjeta',
                monto: aTexto(Math.max(0, falta)),
                recibido: '',
                operacion: '',
                medio: '',
            },
        ]);

    const cobrar = () => {
        router.post(
            `/pedidos/${pedido.id}/cobro`,
            {
                descuento: aTexto(cent(descuento)),
                propina: aTexto(cent(propina)),
                cupon: cupon?.codigo ?? null,
                cliente_id: clienteId,
                puntos: nPuntos,
                pagos: partes.map((p) => ({
                    metodo: p.metodo,
                    monto: aTexto(cent(p.monto)),
                    recibido: p.metodo === 'efectivo' && p.recibido ? aTexto(cent(p.recibido)) : null,
                    operacion: !sinOperacion(p.metodo) && p.operacion.trim() ? p.operacion.trim() : null,
                    medio_cobro_id: !sinOperacion(p.metodo) && p.medio ? p.medio : null,
                })),
                comprobante: {
                    ...comprobante,
                    cliente_direccion: comprobante.cliente_direccion || null,
                    detraccion_codigo:
                        comprobante.tipo === '01' && comprobante.detraccion_codigo
                            ? comprobante.detraccion_codigo
                            : null,
                },
            },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: onClose,
                onError: (errors) => setError(Object.values(errors)[0]),
            },
        );
    };

    const propinaPct = (pct: number) => setPropina(aTexto(Math.round((total * pct) / 100)));

    return (
        <Modal
            open
            onClose={onClose}
            title={`Cobrar ${mesaDe(pedido)}`}
            size="3xl"
            footer={
                <div className="flex w-full flex-wrap items-center justify-between gap-3">
                    <div className="text-sm">
                        {falta === 0 ? (
                            <span className="font-semibold text-emerald-700">Pagos completos</span>
                        ) : falta > 0 ? (
                            <span className="font-semibold text-amber-700">Falta {soles(falta)}</span>
                        ) : (
                            <span className="font-semibold text-red-600">Sobra {soles(-falta)}: ajusta los montos</span>
                        )}
                        {vuelto > 0 && <span className="ml-3 font-bold text-slate-900">Vuelto {soles(vuelto)}</span>}
                    </div>
                    <div className="flex gap-2">
                        <Button variant="secondary" onClick={onClose}>
                            Cancelar
                        </Button>
                        <Button
                            onClick={cobrar}
                            loading={enviando}
                            disabled={falta !== 0 || (partes.length === 0 && porPagar > 0)}
                        >
                            <Wallet className="h-4 w-4" /> Cobrar {soles(porPagar)}
                        </Button>
                    </div>
                </div>
            }
        >
            <div className="grid gap-5 md:grid-cols-[15rem_1fr]">
                {/* La cuenta */}
                <div className="space-y-3">
                    <div className="max-h-56 overflow-y-auto rounded-xl border border-slate-200">
                        <ul className="divide-y divide-slate-100 text-sm">
                            {platos.map((i) => (
                                <li key={i.id} className="flex items-start justify-between gap-2 px-3 py-1.5">
                                    <span className="min-w-0 text-slate-700">
                                        {i.cantidad}× {i.nombre}
                                        {i.opciones && i.opciones.length > 0 && (
                                            <span className="block text-xs text-slate-500">
                                                {detalleElecciones(i.opciones)}
                                            </span>
                                        )}
                                        {i.comensal !== null && (
                                            <span className="ml-1 rounded bg-slate-100 px-1 text-[10px] font-semibold text-slate-500">
                                                {nombreComensal(i.comensal, pedido.personas, pedido.ninos)}
                                            </span>
                                        )}
                                    </span>
                                    <span className="shrink-0 font-semibold">{soles(cent(i.precio) * i.cantidad)}</span>
                                </li>
                            ))}
                        </ul>
                    </div>
                    {(info?.promociones ?? []).map((p) => (
                        <p
                            key={p.nombre}
                            className="flex items-center justify-between gap-2 rounded-lg bg-emerald-50 px-2.5 py-1.5 text-xs font-semibold text-emerald-800"
                        >
                            <span className="flex items-center gap-1">
                                <Tag className="h-3.5 w-3.5" /> {p.nombre}
                            </span>
                            <span>− {soles(cent(p.monto))}</span>
                        </p>
                    ))}
                    {cupon ? (
                        <p className="flex items-center justify-between gap-2 rounded-lg bg-violet-50 px-2.5 py-1.5 text-xs font-semibold text-violet-800">
                            <span className="flex items-center gap-1">
                                <Ticket className="h-3.5 w-3.5" /> {cupon.codigo} · − {soles(cupon.monto)}
                            </span>
                            <button type="button" className="cursor-pointer underline" onClick={() => setCupon(null)}>
                                Quitar
                            </button>
                        </p>
                    ) : (
                        <div className="flex items-end gap-1.5">
                            <div className="min-w-0 flex-1">
                                <Input
                                    label="Cupón"
                                    icon={Ticket}
                                    opcional
                                    placeholder="CÓDIGO"
                                    value={codigo}
                                    error={cuponError}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => setCodigo(e.target.value)}
                                />
                            </div>
                            <Button
                                variant="secondary"
                                disabled={!codigo.trim()}
                                onClick={() => void aplicarCupon()}
                                className={cn(cuponError && 'mb-5')}
                            >
                                Aplicar
                            </Button>
                        </div>
                    )}
                    {(programa?.activo || alCredito > 0) && (
                        <div className="space-y-1.5">
                            <SearchSelect
                                label="Cliente"
                                value={clienteId ?? ''}
                                placeholder="Busca por nombre o teléfono…"
                                onChange={(id: number) => {
                                    setClienteId(id ? Number(id) : null);
                                    setPuntos('');
                                }}
                                options={clientes.map((c) => ({
                                    value: c.id,
                                    label: c.nombre,
                                    detalle: [c.telefono, c.num_doc, `${c.puntos} pts`].filter(Boolean).join(' · '),
                                }))}
                            />
                            {alCredito > 0 && (
                                <p
                                    className={cn(
                                        'text-xs font-semibold',
                                        credito && cent(credito.disponible) >= alCredito
                                            ? 'text-emerald-700'
                                            : 'text-red-600',
                                    )}
                                >
                                    {!clienteId
                                        ? 'Elige al cliente que queda debiendo.'
                                        : credito
                                          ? `Crédito disponible ${soles(cent(credito.disponible))} · ${credito.dias} días`
                                          : 'Este cliente no tiene crédito.'}
                                </p>
                            )}
                            {clienteInfo && programa?.activo && (
                                <p className="text-xs text-slate-500">
                                    Tiene {clienteInfo.puntos} puntos
                                    {clienteInfo.puntos > 0 &&
                                        ` (S/ ${(clienteInfo.puntos * Number(programa.valor_punto)).toFixed(2)})`}
                                    {!puedeCanjear && ` · se canjea desde ${programa.minimo_canje}`}
                                </p>
                            )}
                            {puedeCanjear && (
                                <Input
                                    label="Canjear puntos"
                                    icon={Gift}
                                    opcional
                                    type="number"
                                    min="0"
                                    max={clienteInfo?.puntos}
                                    placeholder="0"
                                    value={puntos}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => setPuntos(e.target.value)}
                                />
                            )}
                        </div>
                    )}
                    <Input
                        label="Descuento (S/)"
                        icon={MinusCircle}
                        opcional
                        type="number"
                        min="0"
                        step="0.10"
                        placeholder="0.00"
                        value={descuento}
                        onChange={(e) => setDescuento(e.target.value)}
                    />
                    <div>
                        <Input
                            label="Propina (S/)"
                            icon={HandCoins}
                            opcional
                            type="number"
                            min="0"
                            step="0.10"
                            placeholder="0.00"
                            value={propina}
                            onChange={(e) => setPropina(e.target.value)}
                        />
                        <div className="mt-1.5 flex gap-1">
                            {[0, 5, 10, 15].map((pct) => (
                                <button
                                    key={pct}
                                    type="button"
                                    onClick={() => propinaPct(pct)}
                                    className="flex flex-1 cursor-pointer items-center justify-center gap-0.5 rounded-md bg-slate-100 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-200"
                                >
                                    {pct}
                                    <Percent className="h-3 w-3" />
                                </button>
                            ))}
                        </div>
                    </div>
                    <div className="rounded-xl bg-slate-50 p-3 text-sm">
                        <Linea etiqueta="Consumo" valor={soles(total)} />
                        {promo > 0 && <Linea etiqueta="Promociones" valor={`− ${soles(promo)}`} />}
                        {cupon && <Linea etiqueta="Cupón" valor={`− ${soles(cupon.monto)}`} />}
                        {valorPuntos > 0 && <Linea etiqueta={`${nPuntos} puntos`} valor={`− ${soles(valorPuntos)}`} />}
                        {cent(descuento) > 0 && <Linea etiqueta="Descuento" valor={`− ${soles(cent(descuento))}`} />}
                        {envio > 0 && <Linea etiqueta="Delivery" valor={`+ ${soles(envio)}`} />}
                        {cent(propina) > 0 && <Linea etiqueta="Propina" valor={`+ ${soles(cent(propina))}`} />}
                        {adelanto > 0 && (
                            <Linea
                                etiqueta={`Adelanto · ${info?.adelanto?.nombre ?? 'reserva'}`}
                                valor={`− ${soles(adelanto)}`}
                            />
                        )}
                        <Linea etiqueta="A pagar" valor={soles(porPagar)} fuerte />
                    </div>
                </div>

                {/* Los pagos */}
                <div className="min-w-0 space-y-3">
                    <div className="flex flex-wrap items-center gap-2">
                        <div className="flex rounded-lg bg-slate-100 p-1 text-xs font-semibold">
                            {(
                                [
                                    ['uno', 'Un pago'],
                                    ['comensal', 'Por comensal'],
                                    ['iguales', 'Partes iguales'],
                                ] as [Modo, string][]
                            ).map(([m, label]) => (
                                <button
                                    key={m}
                                    type="button"
                                    onClick={() => setModo(m)}
                                    className={cn(
                                        'cursor-pointer rounded-md px-3 py-1.5 transition',
                                        modo === m
                                            ? 'bg-white text-slate-900 shadow-sm'
                                            : 'text-slate-500 hover:text-slate-800',
                                    )}
                                >
                                    {label}
                                </button>
                            ))}
                        </div>
                        {modo === 'iguales' && (
                            <span className="flex items-center gap-1 text-xs text-slate-500">
                                en
                                <input
                                    type="number"
                                    min={2}
                                    max={20}
                                    value={iguales}
                                    onChange={(e) => setIguales(Math.min(20, Math.max(2, Number(e.target.value) || 2)))}
                                    className="h-7 w-14 rounded-md border border-transparent bg-field px-2 text-center text-sm font-semibold focus:border-primary-600/60 focus:bg-white focus:outline-none"
                                />
                                partes
                            </span>
                        )}
                    </div>

                    {error && <Alert variant="error">{error}</Alert>}

                    <div className="max-h-[22rem] space-y-2 overflow-y-auto pr-1">
                        {partes.map((p, i) => (
                            <FilaPago
                                key={i}
                                parte={p}
                                metodos={metodos}
                                medios={medios.filter((m) => m.metodo === p.metodo)}
                                quitable={partes.length > 1}
                                onCambiar={(c) => cambiar(i, c)}
                                onQuitar={() => setPartes((ps) => ps.filter((_, k) => k !== i))}
                            />
                        ))}
                    </div>

                    {falta > 0 && (
                        <button
                            type="button"
                            onClick={agregar}
                            className="flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-xl border border-dashed border-slate-300 py-2 text-xs font-semibold text-slate-600 hover:border-primary-600/50 hover:text-primary-700"
                        >
                            <Plus className="h-3.5 w-3.5" /> Agregar pago por {soles(falta)}
                        </button>
                    )}

                    {facturacion.tipos.length > 0 && (
                        <CamposComprobante
                            datos={comprobante}
                            facturacion={facturacion}
                            clientes={clientes}
                            monto={total - descTotal + envio}
                            onCambiar={(c) => setComprobante((d) => ({ ...d, ...c }))}
                        />
                    )}
                </div>
            </div>
        </Modal>
    );
}

/** Hasta este monto (en céntimos) SUNAT acepta una boleta sin identificar al cliente. */
const BOLETA_SIN_DNI = 70000;

function CamposComprobante({
    datos,
    facturacion,
    clientes,
    monto,
    onCambiar,
}: {
    datos: DatosComprobante;
    facturacion: Facturacion;
    clientes: ClienteConDoc[];
    monto: number;
    onCambiar: (c: Partial<DatosComprobante>) => void;
}) {
    const factura = datos.tipo === '01';
    const pideDni = datos.tipo === '03' && monto > BOLETA_SIN_DNI;
    const varios =
        !datos.cliente_num_doc && (!datos.cliente_nombre || datos.cliente_nombre.toUpperCase() === 'CLIENTES VARIOS');

    return (
        <div className="space-y-2.5 rounded-xl border border-slate-200 p-3">
            <div className="flex flex-wrap items-center justify-between gap-2">
                <span className="flex items-center gap-1.5 text-xs font-bold uppercase tracking-wide text-slate-500">
                    <Receipt className="h-3.5 w-3.5" /> Comprobante
                    {facturacion.entorno === 'beta' && datos.tipo !== 'NV' && datos.tipo !== '' && (
                        <span className="rounded bg-amber-100 px-1.5 py-0.5 text-[10px] text-amber-800 normal-case">
                            SUNAT beta (prueba)
                        </span>
                    )}
                </span>
                <div className="flex rounded-lg bg-slate-100 p-1 text-xs font-semibold">
                    {(['', ...facturacion.tipos] as (TipoComprobante | '')[]).map((t) => (
                        <button
                            key={t || 'ninguno'}
                            type="button"
                            onClick={() => onCambiar({ tipo: t })}
                            className={cn(
                                'cursor-pointer rounded-md px-2.5 py-1 transition',
                                datos.tipo === t
                                    ? 'bg-white text-slate-900 shadow-sm'
                                    : 'text-slate-500 hover:text-slate-800',
                            )}
                        >
                            {t ? TIPOS_COMPROBANTE[t] : 'Sin comprobante'}
                        </button>
                    ))}
                </div>
            </div>
            {datos.tipo !== '' && !factura && (
                <div className="flex flex-wrap items-center gap-2">
                    <button
                        type="button"
                        disabled={pideDni}
                        onClick={() => onCambiar({ cliente_num_doc: '', cliente_nombre: '', cliente_direccion: '' })}
                        className={cn(
                            'inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-semibold transition disabled:cursor-not-allowed disabled:opacity-50',
                            varios && !pideDni
                                ? 'border-primary-600 bg-primary-50 text-primary-700'
                                : 'border-slate-200 text-slate-600 hover:border-slate-300',
                        )}
                    >
                        <Users className="h-3.5 w-3.5" /> Clientes varios
                    </button>
                    {pideDni && (
                        <span className="text-xs font-semibold text-amber-700">
                            Más de S/ 700: SUNAT pide el DNI del cliente.
                        </span>
                    )}
                </div>
            )}
            {datos.tipo !== '' && datos.tipo !== 'NV' && clientes.length > 0 && (
                <SearchSelect
                    label="Cliente registrado"
                    value=""
                    placeholder="Busca por nombre, DNI o RUC…"
                    onChange={(id: number) => {
                        const c = clientes.find((x) => x.id === Number(id));
                        if (c) {
                            onCambiar({
                                cliente_num_doc: c.num_doc ?? '',
                                cliente_nombre: c.nombre,
                                cliente_direccion: c.direccion ?? '',
                            });
                        }
                    }}
                    options={clientes
                        .filter((c) => c.num_doc && (!factura || c.tipo_doc === 'ruc'))
                        .map((c) => ({
                            value: c.id,
                            label: c.nombre,
                            detalle: `${c.tipo_doc.toUpperCase()} ${c.num_doc}`,
                        }))}
                />
            )}
            {datos.tipo !== '' && (
                <div className="grid gap-2 sm:grid-cols-[9rem_1fr]">
                    <Input
                        label={factura ? 'RUC' : 'DNI / RUC'}
                        opcional={!factura}
                        inputMode="numeric"
                        maxLength={factura ? 11 : 12}
                        placeholder={factura ? '20123456789' : 'Clientes varios'}
                        value={datos.cliente_num_doc}
                        onChange={(e) => onCambiar({ cliente_num_doc: e.target.value.trim() })}
                    />
                    <Input
                        label={factura ? 'Razón social' : 'Nombre'}
                        opcional={!factura}
                        placeholder={factura ? 'Empresa S.A.C.' : 'CLIENTES VARIOS'}
                        value={datos.cliente_nombre}
                        onChange={(e) => onCambiar({ cliente_nombre: e.target.value })}
                    />
                    {factura && (
                        <div className="sm:col-span-2">
                            <Input
                                label="Dirección"
                                opcional
                                value={datos.cliente_direccion}
                                onChange={(e) => onCambiar({ cliente_direccion: e.target.value })}
                            />
                        </div>
                    )}
                    {factura && facturacion.detracciones.length > 0 && (
                        <div className="sm:col-span-2">
                            <Select
                                label="Detracción"
                                icon={null}
                                value={datos.detraccion_codigo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    onCambiar({ detraccion_codigo: e.target.value })
                                }
                                options={[
                                    { value: '', label: 'No sujeta' },
                                    ...facturacion.detracciones.map((d) => ({
                                        value: d.codigo,
                                        label: `${d.codigo} · ${d.descripcion} (${Number(d.porcentaje)}%)`,
                                    })),
                                ]}
                            />
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

function FilaPago({
    parte,
    metodos,
    medios,
    quitable,
    onCambiar,
    onQuitar,
}: {
    parte: Parte;
    metodos: Metodo[];
    medios: MedioCobro[];
    quitable: boolean;
    onCambiar: (c: Partial<Parte>) => void;
    onQuitar: () => void;
}) {
    const monto = cent(parte.monto);
    const billetes = [1000, 2000, 5000, 10000, 20000].filter((b) => b > monto).slice(0, 3);
    const vuelto = parte.recibido ? cent(parte.recibido) - monto : 0;

    return (
        <div className="rounded-xl border border-slate-200 p-3">
            <div className="flex items-center justify-between gap-2">
                <span className="text-xs font-bold uppercase tracking-wide text-slate-500">{parte.etiqueta}</span>
                {quitable && (
                    <button
                        type="button"
                        aria-label="Quitar pago"
                        onClick={onQuitar}
                        className="cursor-pointer rounded p-1 text-slate-400 hover:bg-red-50 hover:text-red-600"
                    >
                        <Trash2 className="h-3.5 w-3.5" />
                    </button>
                )}
            </div>
            <div className="mt-2 flex flex-wrap gap-1.5">
                {metodos.map((m) => {
                    const { label, icono: Icono } = METODOS[m];
                    const activo = parte.metodo === m;
                    return (
                        <button
                            key={m}
                            type="button"
                            onClick={() => onCambiar({ metodo: m, medio: '' })}
                            className={cn(
                                'flex cursor-pointer items-center gap-1 rounded-lg border px-2.5 py-1.5 text-xs font-semibold transition',
                                activo
                                    ? 'border-primary-600/40 bg-primary-50 text-primary-700 ring-2 ring-primary-600/15'
                                    : 'border-slate-200 text-slate-500 hover:border-slate-300 hover:text-slate-800',
                            )}
                        >
                            <Icono className="h-3.5 w-3.5" /> {label}
                        </button>
                    );
                })}
            </div>
            <div className="mt-2 grid gap-2 sm:grid-cols-2">
                <Input
                    label="Monto"
                    icon={Wallet}
                    type="number"
                    min="0"
                    step="0.10"
                    value={parte.monto}
                    onChange={(e) => onCambiar({ monto: e.target.value })}
                />
                {parte.metodo === 'efectivo' && (
                    <Input
                        label="Recibido"
                        icon={Banknote}
                        opcional
                        type="number"
                        min="0"
                        step="0.10"
                        placeholder={parte.monto}
                        value={parte.recibido}
                        onChange={(e) => onCambiar({ recibido: e.target.value })}
                    />
                )}
                {medios.length > 1 && (
                    <Select
                        label="Entró a"
                        icon={null}
                        value={parte.medio}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            onCambiar({ medio: e.target.value ? Number(e.target.value) : '' })
                        }
                        options={[
                            { value: '', label: 'Elige…' },
                            ...medios.map((m) => ({ value: m.id, label: m.nombre })),
                        ]}
                    />
                )}
                {!sinOperacion(parte.metodo) && (
                    <Input
                        label="N° de operación"
                        icon={Hash}
                        opcional
                        maxLength={40}
                        value={parte.operacion}
                        onChange={(e) => onCambiar({ operacion: e.target.value })}
                    />
                )}
            </div>
            {parte.metodo === 'efectivo' && (
                <div className="mt-2 flex flex-wrap items-center gap-1.5">
                    <button
                        type="button"
                        onClick={() => onCambiar({ recibido: parte.monto })}
                        className="cursor-pointer rounded-md bg-slate-100 px-2 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-200"
                    >
                        Exacto
                    </button>
                    {billetes.map((b) => (
                        <button
                            key={b}
                            type="button"
                            onClick={() => onCambiar({ recibido: aTexto(b) })}
                            className="cursor-pointer rounded-md bg-emerald-50 px-2 py-1 text-[11px] font-semibold text-emerald-700 hover:bg-emerald-100"
                        >
                            {soles(b)}
                        </button>
                    ))}
                    {parte.recibido && (
                        <span
                            className={cn('ml-auto text-xs font-bold', vuelto < 0 ? 'text-red-600' : 'text-slate-900')}
                        >
                            {vuelto < 0 ? `Faltan ${soles(-vuelto)}` : `Vuelto ${soles(vuelto)}`}
                        </span>
                    )}
                </div>
            )}
        </div>
    );
}

/* ---------- Movimientos y cierre ---------- */

function MovimientoModal({ cajaId, onClose }: { cajaId: number; onClose: () => void }) {
    const [tipo, setTipo] = useState<'ingreso' | 'egreso'>('egreso');
    const [monto, setMonto] = useState('');
    const [concepto, setConcepto] = useState('');
    const [errores, setErrores] = useState<Record<string, string>>({});
    const [enviando, setEnviando] = useState(false);

    const guardar = (e: FormEvent) => {
        e.preventDefault();
        router.post(
            `/cajas/${cajaId}/movimientos`,
            { tipo, monto: monto || '0', concepto },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: onClose,
                onError: setErrores,
            },
        );
    };

    return (
        <Modal
            open
            onClose={onClose}
            title="Ingreso o egreso de efectivo"
            size="md"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="movimiento" loading={enviando}>
                        Registrar
                    </Button>
                </>
            }
        >
            <form id="movimiento" onSubmit={guardar} className="space-y-4">
                <div className="grid grid-cols-2 gap-2">
                    {(
                        [
                            ['ingreso', 'Ingreso', ArrowDownCircle, 'Sencillo, fondo extra…'],
                            ['egreso', 'Egreso', ArrowUpCircle, 'Compras, pagos menores…'],
                        ] as const
                    ).map(([t, label, Icono, ayuda]) => (
                        <button
                            key={t}
                            type="button"
                            onClick={() => setTipo(t)}
                            className={cn(
                                'flex cursor-pointer flex-col items-start rounded-xl border p-3 text-left transition',
                                tipo === t
                                    ? t === 'ingreso'
                                        ? 'border-emerald-300 bg-emerald-50 ring-2 ring-emerald-100'
                                        : 'border-red-300 bg-red-50 ring-2 ring-red-100'
                                    : 'border-slate-200 hover:border-slate-300',
                            )}
                        >
                            <span
                                className={cn(
                                    'flex items-center gap-1.5 text-sm font-bold',
                                    t === 'ingreso' ? 'text-emerald-700' : 'text-red-600',
                                )}
                            >
                                <Icono className="h-4 w-4" /> {label}
                            </span>
                            <span className="text-xs text-slate-500">{ayuda}</span>
                        </button>
                    ))}
                </div>
                <Input
                    label="Monto (S/)"
                    icon={Banknote}
                    type="number"
                    min="0"
                    step="0.10"
                    placeholder="0.00"
                    autoFocus
                    value={monto}
                    error={errores.monto}
                    onChange={(e) => setMonto(e.target.value)}
                />
                <Input
                    label="Concepto"
                    icon={Receipt}
                    placeholder="Ej. compra de hielo"
                    value={concepto}
                    error={errores.concepto}
                    onChange={(e) => setConcepto(e.target.value)}
                />
            </form>
        </Modal>
    );
}

function CierreModal({
    turno,
    pendientes,
    denominaciones,
    onClose,
}: {
    turno: Turno;
    pendientes: number;
    denominaciones: string[];
    onClose: () => void;
}) {
    const r = turno.resumen;
    const esperado = cent(r.efectivo_esperado);
    const [cantidades, setCantidades] = useState<Record<string, string>>({});
    const [escrito, setEscrito] = useState('');
    const [fondoEscrito, setFondoEscrito] = useState<string | null>(null);
    const [nota, setNota] = useState('');
    const [errores, setErrores] = useState<Record<string, string>>({});
    const [enviando, setEnviando] = useState(false);

    const cantidad = (d: string) => Math.max(0, Math.floor(Number(cantidades[d] || 0)));
    const totalArqueo = denominaciones.reduce((t, d) => t + cent(d) * cantidad(d), 0);
    const esBillete = (d: string) => cent(d) >= 1000;
    const subtotal = (billete: boolean) =>
        denominaciones.filter((d) => esBillete(d) === billete).reduce((t, d) => t + cent(d) * cantidad(d), 0);
    // Si se contó por billetes y monedas, el total sale del conteo.
    const contarlo = totalArqueo > 0;
    const contado = contarlo ? aTexto(totalArqueo) : escrito;
    const hayContado = contarlo || escrito !== '';
    // Por defecto todo lo contado va a la bóveda; el cajero decide cuánto dejar.
    const fondo = fondoEscrito ?? '0.00';
    const aBoveda = cent(contado) - cent(fondo);
    const diferencia = hayContado ? cent(contado) - esperado : null;
    const errorArqueo = Object.entries(errores).find(([k]) => k.startsWith('arqueo'))?.[1];

    const cerrar = (e: FormEvent) => {
        e.preventDefault();
        router.post(
            `/cajas/${turno.caja.id}/cierre`,
            {
                monto_contado: contado,
                arqueo: contarlo
                    ? denominaciones
                          .filter((d) => cantidad(d) > 0)
                          .map((d) => ({ denominacion: d, cantidad: cantidad(d) }))
                    : [],
                fondo: fondo || '0',
                nota: nota || null,
            },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: onClose,
                onError: setErrores,
            },
        );
    };

    return (
        <Modal
            open
            onClose={onClose}
            title="Cerrar caja"
            size="2xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="cierre" loading={enviando} disabled={!hayContado}>
                        <Lock className="h-4 w-4" /> Cerrar caja
                    </Button>
                </>
            }
        >
            <form id="cierre" onSubmit={cerrar} className="grid gap-5 md:grid-cols-2">
                <div className="self-start overflow-hidden rounded-xl border border-slate-200">
                    <table className="w-full text-sm">
                        <thead className="bg-slate-50 text-xs font-semibold text-slate-600">
                            <tr>
                                <th className="px-3 py-2 text-left">Billetes y monedas</th>
                                <th className="px-2 py-2 text-center">Cantidad</th>
                                <th className="px-3 py-2 text-right">Importe</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-slate-100">
                            {denominaciones.map((d) => (
                                <tr key={d}>
                                    <td className="px-3 py-1.5 whitespace-nowrap text-slate-700">
                                        {esBillete(d) ? 'Billete' : 'Moneda'} {soles(cent(d))}
                                    </td>
                                    <td className="px-2 py-1.5 text-center">
                                        <input
                                            type="number"
                                            min="0"
                                            step="1"
                                            inputMode="numeric"
                                            placeholder="0"
                                            aria-label={`Cantidad de S/ ${d}`}
                                            value={cantidades[d] ?? ''}
                                            onChange={(e) => setCantidades({ ...cantidades, [d]: e.target.value })}
                                            className="h-8 w-20 rounded-lg border border-slate-300 px-2 text-center text-sm focus:border-primary-500 focus:ring-primary-500"
                                        />
                                    </td>
                                    <td className="px-3 py-1.5 text-right font-semibold whitespace-nowrap text-slate-800 tabular-nums">
                                        {soles(cent(d) * cantidad(d))}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                    <div className="space-y-0.5 border-t border-slate-200 bg-slate-50 px-3 py-2 text-sm">
                        <Linea etiqueta="Billetes" valor={soles(subtotal(true))} />
                        <Linea etiqueta="Monedas" valor={soles(subtotal(false))} />
                        <Linea etiqueta="Total contado" valor={soles(totalArqueo)} fuerte />
                    </div>
                </div>

                <div className="space-y-4">
                    {pendientes > 0 && (
                        <Alert variant="warning">
                            Quedan {pendientes} {pendientes === 1 ? 'cuenta' : 'cuentas'} por cobrar: se cobrarán en la
                            siguiente caja.
                        </Alert>
                    )}
                    <div className="rounded-xl bg-slate-50 p-3 text-sm">
                        <Linea etiqueta="Fondo inicial" valor={soles(cent(r.inicial))} />
                        <Linea etiqueta="Ventas en efectivo" valor={`+ ${soles(cent(r.por_metodo.efectivo))}`} />
                        <Linea etiqueta="Ingresos" valor={`+ ${soles(cent(r.ingresos))}`} />
                        <Linea etiqueta="Egresos" valor={`− ${soles(cent(r.egresos))}`} />
                        <Linea etiqueta="Debe haber en el cajón" valor={soles(esperado)} fuerte />
                    </div>
                    <Input
                        label="Efectivo contado (S/)"
                        icon={Banknote}
                        type="number"
                        min="0"
                        step="0.10"
                        inputMode="decimal"
                        placeholder="0.00"
                        autoFocus
                        readOnly={contarlo}
                        value={contado}
                        error={errorArqueo ?? errores.monto_contado}
                        onChange={(e) => setEscrito(e.target.value)}
                    />
                    <div
                        className={cn(
                            'flex items-center justify-between rounded-xl px-3 py-2.5 text-sm font-bold',
                            diferencia === null
                                ? 'bg-slate-50 text-slate-600'
                                : diferencia === 0
                                  ? 'bg-emerald-50 text-emerald-700'
                                  : diferencia > 0
                                    ? 'bg-sky-50 text-sky-700'
                                    : 'bg-red-50 text-red-600',
                        )}
                    >
                        <span>
                            {diferencia === null
                                ? 'Diferencia'
                                : diferencia === 0
                                  ? 'Cuadra exacto'
                                  : diferencia > 0
                                    ? 'Sobran'
                                    : 'Faltan'}
                        </span>
                        <span className="tabular-nums">{diferencia === null ? '—' : soles(Math.abs(diferencia))}</span>
                    </div>
                    {hayContado && (
                        <div className="grid grid-cols-2 gap-3">
                            <Input
                                label="Dejar en caja (S/)"
                                icon={Wallet}
                                type="number"
                                min="0"
                                step="0.10"
                                inputMode="decimal"
                                value={fondo}
                                error={
                                    errores.fondo ?? (aBoveda < 0 ? 'No puede quedar más de lo contado.' : undefined)
                                }
                                onChange={(e) => setFondoEscrito(e.target.value)}
                            />
                            <div>
                                <p className="mb-1.5 text-sm font-semibold text-gray-800">A bóveda</p>
                                <p className="flex h-9 items-center gap-2 rounded-lg bg-slate-50 px-3 text-sm font-bold text-slate-800">
                                    <Vault className="h-4 w-4 text-primary-600" /> {soles(Math.max(0, aBoveda))}
                                </p>
                            </div>
                        </div>
                    )}
                    <Input
                        label="Nota"
                        icon={Receipt}
                        opcional
                        placeholder="Ej. faltante por vuelto mal dado"
                        value={nota}
                        error={errores.nota}
                        onChange={(e) => setNota(e.target.value)}
                    />
                </div>
            </form>
        </Modal>
    );
}

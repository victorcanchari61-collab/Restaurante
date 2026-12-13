import { Head, router, usePage } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import {
    Baby,
    BellRing,
    Check,
    Clock,
    LayoutGrid,
    Link2,
    Plus,
    PlusCircle,
    Receipt,
    SearchX,
    Settings2,
    User,
    UserCheck,
    Users,
    UtensilsCrossed,
    Wallet,
    X,
} from 'lucide-react';
import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react';
import Contador from '@/components/Contador';
import { CuentaEnCabecera } from '@/components/PageHeader';
import PedidosQrPorConfirmar, { type PedidoQr } from '@/components/PedidosQr';
import { type Area, type EstadoMesa, type Mesa } from '@/components/Salon';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { detalleElecciones, type Eleccion } from '@/lib/modificadores';
import { usePermisos } from '@/lib/permisos';

interface Item {
    id: number;
    nombre: string;
    precio: string;
    opciones: Eleccion[] | null;
    cantidad: number;
    estado: 'enviado' | 'preparando' | 'listo' | 'entregado' | 'anulado';
}

interface Pedido {
    id: number;
    mesa_id: number | null;
    estado: 'abierto' | 'por_cobrar';
    personas: number;
    ninos: number;
    total: string;
    rondas: number;
    created_at: string;
    user?: { name: string };
    items?: Item[] | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    areas: Area[];
    pedidos: Pedido[];
    pedidos_qr: PedidoQr[];
}

type Filtro = EstadoMesa | 'todas';

const ESTILOS: Record<EstadoMesa, { label: string; tarjeta: string; silla: string; badge: string; punto: string }> = {
    libre: {
        label: 'Libre',
        tarjeta: 'bg-white border-emerald-300 hover:border-emerald-500',
        silla: 'bg-emerald-200/80 border-emerald-300',
        badge: 'bg-emerald-50 text-emerald-700 border-emerald-200',
        punto: 'bg-emerald-500',
    },
    ocupada: {
        label: 'Ocupada',
        tarjeta: 'bg-rose-50/75 border-rose-300 hover:border-rose-500',
        silla: 'bg-rose-300/90 border-rose-400',
        badge: 'bg-rose-100 text-rose-700 border-rose-200',
        punto: 'bg-rose-500',
    },
    reservada: {
        label: 'Reservada',
        tarjeta: 'bg-amber-50/75 border-amber-300 hover:border-amber-500',
        silla: 'bg-amber-200/90 border-amber-300',
        badge: 'bg-amber-100 text-amber-800 border-amber-200',
        punto: 'bg-amber-500',
    },
    por_cobrar: {
        label: 'Por cobrar',
        tarjeta: 'bg-sky-50/85 border-sky-300 hover:border-sky-500',
        silla: 'bg-sky-300/90 border-sky-400',
        badge: 'bg-sky-100 text-sky-700 border-sky-200',
        punto: 'bg-sky-500',
    },
};

const ESTADOS_ITEM: Record<Item['estado'], { label: string; clase: string }> = {
    enviado: { label: 'En cocina', clase: 'bg-slate-100 text-slate-600' },
    preparando: { label: 'Preparando', clase: 'bg-amber-50 text-amber-700' },
    listo: { label: 'Listo', clase: 'bg-sky-50 text-sky-700' },
    entregado: { label: 'Entregado', clase: 'bg-emerald-50 text-emerald-700' },
    anulado: { label: 'Anulado', clase: 'bg-slate-100 text-slate-500 line-through' },
};

// Cuadrícula de plano arquitectónico, de fondo del salón.
const PLANO: CSSProperties = {
    backgroundColor: '#f8fafc',
    backgroundImage:
        'radial-gradient(#cbd5e1 1px, transparent 1px), linear-gradient(to right, rgb(226 232 240 / 0.55) 1px, transparent 1px), linear-gradient(to bottom, rgb(226 232 240 / 0.55) 1px, transparent 1px)',
    backgroundSize: '24px 24px, 96px 96px, 96px 96px',
};

const soles = (n: string | number) => `S/ ${Number(n).toFixed(2)}`;

function transcurrido(desde: string) {
    const minutos = Math.max(0, Math.floor((Date.now() - new Date(desde).getTime()) / 60000));
    if (minutos < 60) return `${minutos} min`;
    return `${Math.floor(minutos / 60)}h ${minutos % 60}m`;
}

/** Cuántas sillas van arriba, abajo y a cada costado de la mesa; la rectangular las lleva en sus lados largos. */
function sillas(capacidad: number, forma: Mesa['forma']) {
    const n = Math.min(capacidad, 12);
    const costado = forma === 'rectangular' ? (n >= 12 ? 2 : n >= 6 ? 1 : 0) : n >= 10 ? 2 : n >= 4 ? 1 : 0;
    const resto = n - costado * 2;
    return { arriba: Math.ceil(resto / 2), abajo: Math.floor(resto / 2), costado };
}

// En el salón las mesas van en el orden del plano: de arriba abajo y de izquierda a derecha.
const ordenPlano = (a: Mesa, b: Mesa) =>
    Math.round(a.posicion_y / 100) - Math.round(b.posicion_y / 100) || a.posicion_x - b.posicion_x;

export default function Index({ sucursal, areas, pedidos, pedidos_qr }: Props) {
    const puede = usePermisos();
    const { auth } = usePage<{ auth: { user: { name: string } } }>().props;
    const [areaId, setAreaId] = useState<number | null>(areas[0]?.id ?? null);
    const [filtro, setFiltro] = useState<Filtro>('todas');
    const [elegidaId, setElegidaId] = useState<number | null>(null);
    const [enviando, setEnviando] = useState(false);
    // Mientras se juntan mesas: las que se van eligiendo para unir a la principal.
    const [juntando, setJuntando] = useState<number[] | null>(null);
    const inspector = useRef<HTMLElement>(null);

    // Otros meseros abren y cierran mesas: el salón se actualiza solo.
    useRespaldo(10000, { only: ['areas', 'pedidos', 'pedidos_qr'] });

    const area = areas.find((a) => a.id === areaId) ?? areas[0] ?? null;
    const mesas = [...(area?.mesas ?? [])].sort(ordenPlano);
    const visibles = filtro === 'todas' ? mesas : mesas.filter((m) => m.estado === filtro);
    const pedidoDe = new Map(pedidos.filter((p) => p.mesa_id).map((p) => [p.mesa_id as number, p]));
    // Una mesa unida a otra se atiende desde la principal del grupo.
    const principalDe = (m: Mesa) => (m.unida_a ? (mesas.find((x) => x.id === m.unida_a) ?? m) : m);
    const unidasA = (m: Mesa) => mesas.filter((x) => x.unida_a === m.id);
    const tocada = mesas.find((m) => m.id === elegidaId) ?? mesas[0] ?? null;
    const elegida = tocada ? principalDe(tocada) : null;
    const grupo = elegida ? unidasA(elegida) : [];
    const sePuedeJuntar = (m: Mesa) =>
        m.id !== elegida?.id && m.estado === 'libre' && m.unida_a === null && unidasA(m).length === 0;

    // Al cambiar de área se elige su primera mesa.
    useEffect(() => {
        setElegidaId(null);
        setFiltro('todas');
        setJuntando(null);
    }, [areaId]);

    function elegir(mesa: Mesa) {
        if (juntando) {
            if (sePuedeJuntar(mesa)) {
                setJuntando(
                    juntando.includes(mesa.id) ? juntando.filter((id) => id !== mesa.id) : [...juntando, mesa.id],
                );
            }
            return;
        }
        setElegidaId(mesa.id);
        // En pantallas angostas el inspector va debajo del plano.
        if (window.matchMedia('(max-width: 1023px)').matches) {
            inspector.current?.scrollIntoView({ behavior: 'smooth', block: 'start' });
        }
    }

    function abrir(mesa: Mesa, personas: number, ninos: number) {
        router.post(
            `/mesas/${mesa.id}/pedidos`,
            { personas, ninos },
            { onStart: () => setEnviando(true), onFinish: () => setEnviando(false) },
        );
    }

    function pedirCuenta(pedido: Pedido) {
        router.post(
            `/pedidos/${pedido.id}/cuenta`,
            {},
            { preserveScroll: true, onStart: () => setEnviando(true), onFinish: () => setEnviando(false) },
        );
    }

    function juntar() {
        if (!elegida || !juntando?.length) return;
        router.post(
            `/mesas/${elegida.id}/juntas`,
            { mesas: juntando },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: () => setJuntando(null),
            },
        );
    }

    function separar(mesa: Mesa) {
        router.delete(`/mesas/${mesa.id}/juntas`, {
            preserveScroll: true,
            onStart: () => setEnviando(true),
            onFinish: () => setEnviando(false),
        });
    }

    const cuenta = (estado: EstadoMesa) => mesas.filter((m) => m.estado === estado).length;

    return (
        <AppLayout title="Salón">
            <Head title="Salón" />

            <div className="-mx-4 -mt-3 sm:-mx-6">
                {/* Barra operativa: sede, áreas y filtros de estado */}
                <header className="flex flex-wrap items-center justify-between gap-3 border-b border-slate-200/90 bg-white px-4 py-3 sm:px-6">
                    <div className="flex flex-wrap items-center gap-3 sm:gap-5">
                        <div className="flex items-center gap-3">
                            <div className="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-slate-950 shadow-sm">
                                <LayoutGrid className="h-4 w-4 text-rose-400" />
                            </div>
                            <div>
                                <h1 className="text-sm font-extrabold tracking-tight text-slate-900 sm:text-base">
                                    Salón · {sucursal.nombre}
                                </h1>
                                <p className="text-xs text-slate-500">Atiende: {auth.user.name}</p>
                            </div>
                        </div>

                        {areas.length > 0 && (
                            <>
                                <div className="hidden h-7 w-px bg-slate-200 md:block" />
                                <nav className="flex flex-wrap items-center rounded-xl border border-slate-200/80 bg-slate-100 p-1">
                                    {areas.map((a) => {
                                        const activa = a.id === area?.id;
                                        const total = a.mesas?.length ?? 0;
                                        const atendidas = (a.mesas ?? []).filter((m) => pedidoDe.has(m.id)).length;
                                        return (
                                            <button
                                                key={a.id}
                                                type="button"
                                                onClick={() => setAreaId(a.id)}
                                                className={cn(
                                                    'flex cursor-pointer items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs transition',
                                                    activa
                                                        ? 'bg-white font-bold text-slate-900 shadow-sm'
                                                        : 'font-medium text-slate-600 hover:text-slate-900',
                                                )}
                                            >
                                                {a.nombre}
                                                <span
                                                    className={cn(
                                                        'rounded-md px-1.5 text-[10px] font-bold',
                                                        activa
                                                            ? 'bg-rose-500 text-white'
                                                            : 'bg-slate-200 text-slate-700',
                                                    )}
                                                >
                                                    {atendidas}/{total}
                                                </span>
                                            </button>
                                        );
                                    })}
                                </nav>
                            </>
                        )}
                    </div>

                    <div className="flex flex-wrap items-center gap-3">
                        <PedidosQrPorConfirmar pedidos={pedidos_qr} puedeAtender={puede('pedido.create')} />
                        {areas.length > 0 && (
                            <div className="flex flex-wrap items-center gap-2">
                                <Pildora activa={filtro === 'todas'} onClick={() => setFiltro('todas')}>
                                    Todas ({mesas.length})
                                </Pildora>
                                {(Object.keys(ESTILOS) as EstadoMesa[]).map((estado) => (
                                    <Pildora key={estado} activa={filtro === estado} onClick={() => setFiltro(estado)}>
                                        <span className={cn('h-2 w-2 rounded-full', ESTILOS[estado].punto)} />
                                        {ESTILOS[estado].label}: <strong>{cuenta(estado)}</strong>
                                    </Pildora>
                                ))}
                            </div>
                        )}
                        <CuentaEnCabecera />
                    </div>
                </header>

                {areas.length === 0 ? (
                    <div className="m-6 rounded-2xl border border-dashed border-slate-300 bg-white p-10 text-center text-sm text-slate-500">
                        Esta sucursal aún no tiene áreas con mesas. Créalas en Configuración › Áreas y mesas.
                    </div>
                ) : (
                    <div className="flex flex-col lg:min-h-[calc(100vh-7.5rem)] lg:flex-row">
                        {/* Plano del salón */}
                        <section style={PLANO} className="relative flex-1 p-5 sm:p-8">
                            <div className="mx-auto flex min-h-[480px] max-w-5xl flex-col">
                                {visibles.length === 0 ? (
                                    <div className="my-auto space-y-2 py-16 text-center">
                                        <div className="mx-auto flex h-12 w-12 items-center justify-center rounded-2xl border border-slate-200 bg-white text-slate-400">
                                            <SearchX className="h-5 w-5" />
                                        </div>
                                        <p className="text-sm font-semibold text-slate-700">
                                            {mesas.length === 0
                                                ? `${area?.nombre} aún no tiene mesas`
                                                : `No hay mesas con este estado en ${area?.nombre}`}
                                        </p>
                                        {mesas.length > 0 && (
                                            <button
                                                type="button"
                                                onClick={() => setFiltro('todas')}
                                                className="cursor-pointer text-xs font-semibold text-primary-600 hover:underline"
                                            >
                                                Ver todas las mesas
                                            </button>
                                        )}
                                    </div>
                                ) : (
                                    <>
                                        {juntando && elegida && (
                                            <div className="sticky top-14 z-10 mx-auto flex flex-wrap items-center gap-3 rounded-xl bg-primary-600 px-4 py-2 text-xs font-medium text-white shadow-md">
                                                <Link2 className="h-4 w-4" />
                                                <span>
                                                    Toca las mesas libres que quieres juntar a la Mesa {elegida.numero}
                                                    {juntando.length > 0 && ` (${juntando.length} elegidas)`}
                                                </span>
                                                <button
                                                    type="button"
                                                    disabled={juntando.length === 0 || enviando}
                                                    onClick={juntar}
                                                    className="flex cursor-pointer items-center gap-1 rounded-lg bg-white px-2.5 py-1 font-semibold text-primary-700 disabled:cursor-not-allowed disabled:opacity-60"
                                                >
                                                    <Check className="h-3.5 w-3.5" /> Juntar
                                                </button>
                                                <button
                                                    type="button"
                                                    onClick={() => setJuntando(null)}
                                                    className="cursor-pointer rounded-lg px-2 py-1 font-semibold hover:bg-white/15"
                                                >
                                                    Cancelar
                                                </button>
                                            </div>
                                        )}
                                        <div className="my-auto grid grid-cols-1 gap-8 px-2 py-6 sm:grid-cols-2 sm:gap-10 xl:grid-cols-3">
                                            {visibles.map((m) => {
                                                const principal = principalDe(m);
                                                return (
                                                    <MesaSalon
                                                        key={m.id}
                                                        mesa={m}
                                                        pedido={pedidoDe.get(principal.id)}
                                                        unidaA={principal.id !== m.id ? principal.numero : undefined}
                                                        juntas={unidasA(m).map((x) => x.numero)}
                                                        elegida={!juntando && principal.id === elegida?.id}
                                                        juntando={
                                                            juntando
                                                                ? juntando.includes(m.id)
                                                                    ? 'elegida'
                                                                    : sePuedeJuntar(m)
                                                                      ? 'disponible'
                                                                      : 'bloqueada'
                                                                : undefined
                                                        }
                                                        onClick={() => elegir(m)}
                                                    />
                                                );
                                            })}
                                        </div>
                                    </>
                                )}

                                <div className="flex flex-wrap items-center justify-end gap-4 pt-4">
                                    <div className="flex items-center gap-3 rounded-xl border border-slate-200 bg-white/95 px-3.5 py-2 text-xs text-slate-600 shadow-sm backdrop-blur">
                                        {puede('mesa.edit') && (
                                            <>
                                                <button
                                                    type="button"
                                                    onClick={() => router.visit(`/sucursales/${sucursal.id}/mesas`)}
                                                    className="flex cursor-pointer items-center gap-1.5 font-semibold transition hover:text-slate-950"
                                                >
                                                    <Settings2 className="h-3.5 w-3.5 text-primary-600" />
                                                    Ordenar mesas
                                                </button>
                                                <span className="h-4 w-px bg-slate-200" />
                                            </>
                                        )}
                                        <span className="flex items-center gap-1.5 text-slate-400">
                                            <span className="h-2 w-2 animate-pulse rounded-full bg-emerald-500" />
                                            Sync en vivo
                                        </span>
                                    </div>
                                </div>
                            </div>
                        </section>

                        {/* Inspector de la mesa elegida */}
                        <aside
                            ref={inspector}
                            className="z-10 flex w-full shrink-0 flex-col border-t border-slate-200 bg-white shadow-xl lg:sticky lg:top-11 lg:max-h-[calc(100vh-2.75rem)] lg:w-[380px] lg:self-start lg:overflow-y-auto lg:border-l lg:border-t-0"
                        >
                            {elegida ? (
                                <Inspector
                                    key={elegida.id}
                                    mesa={elegida}
                                    unidas={grupo}
                                    area={area?.nombre ?? ''}
                                    pedido={pedidoDe.get(elegida.id)}
                                    puedeAbrir={puede('pedido.create')}
                                    puedeCuenta={puede('pedido.cuenta')}
                                    puedeCobrar={puede('pedido.cobrar')}
                                    onCobrar={(p) => router.visit(`/sucursales/${sucursal.id}/caja?cobrar=${p.id}`)}
                                    puedeJuntar={puede('mesa.estado') && mesas.some(sePuedeJuntar)}
                                    enviando={enviando}
                                    onAbrir={(personas, ninos) => abrir(elegida, personas, ninos)}
                                    onCuenta={pedirCuenta}
                                    onJuntar={() => setJuntando([])}
                                    onSeparar={separar}
                                />
                            ) : (
                                <p className="p-8 text-center text-sm text-slate-500">
                                    Toca una mesa para ver su detalle.
                                </p>
                            )}
                        </aside>
                    </div>
                )}
            </div>
        </AppLayout>
    );
}

function Pildora({ activa, onClick, children }: { activa: boolean; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            onClick={onClick}
            className={cn(
                'flex cursor-pointer items-center gap-1.5 rounded-full px-3 py-1.5 text-xs transition',
                activa
                    ? 'bg-slate-900 font-semibold text-white'
                    : 'border border-slate-200 bg-white font-medium text-slate-700 hover:bg-slate-50',
            )}
        >
            {children}
        </button>
    );
}

function MesaSalon({
    mesa,
    pedido,
    unidaA,
    juntas,
    elegida,
    juntando,
    onClick,
}: {
    mesa: Mesa;
    pedido?: Pedido;
    /** Número de la mesa principal, si esta está unida a otra. */
    unidaA?: string;
    /** Números de las mesas unidas a esta. */
    juntas: string[];
    elegida: boolean;
    /** Al juntar mesas: si esta ya se eligió, se puede elegir o no. */
    juntando?: 'elegida' | 'disponible' | 'bloqueada';
    onClick: () => void;
}) {
    const estilo = ESTILOS[mesa.estado] ?? ESTILOS.libre;
    const listos = (pedido?.items ?? []).filter((i) => i.estado === 'listo').reduce((s, i) => s + i.cantidad, 0);
    const { arriba, abajo, costado } = sillas(mesa.capacidad, mesa.forma);
    // Más personas que sillas: van sillas extra (en punteado) bajo la mesa.
    const extras =
        pedido && !unidaA && juntas.length === 0 ? Math.min(4, Math.max(0, pedido.personas - mesa.capacidad)) : 0;
    const silla = cn('border transition-transform', estilo.silla);
    const fila = (n: number, clase: string) => (
        <div className="flex h-2.5 gap-5">
            {Array.from({ length: n }, (_, i) => (
                <span key={i} className={cn(silla, 'h-2.5 w-8', clase)} />
            ))}
        </div>
    );
    const columna = (clase: string) =>
        costado > 0 && (
            <div className="flex flex-col gap-3">
                {Array.from({ length: costado }, (_, i) => (
                    <span key={i} className={cn(silla, 'h-8 w-2.5', clase)} />
                ))}
            </div>
        );

    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={elegida}
            className={cn(
                'group flex cursor-pointer flex-col items-center justify-center gap-1.5 rounded-3xl transition-all duration-200',
                elegida && 'scale-[1.02]',
                juntando === 'bloqueada' && 'cursor-not-allowed opacity-40',
            )}
        >
            {fila(arriba, 'rounded-t-md group-hover:-translate-y-0.5')}
            <div className="flex items-center gap-1.5">
                {columna('rounded-l-md group-hover:-translate-x-0.5')}
                <div
                    className={cn(
                        'relative flex h-32 flex-col justify-between border-2 p-3.5 text-left shadow-sm transition-all',
                        mesa.forma === 'redonda' ? 'rounded-[2.5rem] px-5' : 'rounded-2xl',
                        mesa.forma === 'rectangular'
                            ? 'w-64'
                            : mesa.forma === 'redonda' || arriba > 2
                              ? 'w-52'
                              : 'w-44',
                        estilo.tarjeta,
                        elegida && 'ring-4 ring-slate-900/15',
                        juntando === 'disponible' && 'border-dashed ring-4 ring-primary-600/20',
                        juntando === 'elegida' && 'ring-4 ring-primary-600',
                    )}
                >
                    {listos > 0 && (
                        <span
                            title={`${listos} ${listos === 1 ? 'plato listo' : 'platos listos'} en cocina`}
                            className="absolute -top-2.5 -left-2.5 flex animate-bounce items-center gap-1 rounded-full bg-emerald-600 px-2 py-0.5 text-[11px] font-bold text-white shadow"
                        >
                            <BellRing className="h-3 w-3" />
                            {listos}
                        </span>
                    )}
                    {juntando === 'elegida' && (
                        <span className="absolute -right-2 -top-2 flex h-6 w-6 items-center justify-center rounded-full bg-primary-600 text-white shadow">
                            <Check className="h-3.5 w-3.5" />
                        </span>
                    )}
                    <div className="flex items-center justify-between gap-1">
                        <span className="truncate text-sm font-extrabold text-slate-900">Mesa {mesa.numero}</span>
                        <span
                            className={cn(
                                'inline-flex shrink-0 items-center gap-1 rounded-full border px-2 py-0.5 text-[10px] font-bold',
                                estilo.badge,
                            )}
                        >
                            <span className={cn('h-1.5 w-1.5 rounded-full', estilo.punto)} />
                            {estilo.label}
                        </span>
                    </div>

                    <div className="my-auto text-center">
                        {unidaA ? (
                            <>
                                <div className="flex items-center justify-center gap-1 text-xs font-bold text-slate-700">
                                    <Link2 className="h-3.5 w-3.5" /> Junta a Mesa {unidaA}
                                </div>
                                <div className="text-[11px] text-slate-400">Se atiende desde la principal</div>
                            </>
                        ) : pedido ? (
                            <>
                                <div className="text-lg font-extrabold tracking-tight text-slate-900">
                                    {soles(pedido.total)}
                                </div>
                                <div className="truncate text-[11px] font-medium text-slate-500">
                                    {pedido.user?.name} · {transcurrido(pedido.created_at)}
                                </div>
                            </>
                        ) : mesa.estado === 'reservada' ? (
                            <>
                                <div className="text-xs font-bold text-amber-800">Reservada</div>
                                <div className="text-[11px] text-amber-700/85">Toca para sentar clientes</div>
                            </>
                        ) : mesa.estado !== 'libre' ? (
                            <>
                                <div className="text-xs font-semibold text-slate-700">Sin pedido</div>
                                <div className="text-[11px] text-slate-400">Toca para abrir</div>
                            </>
                        ) : (
                            <>
                                <div className="text-xs font-semibold text-emerald-700">Disponible</div>
                                <div className="text-[11px] text-slate-400">Toca para abrir</div>
                            </>
                        )}
                    </div>

                    <div className="flex items-center justify-between border-t border-slate-200/60 pt-1 text-[11px] text-slate-500">
                        <span className="flex items-center gap-1 font-medium">
                            <Users className="h-3 w-3" />{' '}
                            {unidaA ? mesa.capacidad : `${pedido?.personas ?? 0}/${mesa.capacidad}`}
                            {!unidaA && pedido && pedido.ninos > 0 && (
                                <span className="ml-1 flex items-center gap-0.5 text-amber-700">
                                    <Baby className="h-3 w-3" /> {pedido.ninos}
                                </span>
                            )}
                        </span>
                        {juntas.length > 0 ? (
                            <span className="flex items-center gap-1 text-[10px] font-semibold uppercase tracking-wider text-slate-500">
                                <Link2 className="h-3 w-3" /> + {juntas.join(', ')}
                            </span>
                        ) : (
                            !unidaA &&
                            pedido &&
                            pedido.rondas > 0 && (
                                <span className="text-[10px] font-semibold uppercase tracking-wider text-slate-400">
                                    {pedido.rondas} {pedido.rondas === 1 ? 'ronda' : 'rondas'}
                                </span>
                            )
                        )}
                    </div>
                </div>
                {columna('rounded-r-md group-hover:translate-x-0.5')}
            </div>
            {fila(abajo, 'rounded-b-md group-hover:translate-y-0.5')}
            {extras > 0 && (
                <div className="flex h-2.5 gap-2" title="Sillas extra">
                    {Array.from({ length: extras }, (_, i) => (
                        <span
                            key={i}
                            className="h-2.5 w-6 rounded-b-md border border-dashed border-amber-400 bg-amber-100"
                        />
                    ))}
                </div>
            )}
        </button>
    );
}

function Inspector({
    mesa,
    unidas,
    area,
    pedido,
    puedeAbrir,
    puedeCuenta,
    puedeCobrar,
    puedeJuntar,
    enviando,
    onAbrir,
    onCuenta,
    onCobrar,
    onJuntar,
    onSeparar,
}: {
    mesa: Mesa;
    /** Las mesas juntas a esta, que es la principal del grupo. */
    unidas: Mesa[];
    area: string;
    pedido?: Pedido;
    puedeAbrir: boolean;
    puedeCuenta: boolean;
    puedeCobrar: boolean;
    puedeJuntar: boolean;
    enviando: boolean;
    onAbrir: (personas: number, ninos: number) => void;
    onCuenta: (pedido: Pedido) => void;
    onCobrar: (pedido: Pedido) => void;
    onJuntar: () => void;
    onSeparar: (mesa: Mesa) => void;
}) {
    const estilo = ESTILOS[mesa.estado] ?? ESTILOS.libre;
    const items = (pedido?.items ?? []).filter((i) => i.estado !== 'anulado');
    const platos = items.reduce((n, i) => n + i.cantidad, 0);
    const capacidad = unidas.reduce((n, m) => n + m.capacidad, mesa.capacidad);
    const [adultos, setAdultos] = useState(Math.min(2, capacidad));
    const [ninos, setNinos] = useState(0);
    const sentados = adultos + ninos;

    return (
        <>
            <div className="border-b border-slate-200 bg-slate-50/80 p-5">
                <div className="mb-1.5 flex items-center justify-between">
                    <span className="text-[11px] font-bold uppercase tracking-wider text-slate-400">{area}</span>
                    <span
                        className={cn(
                            'inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-bold',
                            estilo.badge,
                        )}
                    >
                        <span className={cn('h-1.5 w-1.5 rounded-full', estilo.punto)} /> {estilo.label}
                    </span>
                </div>
                <div className="flex items-baseline justify-between">
                    <h2 className="text-2xl font-extrabold text-slate-900">
                        Mesa {[mesa, ...unidas].map((m) => m.numero).join(' + ')}
                    </h2>
                    <span className="flex shrink-0 items-center gap-1 text-xs font-medium text-slate-500">
                        <Users className="h-3.5 w-3.5" /> Cap. {capacidad} pers.
                    </span>
                </div>

                {(unidas.length > 0 || (puedeJuntar && mesa.estado !== 'por_cobrar')) && (
                    <div className="mt-3 flex flex-wrap items-center gap-1.5">
                        {unidas.map((m) => (
                            <span
                                key={m.id}
                                className="inline-flex items-center gap-1 rounded-full border border-slate-200 bg-white py-0.5 pl-2 pr-0.5 text-xs font-semibold text-slate-700"
                            >
                                <Link2 className="h-3 w-3 text-slate-400" /> Mesa {m.numero}
                                {puedeJuntar !== undefined && (
                                    <button
                                        type="button"
                                        disabled={enviando}
                                        onClick={() => onSeparar(m)}
                                        aria-label={`Separar mesa ${m.numero}`}
                                        title="Separar"
                                        className="flex h-5 w-5 cursor-pointer items-center justify-center rounded-full text-slate-400 hover:bg-rose-50 hover:text-rose-600"
                                    >
                                        <X className="h-3 w-3" />
                                    </button>
                                )}
                            </span>
                        ))}
                        {puedeJuntar && mesa.estado !== 'por_cobrar' && (
                            <button
                                type="button"
                                onClick={onJuntar}
                                className="inline-flex cursor-pointer items-center gap-1 rounded-full border border-dashed border-primary-600/50 px-2.5 py-0.5 text-xs font-semibold text-primary-700 hover:bg-primary-600/10"
                            >
                                <Link2 className="h-3 w-3" /> Juntar mesas
                            </button>
                        )}
                        {unidas.length > 1 && (
                            <button
                                type="button"
                                disabled={enviando}
                                onClick={() => onSeparar(mesa)}
                                className="cursor-pointer px-1 text-xs font-semibold text-slate-500 hover:text-rose-600"
                            >
                                Separar todas
                            </button>
                        )}
                    </div>
                )}
            </div>

            <div className="flex flex-1 flex-col justify-between p-5">
                {pedido ? (
                    <>
                        <div className="space-y-4">
                            <div className="flex items-center justify-between rounded-xl border border-slate-200/80 bg-slate-50 px-3 py-2 text-xs">
                                <span className="text-slate-500">
                                    Mozo: <strong className="text-slate-800">{pedido.user?.name}</strong>
                                </span>
                                <span className="flex items-center gap-1 text-slate-500">
                                    <Clock className="h-3.5 w-3.5 text-slate-400" />
                                    <strong className="text-slate-800">{transcurrido(pedido.created_at)}</strong>
                                </span>
                            </div>

                            <div className="space-y-2">
                                <div className="flex items-center justify-between">
                                    <span className="text-xs font-bold text-slate-700">
                                        Comanda actual ({platos} {platos === 1 ? 'plato' : 'platos'})
                                    </span>
                                    <span className="text-[11px] text-slate-400">{pedido.personas} pers.</span>
                                </div>

                                {items.length === 0 ? (
                                    <p className="rounded-xl border border-dashed border-slate-200 p-4 text-center text-xs text-slate-500">
                                        Aún no se envió ningún plato a cocina.
                                    </p>
                                ) : (
                                    <div className="max-h-[260px] divide-y divide-slate-100 overflow-hidden overflow-y-auto rounded-xl border border-slate-200">
                                        {items.map((item) => (
                                            <div
                                                key={item.id}
                                                className="flex items-center justify-between gap-2 bg-white p-3"
                                            >
                                                <div className="min-w-0">
                                                    <div className="truncate text-xs font-bold text-slate-800">
                                                        <span className="text-rose-600">{item.cantidad}x</span>{' '}
                                                        {item.nombre}
                                                    </div>
                                                    {item.opciones && item.opciones.length > 0 && (
                                                        <div className="truncate text-[11px] text-slate-500">
                                                            {detalleElecciones(item.opciones)}
                                                        </div>
                                                    )}
                                                    <span
                                                        className={cn(
                                                            'mt-0.5 inline-block rounded px-1.5 text-[10px] font-semibold',
                                                            ESTADOS_ITEM[item.estado].clase,
                                                        )}
                                                    >
                                                        {ESTADOS_ITEM[item.estado].label}
                                                    </span>
                                                </div>
                                                <div className="shrink-0 text-xs font-bold text-slate-900">
                                                    {soles(Number(item.precio) * item.cantidad)}
                                                </div>
                                            </div>
                                        ))}
                                    </div>
                                )}
                            </div>
                        </div>

                        <div className="mt-5 space-y-3 border-t border-slate-200 pt-4">
                            <div className="flex items-center justify-between">
                                <span className="text-xs font-medium text-slate-500">Total acumulado</span>
                                <span className="text-xl font-extrabold text-slate-900">{soles(pedido.total)}</span>
                            </div>

                            {pedido.estado === 'por_cobrar' ? (
                                puedeCobrar ? (
                                    <button
                                        type="button"
                                        onClick={() => onCobrar(pedido)}
                                        className="flex w-full cursor-pointer items-center justify-center gap-1.5 rounded-xl bg-slate-900 px-3 py-2.5 text-xs font-semibold text-white transition hover:bg-slate-800"
                                    >
                                        <Wallet className="h-3.5 w-3.5" />
                                        Cobrar en caja
                                    </button>
                                ) : (
                                    <p className="rounded-xl border border-sky-200 bg-sky-50 px-3 py-2.5 text-center text-xs font-semibold text-sky-700">
                                        Cuenta pedida: esperando el cobro en caja.
                                    </p>
                                )
                            ) : (
                                <div className="grid grid-cols-2 gap-2">
                                    {puedeCuenta && (
                                        <button
                                            type="button"
                                            disabled={enviando || items.length === 0}
                                            onClick={() => onCuenta(pedido)}
                                            className="flex cursor-pointer items-center justify-center gap-1.5 rounded-xl border border-sky-200 bg-sky-50 px-3 py-2.5 text-xs font-semibold text-sky-700 transition hover:bg-sky-100 disabled:cursor-not-allowed disabled:opacity-50"
                                        >
                                            <Receipt className="h-3.5 w-3.5" />
                                            Pedir cuenta
                                        </button>
                                    )}
                                    <button
                                        type="button"
                                        onClick={() => router.visit(`/pedidos/${pedido.id}`)}
                                        className={cn(
                                            'flex cursor-pointer items-center justify-center gap-1.5 rounded-xl bg-slate-900 px-3 py-2.5 text-xs font-semibold text-white shadow-sm transition hover:bg-slate-800',
                                            !puedeCuenta && 'col-span-2',
                                        )}
                                    >
                                        <UtensilsCrossed className="h-3.5 w-3.5" />
                                        Agregar platos
                                    </button>
                                </div>
                            )}
                        </div>
                    </>
                ) : puedeAbrir ? (
                    <>
                        <div className="my-auto space-y-5 py-4 text-center">
                            <div
                                className={cn(
                                    'mx-auto flex h-14 w-14 items-center justify-center rounded-2xl border',
                                    mesa.estado === 'reservada'
                                        ? 'border-amber-200 bg-amber-50 text-amber-600'
                                        : 'border-emerald-200 bg-emerald-50 text-emerald-600',
                                )}
                            >
                                {mesa.estado === 'reservada' ? (
                                    <UserCheck className="h-6 w-6" />
                                ) : (
                                    <UtensilsCrossed className="h-6 w-6" />
                                )}
                            </div>
                            <div>
                                <h3 className="text-base font-bold text-slate-900">
                                    {mesa.estado === 'reservada' ? 'Mesa reservada' : 'Mesa lista para atender'}
                                </h3>
                                <p className="mx-auto mt-1 max-w-[250px] text-xs text-slate-500">
                                    ¿Quiénes se sientan? Si son más que las sillas, agrega sillas extra.
                                </p>
                            </div>
                            <div className="space-y-2 text-left">
                                <p className="flex items-center gap-1.5 text-xs font-semibold text-slate-600">
                                    <User className="h-3.5 w-3.5 text-primary-600" /> Adultos
                                </p>
                                <div className="flex flex-wrap gap-2">
                                    {Array.from({ length: Math.min(capacidad, 20) }, (_, i) => i + 1).map((n) => (
                                        <button
                                            key={n}
                                            type="button"
                                            onClick={() => setAdultos(n)}
                                            className={cn(
                                                'h-10 w-10 cursor-pointer rounded-xl border text-sm font-bold shadow-sm transition',
                                                adultos === n
                                                    ? 'border-slate-900 bg-slate-900 text-white'
                                                    : 'border-slate-200 bg-white hover:border-slate-400',
                                            )}
                                        >
                                            {n}
                                        </button>
                                    ))}
                                    {adultos > capacidad && (
                                        <span className="flex h-10 items-center rounded-xl bg-slate-900 px-3 text-sm font-bold text-white">
                                            {adultos}
                                        </span>
                                    )}
                                    <button
                                        type="button"
                                        onClick={() => setAdultos(adultos + 1)}
                                        title="Silla extra"
                                        className="flex h-10 cursor-pointer items-center gap-1 rounded-xl border border-dashed border-slate-300 px-2.5 text-xs font-semibold text-slate-600 hover:border-slate-500"
                                    >
                                        <Plus className="h-3.5 w-3.5" /> Silla
                                    </button>
                                </div>
                                <Contador
                                    etiqueta="Niños"
                                    icono={<Baby className="h-4 w-4 text-amber-600" />}
                                    valor={ninos}
                                    maximo={20}
                                    onCambiar={setNinos}
                                />
                                <p className="text-center text-xs text-slate-500">
                                    {sentados} {sentados === 1 ? 'persona' : 'personas'}
                                    {sentados > capacidad && (
                                        <strong className="text-amber-700">
                                            {' '}
                                            · +{sentados - capacidad}{' '}
                                            {sentados - capacidad === 1 ? 'silla extra' : 'sillas extra'}
                                        </strong>
                                    )}
                                </p>
                            </div>
                        </div>
                        <button
                            type="button"
                            disabled={enviando || sentados === 0}
                            onClick={() => onAbrir(sentados, ninos)}
                            className="flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl bg-slate-900 py-3 text-sm font-semibold text-white shadow-sm transition hover:bg-slate-800 disabled:opacity-50"
                        >
                            <PlusCircle className="h-4 w-4" />
                            {mesa.estado === 'reservada'
                                ? `Sentar clientes y abrir mesa (${sentados} pers.)`
                                : `Abrir Mesa ${mesa.numero} (${sentados} pers.)`}
                        </button>
                    </>
                ) : (
                    <p className="my-auto py-10 text-center text-sm text-slate-500">Mesa sin pedido en curso.</p>
                )}
            </div>
        </>
    );
}

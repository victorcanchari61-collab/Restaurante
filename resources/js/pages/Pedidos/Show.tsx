import { Head, Link, router } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import {
    ArrowLeft,
    Baby,
    BellRing,
    Check,
    MapPin,
    Minus,
    NotebookPen,
    Phone,
    Plus,
    Search,
    Send,
    Trash2,
    User,
    Users,
    UtensilsCrossed,
} from 'lucide-react';
import { useEffect, useState } from 'react';
import Contador from '@/components/Contador';
import ElegirOpciones from '@/components/ElegirOpciones';
import { CuentaEnCabecera } from '@/components/PageHeader';
import { Alert, Badge, Button, Input, Modal } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { COMPARTIDO, nombreComensal } from '@/lib/comensales';
import { usePermisos } from '@/lib/permisos';
import {
    claveElegido,
    detalleElecciones,
    elegibleDe,
    eleccionesDe,
    elegidoInicial,
    faltaPorElegir,
    precioConExtras,
    tieneOpciones,
    type Eleccion,
    type Elegido,
    type PlatoElegible,
    type ProductoConOpciones,
} from '@/lib/modificadores';
import { nombrePedido, type TipoPedido } from '@/lib/pedidos';

interface Producto extends ProductoConOpciones {
    descripcion: string | null;
    estacion_id: number | null;
}

interface Categoria {
    id: number;
    nombre: string;
    productos: Producto[];
}

interface Item {
    id: number;
    nombre: string;
    precio: string;
    opciones: Eleccion[] | null;
    /** La promoción (happy hour) que le toca y lo que rebaja del subtotal. */
    promocion: string | null;
    promocion_descuento: string;
    cantidad: number;
    nota: string | null;
    comensal: number | null;
    ronda: number;
    estado: 'enviado' | 'preparando' | 'listo' | 'entregado' | 'anulado';
}

interface Pedido {
    id: number;
    sucursal_id: number;
    estado: 'abierto' | 'por_cobrar' | 'pagado' | 'anulado';
    personas: number;
    ninos: number;
    total: string;
    rondas: number;
    tipo: TipoPedido;
    cliente_nombre: string | null;
    telefono: string | null;
    direccion: string | null;
    envio: string;
    mesa?: { numero: string; capacidad: number } | null;
    user?: { name: string };
    items: Item[] | null;
}

interface Linea {
    producto_id: number;
    nombre: string;
    precio: number;
    cantidad: number;
    nota: string;
    /** Para quién es: 1..personas; null es para la mesa o para compartir. */
    comensal: number | null;
    /** Lo elegido de sus modificadores o del combo; el precio ya suma los extras. */
    elegido: Elegido;
    elecciones: Eleccion[];
}

const soles = (n: number) => `S/ ${n.toFixed(2)}`;

const estadoItem: Record<Item['estado'], { label: string; variant: 'amber' | 'green' | 'gray' | 'red' }> = {
    enviado: { label: 'En cocina', variant: 'gray' },
    preparando: { label: 'Preparando', variant: 'amber' },
    listo: { label: 'Listo', variant: 'green' },
    entregado: { label: 'Entregado', variant: 'gray' },
    anulado: { label: 'Anulado', variant: 'red' },
};

const NOTAS_RAPIDAS = [
    'Sin cebolla',
    'Sin ají',
    'Poco ají',
    'Sin sal',
    'Término medio',
    'Término 3/4',
    'Bien cocido',
    'Para compartir',
    'Para llevar',
];

// Color de cada categoría en la carta: el mismo tono para todos sus platos.
const TONOS = [
    'from-rose-500 to-orange-400',
    'from-amber-500 to-yellow-400',
    'from-emerald-500 to-teal-400',
    'from-sky-500 to-indigo-400',
    'from-fuchsia-500 to-pink-400',
    'from-lime-500 to-green-400',
];

/** La ronda que el mesero arma se guarda en el navegador: no se pierde si la página se recarga. */
function useRonda(pedidoId: number) {
    const clave = `ronda-${pedidoId}`;
    const [ronda, setRonda] = useState<Linea[]>(() => {
        try {
            const guardada: Linea[] = JSON.parse(localStorage.getItem(clave) ?? '[]');
            return guardada.map((l) => ({
                ...l,
                comensal: l.comensal ?? null,
                elegido: l.elegido ?? { opciones: [], componentes: [] },
                elecciones: l.elecciones ?? [],
            }));
        } catch {
            return [];
        }
    });

    useEffect(() => {
        try {
            localStorage.setItem(clave, JSON.stringify(ronda));
        } catch {
            /* sin almacenamiento: vale para esta visita */
        }
    }, [clave, ronda]);

    return [ronda, setRonda] as const;
}

const partesDe = (nota: string) =>
    nota
        .split(',')
        .map((p) => p.trim())
        .filter(Boolean);

/** Agrega o quita una nota rápida de la nota de un plato. */
function alternarNota(nota: string, rapida: string) {
    const partes = partesDe(nota);
    const sin = partes.filter((p) => p.toLowerCase() !== rapida.toLowerCase());
    return (sin.length === partes.length ? [...partes, rapida] : sin).join(', ');
}

export default function Show({ pedido, carta }: { pedido: Pedido; carta: Categoria[] }) {
    const puede = usePermisos();
    const [categoriaId, setCategoriaId] = useState<number | null>(carta[0]?.id ?? null);
    const [buscar, setBuscar] = useState('');
    const [ronda, setRonda] = useRonda(pedido.id);
    const [para, setPara] = useState<number | null>(null);
    const [notaDe, setNotaDe] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [enviando, setEnviando] = useState(false);
    const [confirmar, setConfirmar] = useState<'cuenta' | 'cancelar' | null>(null);
    const [comensales, setComensales] = useState<{ adultos: number; ninos: number } | null>(null);
    const [eligiendo, setEligiendo] = useState<{ plato: PlatoElegible; elegido: Elegido } | null>(null);

    const abierto = pedido.estado === 'abierto';
    const items = pedido.items ?? [];
    const listos = items.filter((i) => i.estado === 'listo');
    const [entregando, setEntregando] = useState(false);

    // La cocina va marcando los platos: se refresca solo para ver cuáles ya están listos.
    useRespaldo(10000, { only: ['pedido'] });

    const entregar = (ids: number[]) =>
        router.put(
            '/pedido-items/estado',
            { items: ids, estado: 'entregado' },
            {
                preserveScroll: true,
                only: ['pedido', 'flash', 'errors'],
                onStart: () => setEntregando(true),
                onFinish: () => setEntregando(false),
            },
        );
    const rondas = [...new Set(items.map((i) => i.ronda))];
    const totalRonda = ronda.reduce((t, l) => t + l.precio * l.cantidad, 0);
    const rebajado = items
        .filter((i) => i.estado !== 'anulado')
        .reduce((t, i) => t + Number(i.promocion_descuento ?? 0), 0);
    const enMesa = pedido.tipo === 'mesa';
    const titulo = nombrePedido(pedido);
    const salon = `/sucursales/${pedido.sucursal_id}/${enMesa ? 'pedidos' : 'llevar'}`;
    const nombre = (n: number | null) => nombreComensal(n, pedido.personas, pedido.ninos);
    const capacidad = pedido.mesa?.capacidad ?? pedido.personas;
    const extras = Math.max(0, pedido.personas - capacidad);
    const elegibles = [null, ...Array.from({ length: pedido.personas }, (_, i) => i + 1)];

    const tonoDe = new Map(carta.map((c, i) => [c.id, TONOS[i % TONOS.length]]));
    const categoriaDe = new Map(carta.flatMap((c) => c.productos.map((p) => [p.id, c.id] as const)));
    const texto = buscar.trim().toLowerCase();
    const productos = texto
        ? carta
              .flatMap((c) => c.productos)
              .filter((p) => `${p.nombre} ${p.descripcion ?? ''}`.toLowerCase().includes(texto))
        : (carta.find((c) => c.id === categoriaId)?.productos ?? []);
    const enRonda = (id: number) => ronda.filter((l) => l.producto_id === id).reduce((n, l) => n + l.cantidad, 0);

    // Si bajan los comensales, no queda elegido alguien que ya no está.
    useEffect(() => {
        if (para !== null && para > pedido.personas) setPara(null);
    }, [para, pedido.personas]);

    function tocar(p: Producto) {
        const plato = elegibleDe(p);
        if (tieneOpciones(plato)) setEligiendo({ plato, elegido: elegidoInicial(plato) });
        else agregar(plato, { opciones: [], componentes: [] });
    }

    function agregar(plato: PlatoElegible, elegido: Elegido) {
        setError(null);
        const clave = claveElegido(elegido);
        setRonda((actual) => {
            const i = actual.findIndex(
                (l) =>
                    l.producto_id === plato.id &&
                    l.nota === '' &&
                    l.comensal === para &&
                    claveElegido(l.elegido) === clave,
            );
            if (i >= 0) return actual.map((l, j) => (j === i ? { ...l, cantidad: Math.min(99, l.cantidad + 1) } : l));
            return [
                ...actual,
                {
                    producto_id: plato.id,
                    nombre: plato.nombre,
                    precio: precioConExtras(plato, elegido),
                    cantidad: 1,
                    nota: '',
                    comensal: para,
                    elegido,
                    elecciones: eleccionesDe(plato, elegido),
                },
            ];
        });
    }

    const falta = eligiendo ? faltaPorElegir(eligiendo.plato, eligiendo.elegido) : null;

    const cambiar = (i: number, cambios: Partial<Linea>) =>
        setRonda((actual) => actual.map((l, j) => (j === i ? { ...l, ...cambios } : l)));
    const quitar = (i: number) => setRonda((actual) => actual.filter((_, j) => j !== i));

    function enviar() {
        router.post(
            `/pedidos/${pedido.id}/envios`,
            {
                items: ronda.map((l) => ({
                    producto_id: l.producto_id,
                    cantidad: l.cantidad,
                    nota: l.nota.trim() || null,
                    comensal: l.comensal,
                    opciones: l.elegido.opciones,
                    componentes: l.elegido.componentes,
                })),
            },
            {
                preserveScroll: true,
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onSuccess: () => {
                    setRonda([]);
                    setError(null);
                },
                onError: (errores) => setError(Object.values(errores)[0] ?? 'No se pudo enviar.'),
            },
        );
    }

    function guardarComensales() {
        if (!comensales) return;
        router.put(
            `/pedidos/${pedido.id}/comensales`,
            { personas: comensales.adultos + comensales.ninos, ninos: comensales.ninos },
            {
                preserveScroll: true,
                onSuccess: () => setComensales(null),
                onError: (errores) => {
                    setComensales(null);
                    setError(Object.values(errores)[0] ?? 'No se pudo guardar.');
                },
            },
        );
    }

    function confirmarAccion() {
        const opciones = {
            onError: (errores: Record<string, string>) =>
                setError(Object.values(errores)[0] ?? 'No se pudo completar.'),
            onFinish: () => setConfirmar(null),
        };
        if (confirmar === 'cuenta') router.post(`/pedidos/${pedido.id}/cuenta`, {}, opciones);
        if (confirmar === 'cancelar') router.delete(`/pedidos/${pedido.id}`, opciones);
    }

    const sentados = comensales ? comensales.adultos + comensales.ninos : 0;

    return (
        <AppLayout title={titulo}>
            <Head title={titulo} />

            <div className="mb-3 flex flex-wrap items-center gap-3">
                <Link
                    href={salon}
                    className="flex items-center gap-1 text-sm font-medium text-primary-700 hover:underline"
                >
                    <ArrowLeft className="h-4 w-4" /> {enMesa ? 'Salón' : 'Para llevar'}
                </Link>
                <h1 className="font-display text-xl font-extrabold text-warm-900">{titulo}</h1>
                {enMesa && (
                    <button
                        type="button"
                        disabled={!abierto || !puede('pedido.create')}
                        title="Cambiar comensales"
                        onClick={() => setComensales({ adultos: pedido.personas - pedido.ninos, ninos: pedido.ninos })}
                        className="flex cursor-pointer items-center gap-2 rounded-full border border-slate-200 bg-white px-3 py-1 text-sm text-warm-700 shadow-sm transition hover:border-slate-300 disabled:cursor-default disabled:shadow-none"
                    >
                        <Users className="h-4 w-4" />
                        <span>
                            <strong>{pedido.personas}</strong>/{capacidad}
                        </span>
                        {pedido.ninos > 0 && (
                            <span className="flex items-center gap-0.5 text-amber-700">
                                <Baby className="h-4 w-4" /> {pedido.ninos}
                            </span>
                        )}
                        {extras > 0 && <span className="text-xs text-warm-500">+{extras} sillas</span>}
                        {abierto && <Plus className="h-3.5 w-3.5 text-slate-400" />}
                    </button>
                )}
                {!enMesa && (pedido.telefono || pedido.direccion) && (
                    <span className="flex flex-wrap items-center gap-3 text-sm text-warm-700">
                        {pedido.telefono && (
                            <span className="flex items-center gap-1">
                                <Phone className="h-4 w-4 text-slate-400" /> {pedido.telefono}
                            </span>
                        )}
                        {pedido.direccion && (
                            <span className="flex items-center gap-1">
                                <MapPin className="h-4 w-4 text-slate-400" /> {pedido.direccion}
                            </span>
                        )}
                    </span>
                )}
                <span className="text-sm text-warm-500">{pedido.user?.name}</span>
                <CuentaEnCabecera className="ml-auto" />
            </div>

            {!abierto && (
                <Alert variant="info" className="mb-3">
                    {pedido.estado === 'pagado'
                        ? 'Este pedido ya fue cobrado.'
                        : pedido.estado === 'anulado'
                          ? 'Este pedido fue cancelado.'
                          : 'La cuenta ya fue pedida: este pedido pasa a caja para cobrarse.'}
                </Alert>
            )}
            {error && (
                <Alert variant="error" className="mb-3">
                    {error}
                </Alert>
            )}

            <div className="grid gap-4 lg:grid-cols-[1fr_400px]">
                {abierto && (
                    <section className="min-w-0 rounded-2xl border border-slate-200 bg-white p-4 shadow-sm">
                        <div className="mb-3 flex flex-wrap items-center gap-3">
                            <div className="w-full max-w-xs">
                                <Input
                                    icon={Search}
                                    placeholder="Buscar en la carta"
                                    value={buscar}
                                    onChange={(e) => setBuscar(e.target.value)}
                                />
                            </div>
                            {!texto && (
                                <div className="flex flex-wrap gap-1.5">
                                    {carta.map((c) => (
                                        <button
                                            key={c.id}
                                            type="button"
                                            onClick={() => setCategoriaId(c.id)}
                                            className={cn(
                                                'flex cursor-pointer items-center gap-1.5 rounded-full border px-3.5 py-1.5 text-sm font-medium transition',
                                                c.id === categoriaId
                                                    ? 'border-slate-900 bg-slate-900 text-white'
                                                    : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                                            )}
                                        >
                                            <span
                                                className={cn(
                                                    'h-2 w-2 rounded-full bg-gradient-to-br',
                                                    tonoDe.get(c.id),
                                                )}
                                            />
                                            {c.nombre}
                                            <span className="text-xs opacity-60">{c.productos.length}</span>
                                        </button>
                                    ))}
                                </div>
                            )}
                        </div>

                        {/* Para quién van los platos que se toquen */}
                        {enMesa && (
                            <div className="mb-4 flex flex-wrap items-center gap-1.5 rounded-xl bg-slate-50 p-2">
                                <span className="px-1 text-xs font-semibold text-slate-500">¿Para quién?</span>
                                {elegibles.map((n) => {
                                    const nino = n !== null && n > pedido.personas - pedido.ninos;
                                    return (
                                        <button
                                            key={n ?? 'mesa'}
                                            type="button"
                                            onClick={() => setPara(n)}
                                            className={cn(
                                                'flex cursor-pointer items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-semibold transition',
                                                para === n
                                                    ? nino
                                                        ? 'bg-amber-500 text-white'
                                                        : 'bg-primary-600 text-white'
                                                    : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:ring-slate-300',
                                            )}
                                        >
                                            {n === null ? (
                                                <UtensilsCrossed className="h-3 w-3" />
                                            ) : nino ? (
                                                <Baby className="h-3 w-3" />
                                            ) : (
                                                <User className="h-3 w-3" />
                                            )}
                                            {nombre(n)}
                                        </button>
                                    );
                                })}
                            </div>
                        )}

                        {carta.length === 0 && (
                            <p className="text-sm text-warm-500">La carta no tiene productos a la venta.</p>
                        )}
                        {texto && productos.length === 0 && (
                            <p className="py-10 text-center text-sm text-warm-500">
                                Ningún plato coincide con “{buscar}”.
                            </p>
                        )}
                        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2 xl:grid-cols-3">
                            {productos.map((p) => {
                                const cantidad = enRonda(p.id);
                                return (
                                    <button
                                        key={p.id}
                                        type="button"
                                        onClick={() => tocar(p)}
                                        className={cn(
                                            'group relative flex min-h-24 cursor-pointer gap-3 rounded-2xl border bg-white p-3 pr-12 text-left shadow-sm transition hover:-translate-y-0.5 hover:shadow-md active:scale-[0.98]',
                                            cantidad > 0
                                                ? 'border-primary-400 ring-2 ring-primary-600/15'
                                                : 'border-slate-200',
                                        )}
                                    >
                                        <span
                                            className={cn(
                                                'flex h-14 w-14 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br text-xl font-extrabold text-white shadow-sm',
                                                tonoDe.get(categoriaDe.get(p.id) ?? 0),
                                            )}
                                        >
                                            {p.nombre.charAt(0)}
                                        </span>
                                        <span className="flex min-w-0 flex-1 flex-col">
                                            <span className="text-sm font-bold leading-snug text-warm-900">
                                                {p.nombre}
                                            </span>
                                            <span className="line-clamp-2 text-xs text-warm-500">
                                                {p.descripcion ??
                                                    (p.tipo === 'combo'
                                                        ? 'Combo: elige sus platos'
                                                        : p.estacion_id
                                                          ? 'Se prepara en cocina'
                                                          : 'Se sirve al momento')}
                                            </span>
                                            <span className="mt-auto pt-1.5 text-sm font-extrabold tabular-nums text-slate-900">
                                                S/ {p.precio}
                                            </span>
                                        </span>
                                        <span
                                            className={cn(
                                                'absolute bottom-3 right-3 flex h-7 min-w-7 items-center justify-center rounded-full px-1.5 text-xs font-bold transition',
                                                cantidad > 0
                                                    ? 'bg-primary-600 text-white'
                                                    : 'bg-slate-100 text-slate-500 group-hover:bg-slate-900 group-hover:text-white',
                                            )}
                                        >
                                            {cantidad > 0 ? cantidad : <Plus className="h-4 w-4" />}
                                        </span>
                                    </button>
                                );
                            })}
                        </div>
                    </section>
                )}

                <aside
                    className={cn(
                        'self-start rounded-2xl border border-slate-200 bg-white shadow-sm lg:sticky lg:top-14',
                        !abierto && 'lg:col-start-2',
                    )}
                >
                    <div className="border-b border-slate-200 px-4 py-3">
                        <h2 className="font-semibold text-warm-900">Pedido</h2>
                    </div>

                    <div className="max-h-[55vh] overflow-y-auto px-4 py-2">
                        {items.length === 0 && ronda.length === 0 && (
                            <p className="py-6 text-center text-sm text-warm-500">
                                Elige para quién es y toca los platos de la carta.
                            </p>
                        )}

                        {listos.length > 0 && puede('pedido.create') && (
                            <div className="my-2 flex items-center justify-between gap-2 rounded-xl bg-emerald-50 px-3 py-2 text-sm text-emerald-800">
                                <span className="flex items-center gap-2 font-semibold">
                                    <BellRing className="h-4 w-4" />
                                    {listos.reduce((s, i) => s + i.cantidad, 0)} listos en cocina
                                </span>
                                <button
                                    type="button"
                                    disabled={entregando}
                                    onClick={() => entregar(listos.map((i) => i.id))}
                                    className="cursor-pointer rounded-lg bg-emerald-600 px-2.5 py-1 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-60"
                                >
                                    Entregar todo
                                </button>
                            </div>
                        )}

                        {rondas.map((n) => (
                            <div key={n} className="py-2">
                                <p className="mb-1 text-[11px] font-semibold uppercase tracking-wide text-warm-500">
                                    Ronda {n}
                                </p>
                                {items
                                    .filter((i) => i.ronda === n)
                                    .map((i) => (
                                        <div key={i.id} className="flex items-start justify-between gap-2 py-1 text-sm">
                                            <div className="min-w-0">
                                                <p className="text-warm-900">
                                                    <span className="font-semibold">{i.cantidad}×</span> {i.nombre}
                                                    <ChipComensal nombre={nombre(i.comensal)} />
                                                </p>
                                                {i.opciones && i.opciones.length > 0 && (
                                                    <p className="text-xs text-warm-600">
                                                        {detalleElecciones(i.opciones)}
                                                    </p>
                                                )}
                                                {i.nota && <p className="text-xs text-warm-500">“{i.nota}”</p>}
                                                {Number(i.promocion_descuento) > 0 && (
                                                    <p className="text-xs font-medium text-emerald-700">
                                                        {i.promocion}
                                                    </p>
                                                )}
                                            </div>
                                            <div className="flex shrink-0 items-center gap-2">
                                                {i.estado === 'listo' && puede('pedido.create') ? (
                                                    <button
                                                        type="button"
                                                        disabled={entregando}
                                                        onClick={() => entregar([i.id])}
                                                        title="Marcar como llevado a la mesa"
                                                        className="flex cursor-pointer items-center gap-1 rounded-full bg-emerald-600 px-2.5 py-0.5 text-xs font-semibold text-white hover:bg-emerald-700 disabled:opacity-60"
                                                    >
                                                        <Check className="h-3 w-3" />
                                                        Entregar
                                                    </button>
                                                ) : (
                                                    <Badge variant={estadoItem[i.estado].variant}>
                                                        {estadoItem[i.estado].label}
                                                    </Badge>
                                                )}
                                                {Number(i.promocion_descuento) > 0 ? (
                                                    <span className="w-16 text-right tabular-nums">
                                                        <span className="block text-xs text-warm-400 line-through">
                                                            {soles(Number(i.precio) * i.cantidad)}
                                                        </span>
                                                        <span className="block font-semibold text-emerald-700">
                                                            {soles(
                                                                Number(i.precio) * i.cantidad -
                                                                    Number(i.promocion_descuento),
                                                            )}
                                                        </span>
                                                    </span>
                                                ) : (
                                                    <span className="w-16 text-right tabular-nums">
                                                        {soles(Number(i.precio) * i.cantidad)}
                                                    </span>
                                                )}
                                            </div>
                                        </div>
                                    ))}
                            </div>
                        ))}

                        {ronda.length > 0 && (
                            <div className="my-2 rounded-xl border border-dashed border-primary-300 bg-primary-600/5 p-2">
                                <p className="mb-1 px-1 text-[11px] font-semibold uppercase tracking-wide text-primary-700">
                                    Nueva ronda (sin enviar)
                                </p>
                                {ronda.map((l, i) => (
                                    <div key={`${l.producto_id}-${i}`} className="py-1.5">
                                        <div className="flex items-center gap-2 text-sm">
                                            <div className="flex shrink-0 items-center rounded-lg border border-slate-200 bg-white">
                                                <button
                                                    type="button"
                                                    aria-label="Uno menos"
                                                    onClick={() =>
                                                        l.cantidad > 1
                                                            ? cambiar(i, { cantidad: l.cantidad - 1 })
                                                            : quitar(i)
                                                    }
                                                    className="cursor-pointer p-1.5 text-slate-600 hover:text-slate-900"
                                                >
                                                    <Minus className="h-3.5 w-3.5" />
                                                </button>
                                                <span className="w-6 text-center font-semibold tabular-nums">
                                                    {l.cantidad}
                                                </span>
                                                <button
                                                    type="button"
                                                    aria-label="Uno más"
                                                    onClick={() =>
                                                        cambiar(i, { cantidad: Math.min(99, l.cantidad + 1) })
                                                    }
                                                    className="cursor-pointer p-1.5 text-slate-600 hover:text-slate-900"
                                                >
                                                    <Plus className="h-3.5 w-3.5" />
                                                </button>
                                            </div>
                                            <span className="min-w-0 flex-1 text-warm-900">
                                                <span className="block truncate">{l.nombre}</span>
                                                {l.elecciones.length > 0 && (
                                                    <span className="block text-xs text-warm-600">
                                                        {detalleElecciones(l.elecciones)}
                                                    </span>
                                                )}
                                            </span>
                                            <select
                                                aria-label="Para quién"
                                                value={l.comensal ?? ''}
                                                onChange={(e) =>
                                                    cambiar(i, {
                                                        comensal: e.target.value ? Number(e.target.value) : null,
                                                    })
                                                }
                                                className="cursor-pointer rounded-md border-0 bg-white py-0.5 pl-1.5 pr-6 text-xs font-semibold text-slate-700 ring-1 ring-slate-200"
                                            >
                                                {elegibles.map((n) => (
                                                    <option key={n ?? 'mesa'} value={n ?? ''}>
                                                        {nombre(n)}
                                                    </option>
                                                ))}
                                            </select>
                                            <button
                                                type="button"
                                                aria-label="Notas para cocina"
                                                onClick={() => setNotaDe(notaDe === i ? null : i)}
                                                className={cn(
                                                    'cursor-pointer p-1',
                                                    l.nota ? 'text-primary-600' : 'text-slate-400 hover:text-slate-700',
                                                )}
                                            >
                                                <NotebookPen className="h-4 w-4" />
                                            </button>
                                            <button
                                                type="button"
                                                aria-label="Quitar"
                                                onClick={() => quitar(i)}
                                                className="cursor-pointer p-1 text-slate-400 hover:text-red-600"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </button>
                                        </div>
                                        {notaDe === i && (
                                            <div className="mt-1.5 flex flex-wrap gap-1">
                                                {NOTAS_RAPIDAS.map((rapida) => {
                                                    const puesta = partesDe(l.nota.toLowerCase()).includes(
                                                        rapida.toLowerCase(),
                                                    );
                                                    return (
                                                        <button
                                                            key={rapida}
                                                            type="button"
                                                            onClick={() =>
                                                                cambiar(i, { nota: alternarNota(l.nota, rapida) })
                                                            }
                                                            className={cn(
                                                                'cursor-pointer rounded-full px-2 py-0.5 text-[11px] font-semibold transition',
                                                                puesta
                                                                    ? 'bg-primary-600 text-white'
                                                                    : 'bg-white text-slate-600 ring-1 ring-slate-200 hover:ring-slate-400',
                                                            )}
                                                        >
                                                            {rapida}
                                                        </button>
                                                    );
                                                })}
                                            </div>
                                        )}
                                        {(notaDe === i || l.nota) && (
                                            <input
                                                value={l.nota}
                                                onChange={(e) => cambiar(i, { nota: e.target.value })}
                                                placeholder="Otra nota para cocina…"
                                                maxLength={255}
                                                className="mt-1 w-full rounded-md border-0 px-2 py-1 text-xs ring-1 ring-slate-300 ring-inset focus:ring-2 focus:ring-primary-600"
                                            />
                                        )}
                                    </div>
                                ))}
                            </div>
                        )}
                    </div>

                    <div className="space-y-2 border-t border-slate-200 px-4 py-3">
                        <div className="flex items-center justify-between text-sm text-warm-700">
                            <span>Consumo enviado</span>
                            <span className="tabular-nums">S/ {pedido.total}</span>
                        </div>
                        {rebajado > 0 && (
                            <div className="flex items-center justify-between text-sm text-emerald-700">
                                <span>Promociones</span>
                                <span className="tabular-nums">− {soles(rebajado)}</span>
                            </div>
                        )}
                        {Number(pedido.envio) > 0 && (
                            <div className="flex items-center justify-between text-sm text-warm-700">
                                <span>Delivery</span>
                                <span className="tabular-nums">{soles(Number(pedido.envio))}</span>
                            </div>
                        )}
                        {ronda.length > 0 && (
                            <div className="flex items-center justify-between text-sm text-primary-700">
                                <span>Nueva ronda</span>
                                <span className="tabular-nums">{soles(totalRonda)}</span>
                            </div>
                        )}
                        <div className="flex items-center justify-between font-semibold text-warm-900">
                            <span>Total</span>
                            <span className="text-lg tabular-nums">
                                {soles(Number(pedido.total) - rebajado + Number(pedido.envio) + totalRonda)}
                            </span>
                        </div>

                        {abierto && puede('pedido.create') && (
                            <Button
                                className="w-full"
                                disabled={ronda.length === 0}
                                loading={enviando}
                                onClick={enviar}
                            >
                                <Send className="h-4 w-4" /> Enviar a cocina
                                {ronda.length > 0 && ` (${ronda.reduce((t, l) => t + l.cantidad, 0)})`}
                            </Button>
                        )}
                        <div className="flex gap-2">
                            {abierto && pedido.rondas > 0 && puede('pedido.cuenta') && (
                                <Button
                                    variant="secondary"
                                    className="flex-1"
                                    disabled={ronda.length > 0}
                                    onClick={() => setConfirmar('cuenta')}
                                >
                                    Pedir cuenta
                                </Button>
                            )}
                            {abierto && pedido.rondas === 0 && puede('pedido.create') && (
                                <Button
                                    variant="ghost"
                                    className="flex-1 text-red-600"
                                    onClick={() => setConfirmar('cancelar')}
                                >
                                    {enMesa ? 'Liberar mesa' : 'Cancelar pedido'}
                                </Button>
                            )}
                        </div>
                        {abierto && ronda.length > 0 && pedido.rondas > 0 && (
                            <p className="text-xs text-warm-500">
                                Envía o quita la nueva ronda antes de pedir la cuenta.
                            </p>
                        )}
                    </div>
                </aside>
            </div>

            <Modal
                open={eligiendo !== null}
                onClose={() => setEligiendo(null)}
                title={eligiendo?.plato.nombre ?? ''}
                size="lg"
                footer={
                    <>
                        {falta && <span className="mr-auto text-sm text-amber-700">{falta}</span>}
                        <Button variant="secondary" onClick={() => setEligiendo(null)}>
                            Cancelar
                        </Button>
                        <Button
                            disabled={falta !== null}
                            onClick={() => {
                                if (!eligiendo) return;
                                agregar(eligiendo.plato, eligiendo.elegido);
                                setEligiendo(null);
                            }}
                        >
                            <Plus className="h-4 w-4" /> Agregar{' '}
                            {eligiendo && soles(precioConExtras(eligiendo.plato, eligiendo.elegido))}
                        </Button>
                    </>
                }
            >
                {eligiendo && (
                    <ElegirOpciones
                        plato={eligiendo.plato}
                        elegido={eligiendo.elegido}
                        onChange={(elegido) => setEligiendo({ ...eligiendo, elegido })}
                    />
                )}
            </Modal>

            <Modal
                open={comensales !== null}
                onClose={() => setComensales(null)}
                title="Comensales de la mesa"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setComensales(null)}>
                            Cancelar
                        </Button>
                        <Button onClick={guardarComensales}>Guardar</Button>
                    </>
                }
            >
                {comensales && (
                    <div className="space-y-3">
                        <Contador
                            etiqueta="Adultos"
                            icono={<User className="h-4 w-4 text-primary-600" />}
                            valor={comensales.adultos}
                            minimo={comensales.ninos > 0 ? 0 : 1}
                            onCambiar={(adultos) => setComensales({ ...comensales, adultos })}
                        />
                        <Contador
                            etiqueta="Niños"
                            icono={<Baby className="h-4 w-4 text-amber-600" />}
                            valor={comensales.ninos}
                            minimo={comensales.adultos > 0 ? 0 : 1}
                            onCambiar={(ninos) => setComensales({ ...comensales, ninos })}
                        />
                        <p className="text-xs text-warm-500">
                            Mesa para {capacidad}: {sentados} {sentados === 1 ? 'persona' : 'personas'}
                            {sentados > capacidad && ` (+${sentados - capacidad} sillas extra)`}.
                        </p>
                    </div>
                )}
            </Modal>

            <Modal
                open={confirmar !== null}
                onClose={() => setConfirmar(null)}
                title={confirmar === 'cuenta' ? 'Pedir la cuenta' : enMesa ? 'Liberar mesa' : 'Cancelar pedido'}
                size="sm"
                mensaje={
                    confirmar === 'cuenta'
                        ? `${titulo} pasa a caja con un total de ${soles(Number(pedido.total) + Number(pedido.envio))}. Ya no se podrán agregar platos.`
                        : enMesa
                          ? `La mesa ${pedido.mesa?.numero} vuelve a quedar libre.`
                          : `Se cancela ${titulo}.`
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setConfirmar(null)}>
                            Volver
                        </Button>
                        <Button variant={confirmar === 'cuenta' ? 'primary' : 'danger'} onClick={confirmarAccion}>
                            {confirmar === 'cuenta' ? 'Pedir cuenta' : enMesa ? 'Liberar mesa' : 'Cancelar pedido'}
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

function ChipComensal({ nombre }: { nombre: string }) {
    return (
        <span
            className={cn(
                'ml-1.5 inline-flex items-center rounded px-1.5 align-middle text-[10px] font-bold',
                nombre === COMPARTIDO
                    ? 'bg-slate-100 text-slate-500'
                    : nombre.startsWith('Niño')
                      ? 'bg-amber-100 text-amber-800'
                      : 'bg-primary-600/10 text-primary-700',
            )}
        >
            {nombre}
        </span>
    );
}

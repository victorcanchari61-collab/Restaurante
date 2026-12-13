import { Head, Link, router } from '@inertiajs/react';
import { ChevronRight, Minus, Plus, ShoppingBag, StickyNote, Trash2, UtensilsCrossed, X } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import ElegirOpciones from '@/components/ElegirOpciones';
import { cn } from '@/components/ui/cn';
import CartaLayout from '@/layouts/CartaLayout';
import { leerUltimoPedido, guardarUltimoPedido, soles, type UltimoPedido } from '@/lib/cartaQr';
import {
    claveElegido,
    detalleElecciones,
    eleccionesDe,
    elegidoInicial,
    faltaPorElegir,
    precioConExtras,
    tieneOpciones,
    type Elegido,
    type PlatoElegible,
} from '@/lib/modificadores';

interface Plato extends PlatoElegible {
    descripcion: string | null;
}

interface Seccion {
    id: number;
    nombre: string;
    productos: Plato[];
}

interface Props {
    token: string;
    sucursal: { nombre: string; direccion: string; telefono: string | null };
    mesa: { numero: string; area: string } | null;
    acepta_pedidos: boolean;
    carta: Seccion[];
    limites: { lineas: number; cantidad: number; platos: number };
}

interface Linea {
    plato: Plato;
    cantidad: number;
    nota: string;
    /** Lo elegido de sus opciones; el precio ya suma los extras. */
    elegido: Elegido;
    precio: number;
}

const sinOpciones: Elegido = { opciones: [], componentes: [] };

export default function Show({ token, sucursal, mesa, acepta_pedidos, carta, limites }: Props) {
    const [lineas, setLineas] = useState<Linea[]>([]);
    const [abierto, setAbierto] = useState(false);
    const [cliente, setCliente] = useState('');
    const [errores, setErrores] = useState<Record<string, string>>({});
    const [enviando, setEnviando] = useState(false);
    const [activa, setActiva] = useState<number | null>(carta[0]?.id ?? null);
    const [ultimo, setUltimo] = useState<UltimoPedido | null>(null);
    const [eligiendo, setEligiendo] = useState<{ plato: Plato; elegido: Elegido } | null>(null);
    const secciones = useRef(new Map<number, HTMLElement>());
    const ruta = `/carta/${token}`;

    useEffect(() => {
        const guardado = leerUltimoPedido();
        if (guardado?.carta === ruta) setUltimo(guardado);
    }, [ruta]);

    // La pestaña de la categoría que se está viendo queda marcada al desplazarse.
    useEffect(() => {
        const observador = new IntersectionObserver(
            (entradas) => {
                const visible = entradas.find((e) => e.isIntersecting);
                if (visible) setActiva(Number((visible.target as HTMLElement).dataset.seccion));
            },
            { rootMargin: '-120px 0px -60% 0px' },
        );
        secciones.current.forEach((el) => observador.observe(el));
        return () => observador.disconnect();
    }, [carta]);

    const platos = lineas.reduce((s, l) => s + l.cantidad, 0);
    const total = lineas.reduce((s, l) => s + l.cantidad * l.precio, 0);
    const cantidadDe = (id: number) => lineas.filter((l) => l.plato.id === id).reduce((n, l) => n + l.cantidad, 0);
    const falta = eligiendo ? faltaPorElegir(eligiendo.plato, eligiendo.elegido) : null;

    /** Suma o resta uno del plato con lo elegido (sin opciones, si no tiene). */
    function cambiar(plato: Plato, delta: number, elegido: Elegido = sinOpciones) {
        const clave = claveElegido(elegido);
        setLineas((actuales) => {
            const i = actuales.findIndex((l) => l.plato.id === plato.id && claveElegido(l.elegido) === clave);
            if (i === -1) {
                return delta > 0 && actuales.length < limites.lineas
                    ? [...actuales, { plato, cantidad: 1, nota: '', elegido, precio: precioConExtras(plato, elegido) }]
                    : actuales;
            }
            const cantidad = Math.min(limites.cantidad, actuales[i].cantidad + delta);
            return cantidad <= 0
                ? actuales.filter((_, j) => j !== i)
                : actuales.map((l, j) => (j === i ? { ...l, cantidad } : l));
        });
    }

    /** En la carta: un plato con opciones se elige primero; uno sin ellas suma o resta directo. */
    function tocarEnCarta(plato: Plato, delta: number) {
        if (delta > 0 && tieneOpciones(plato)) setEligiendo({ plato, elegido: elegidoInicial(plato) });
        else if (delta < 0 && tieneOpciones(plato)) setAbierto(true);
        else cambiar(plato, delta);
    }

    function anotar(i: number, nota: string) {
        setLineas((actuales) => actuales.map((l, j) => (j === i ? { ...l, nota } : l)));
    }

    function irA(id: number) {
        setActiva(id);
        secciones.current.get(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' });
    }

    function enviar() {
        router.post(
            `${ruta}/pedidos`,
            {
                cliente: cliente.trim() || null,
                items: lineas.map((l) => ({
                    producto_id: l.plato.id,
                    cantidad: l.cantidad,
                    nota: l.nota.trim() || null,
                    opciones: l.elegido.opciones,
                    componentes: l.elegido.componentes,
                })),
            },
            {
                onStart: () => setEnviando(true),
                onFinish: () => setEnviando(false),
                onError: (e) => setErrores(e),
                onSuccess: (pagina) => guardarUltimoPedido({ carta: ruta, pedido: pagina.url }),
            },
        );
    }

    const generales = Object.entries(errores)
        .filter(([campo]) => !/^items\.\d+\./.test(campo))
        .map(([, mensaje]) => mensaje);
    const errorDe = (i: number) =>
        Object.entries(errores).find(([campo]) => campo.startsWith(`items.${i}.`))?.[1] ?? null;

    return (
        <CartaLayout>
            <Head title={`Carta · ${sucursal.nombre}`} />

            <header className="bg-slate-950 px-5 pt-6 pb-5 text-white">
                <div className="flex items-center gap-3">
                    <div className="flex h-11 w-11 shrink-0 items-center justify-center rounded-2xl bg-rose-500">
                        <UtensilsCrossed className="h-5 w-5" />
                    </div>
                    <div className="min-w-0">
                        <h1 className="truncate text-lg font-extrabold tracking-tight">{sucursal.nombre}</h1>
                        <p className="text-xs text-slate-300">
                            {mesa ? `Mesa ${mesa.numero} · ${mesa.area}` : 'Nuestra carta'}
                        </p>
                    </div>
                </div>
                {mesa && !acepta_pedidos && (
                    <p className="mt-4 rounded-xl bg-white/10 px-3 py-2 text-xs text-slate-200">
                        Por ahora los pedidos se hacen con el mozo.
                    </p>
                )}
                {ultimo && (
                    <Link
                        href={ultimo.pedido}
                        className="mt-4 flex items-center justify-between rounded-xl bg-white/10 px-3 py-2 text-sm font-semibold"
                    >
                        Ver mi pedido
                        <ChevronRight className="h-4 w-4" />
                    </Link>
                )}
            </header>

            {carta.length > 0 && (
                <nav className="sticky top-0 z-20 flex gap-2 overflow-x-auto border-b border-slate-200 bg-white/95 px-4 py-3 backdrop-blur">
                    {carta.map((s) => (
                        <button
                            key={s.id}
                            type="button"
                            onClick={() => irA(s.id)}
                            className={cn(
                                'shrink-0 cursor-pointer rounded-full px-4 py-1.5 text-sm font-semibold whitespace-nowrap transition',
                                activa === s.id ? 'bg-slate-900 text-white' : 'bg-slate-100 text-slate-600',
                            )}
                        >
                            {s.nombre}
                        </button>
                    ))}
                </nav>
            )}

            <main className={cn('px-4 pt-2', platos > 0 ? 'pb-28' : 'pb-10')}>
                {carta.length === 0 && (
                    <p className="py-16 text-center text-sm text-slate-500">La carta aún no tiene platos.</p>
                )}
                {carta.map((s) => (
                    <section
                        key={s.id}
                        data-seccion={s.id}
                        ref={(el) => {
                            if (el) secciones.current.set(s.id, el);
                            else secciones.current.delete(s.id);
                        }}
                        className="scroll-mt-16 pt-4"
                    >
                        <h2 className="mb-2 text-base font-extrabold text-slate-900">{s.nombre}</h2>
                        <ul className="divide-y divide-slate-100">
                            {s.productos.map((p) => (
                                <PlatoCarta
                                    key={p.id}
                                    plato={p}
                                    cantidad={cantidadDe(p.id)}
                                    puedePedir={acepta_pedidos}
                                    onCambiar={(delta) => tocarEnCarta(p, delta)}
                                />
                            ))}
                        </ul>
                    </section>
                ))}
            </main>

            {acepta_pedidos && platos > 0 && !abierto && (
                <div className="fixed inset-x-0 bottom-0 z-30 mx-auto max-w-xl p-4">
                    <button
                        type="button"
                        onClick={() => setAbierto(true)}
                        className="flex w-full cursor-pointer items-center justify-between rounded-2xl bg-rose-600 px-5 py-4 text-white shadow-xl"
                    >
                        <span className="flex items-center gap-2 font-semibold">
                            <ShoppingBag className="h-5 w-5" /> Ver mi pedido ({platos})
                        </span>
                        <span className="font-extrabold">{soles(total)}</span>
                    </button>
                </div>
            )}

            {eligiendo && (
                <div className="fixed inset-0 z-50 flex items-end justify-center bg-slate-950/50">
                    <button
                        type="button"
                        aria-label="Cerrar"
                        className="absolute inset-0 cursor-default"
                        onClick={() => setEligiendo(null)}
                    />
                    <div className="relative flex max-h-[90vh] w-full max-w-xl flex-col rounded-t-3xl bg-white shadow-2xl">
                        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
                            <h2 className="text-lg font-extrabold">{eligiendo.plato.nombre}</h2>
                            <button
                                type="button"
                                onClick={() => setEligiendo(null)}
                                className="cursor-pointer rounded-full p-1.5 text-slate-500 hover:bg-slate-100"
                                aria-label="Cerrar"
                            >
                                <X className="h-5 w-5" />
                            </button>
                        </div>
                        <div className="flex-1 overflow-y-auto px-5 py-4">
                            <ElegirOpciones
                                plato={eligiendo.plato}
                                elegido={eligiendo.elegido}
                                tono="rose"
                                onChange={(elegido) => setEligiendo({ ...eligiendo, elegido })}
                            />
                        </div>
                        <div className="border-t border-slate-100 p-4">
                            {falta && <p className="mb-2 text-center text-xs text-amber-700">{falta}</p>}
                            <button
                                type="button"
                                disabled={falta !== null}
                                onClick={() => {
                                    cambiar(eligiendo.plato, 1, eligiendo.elegido);
                                    setEligiendo(null);
                                }}
                                className="w-full cursor-pointer rounded-2xl bg-rose-600 py-4 font-bold text-white disabled:cursor-not-allowed disabled:opacity-60"
                            >
                                Agregar {soles(precioConExtras(eligiendo.plato, eligiendo.elegido))}
                            </button>
                        </div>
                    </div>
                </div>
            )}

            {abierto && (
                <div className="fixed inset-0 z-40 flex items-end justify-center bg-slate-950/50">
                    <button
                        type="button"
                        aria-label="Cerrar"
                        className="absolute inset-0 cursor-default"
                        onClick={() => setAbierto(false)}
                    />
                    <div className="relative flex max-h-[90vh] w-full max-w-xl flex-col rounded-t-3xl bg-white shadow-2xl">
                        <div className="flex items-center justify-between border-b border-slate-100 px-5 py-4">
                            <h2 className="text-lg font-extrabold">Mi pedido</h2>
                            <button
                                type="button"
                                onClick={() => setAbierto(false)}
                                className="cursor-pointer rounded-full p-1.5 text-slate-500 hover:bg-slate-100"
                                aria-label="Cerrar"
                            >
                                <X className="h-5 w-5" />
                            </button>
                        </div>

                        <div className="flex-1 space-y-4 overflow-y-auto px-5 py-4">
                            {generales.length > 0 && (
                                <div className="space-y-1 rounded-xl bg-red-50 px-3 py-2 text-sm text-red-700">
                                    {generales.map((m) => (
                                        <p key={m}>{m}</p>
                                    ))}
                                </div>
                            )}
                            {lineas.length === 0 && (
                                <p className="py-6 text-center text-sm text-slate-500">Tu pedido está vacío.</p>
                            )}
                            {lineas.map((l, i) => (
                                <div
                                    key={`${l.plato.id}-${claveElegido(l.elegido)}`}
                                    className="space-y-2 border-b border-slate-100 pb-4"
                                >
                                    <div className="flex items-start justify-between gap-3">
                                        <div className="min-w-0">
                                            <p className="font-semibold">{l.plato.nombre}</p>
                                            {(l.elegido.opciones.length > 0 || l.elegido.componentes.length > 0) && (
                                                <p className="text-xs text-slate-600">
                                                    {detalleElecciones(eleccionesDe(l.plato, l.elegido))}
                                                </p>
                                            )}
                                            <p className="text-sm text-slate-500">{soles(l.precio * l.cantidad)}</p>
                                        </div>
                                        <Cantidad
                                            cantidad={l.cantidad}
                                            maximo={limites.cantidad}
                                            onCambiar={(delta) => cambiar(l.plato, delta, l.elegido)}
                                        />
                                    </div>
                                    <label className="flex items-center gap-2 rounded-xl bg-slate-50 px-3 py-2">
                                        <StickyNote className="h-4 w-4 shrink-0 text-slate-400" />
                                        <input
                                            value={l.nota}
                                            maxLength={120}
                                            onChange={(e) => anotar(i, e.target.value)}
                                            placeholder="Nota (sin cebolla, término medio…)"
                                            className="w-full bg-transparent text-sm outline-none placeholder:text-slate-400"
                                        />
                                    </label>
                                    {errorDe(i) && <p className="text-xs text-red-600">{errorDe(i)}</p>}
                                </div>
                            ))}

                            <label className="block">
                                <span className="text-sm font-semibold text-slate-700">Tu nombre (opcional)</span>
                                <input
                                    value={cliente}
                                    maxLength={60}
                                    onChange={(e) => setCliente(e.target.value)}
                                    className="mt-1 w-full rounded-xl border border-slate-200 px-3 py-2.5 text-sm outline-none focus:border-rose-400"
                                />
                            </label>
                        </div>

                        <div className="border-t border-slate-100 p-4">
                            <div className="mb-3 flex items-center justify-between text-sm">
                                <span className="text-slate-500">
                                    {platos} {platos === 1 ? 'plato' : 'platos'}
                                </span>
                                <span className="text-lg font-extrabold">{soles(total)}</span>
                            </div>
                            <button
                                type="button"
                                disabled={enviando || lineas.length === 0 || platos > limites.platos}
                                onClick={enviar}
                                className="w-full cursor-pointer rounded-2xl bg-rose-600 py-4 font-bold text-white disabled:cursor-not-allowed disabled:opacity-60"
                            >
                                {enviando ? 'Enviando…' : 'Enviar pedido'}
                            </button>
                            {platos > limites.platos && (
                                <p className="mt-2 text-center text-xs text-red-600">
                                    Pide como máximo {limites.platos} platos a la vez.
                                </p>
                            )}
                        </div>
                    </div>
                </div>
            )}
        </CartaLayout>
    );
}

function PlatoCarta({
    plato,
    cantidad,
    puedePedir,
    onCambiar,
}: {
    plato: Plato;
    cantidad: number;
    puedePedir: boolean;
    onCambiar: (delta: number) => void;
}) {
    return (
        <li className="flex items-start justify-between gap-4 py-4">
            <div className="min-w-0">
                <p className="font-semibold text-slate-900">{plato.nombre}</p>
                {plato.descripcion && <p className="mt-0.5 text-sm text-slate-500">{plato.descripcion}</p>}
                <p className="mt-1.5 text-sm font-bold text-slate-900">{soles(plato.precio)}</p>
            </div>
            {puedePedir &&
                (cantidad > 0 ? (
                    <Cantidad cantidad={cantidad} onCambiar={onCambiar} />
                ) : (
                    <button
                        type="button"
                        onClick={() => onCambiar(1)}
                        aria-label={`Agregar ${plato.nombre}`}
                        className="flex h-9 w-9 shrink-0 cursor-pointer items-center justify-center rounded-full bg-rose-600 text-white shadow-sm"
                    >
                        <Plus className="h-5 w-5" />
                    </button>
                ))}
        </li>
    );
}

function Cantidad({
    cantidad,
    maximo,
    onCambiar,
}: {
    cantidad: number;
    maximo?: number;
    onCambiar: (delta: number) => void;
}) {
    return (
        <div className="flex shrink-0 items-center gap-1 rounded-full bg-slate-100 p-1">
            <button
                type="button"
                onClick={() => onCambiar(-1)}
                aria-label={cantidad === 1 ? 'Quitar' : 'Uno menos'}
                className="flex h-7 w-7 cursor-pointer items-center justify-center rounded-full bg-white text-slate-700 shadow-sm"
            >
                {cantidad === 1 ? <Trash2 className="h-3.5 w-3.5" /> : <Minus className="h-4 w-4" />}
            </button>
            <span className="w-6 text-center text-sm font-bold">{cantidad}</span>
            <button
                type="button"
                onClick={() => onCambiar(1)}
                disabled={maximo !== undefined && cantidad >= maximo}
                aria-label="Uno más"
                className="flex h-7 w-7 cursor-pointer items-center justify-center rounded-full bg-rose-600 text-white shadow-sm disabled:opacity-50"
            >
                <Plus className="h-4 w-4" />
            </button>
        </div>
    );
}

import { Head, Link, router } from '@inertiajs/react';
import { ArrowLeft, Minus, NotebookPen, Plus, Search, Send, Trash2, Users } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Alert, Badge, Button, Input, Modal } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

interface Producto {
    id: number;
    nombre: string;
    descripcion: string | null;
    precio: string;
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
    cantidad: number;
    nota: string | null;
    ronda: number;
    estado: 'enviado' | 'listo' | 'entregado' | 'anulado';
}

interface Pedido {
    id: number;
    sucursal_id: number;
    estado: 'abierto' | 'por_cobrar' | 'pagado' | 'anulado';
    personas: number;
    total: string;
    rondas: number;
    mesa?: { numero: string } | null;
    user?: { name: string };
    items: Item[] | null;
}

interface Linea {
    producto_id: number;
    nombre: string;
    precio: number;
    cantidad: number;
    nota: string;
}

const soles = (n: number) => `S/ ${n.toFixed(2)}`;

const estadoItem: Record<Item['estado'], { label: string; variant: 'amber' | 'green' | 'gray' | 'red' }> = {
    enviado: { label: 'En cocina', variant: 'amber' },
    listo: { label: 'Listo', variant: 'green' },
    entregado: { label: 'Entregado', variant: 'gray' },
    anulado: { label: 'Anulado', variant: 'red' },
};

/** La ronda que el mesero arma se guarda en el navegador: no se pierde si la página se recarga. */
function useRonda(pedidoId: number) {
    const clave = `ronda-${pedidoId}`;
    const [ronda, setRonda] = useState<Linea[]>(() => {
        try {
            return JSON.parse(localStorage.getItem(clave) ?? '[]');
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

export default function Show({ pedido, carta }: { pedido: Pedido; carta: Categoria[] }) {
    const puede = usePermisos();
    const [categoriaId, setCategoriaId] = useState<number | null>(carta[0]?.id ?? null);
    const [buscar, setBuscar] = useState('');
    const [ronda, setRonda] = useRonda(pedido.id);
    const [notaDe, setNotaDe] = useState<number | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [enviando, setEnviando] = useState(false);
    const [confirmar, setConfirmar] = useState<'cuenta' | 'cancelar' | null>(null);

    const abierto = pedido.estado === 'abierto';
    const items = pedido.items ?? [];
    const rondas = [...new Set(items.map((i) => i.ronda))];
    const totalRonda = ronda.reduce((t, l) => t + l.precio * l.cantidad, 0);
    const salon = `/sucursales/${pedido.sucursal_id}/pedidos`;

    const texto = buscar.trim().toLowerCase();
    const productos = texto
        ? carta.flatMap((c) => c.productos).filter((p) => p.nombre.toLowerCase().includes(texto))
        : (carta.find((c) => c.id === categoriaId)?.productos ?? []);

    function agregar(p: Producto) {
        setError(null);
        setRonda((actual) => {
            const i = actual.findIndex((l) => l.producto_id === p.id && l.nota === '');
            if (i >= 0) return actual.map((l, j) => (j === i ? { ...l, cantidad: Math.min(99, l.cantidad + 1) } : l));
            return [
                ...actual,
                { producto_id: p.id, nombre: p.nombre, precio: Number(p.precio), cantidad: 1, nota: '' },
            ];
        });
    }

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

    function confirmarAccion() {
        const opciones = {
            onError: (errores: Record<string, string>) =>
                setError(Object.values(errores)[0] ?? 'No se pudo completar.'),
            onFinish: () => setConfirmar(null),
        };
        if (confirmar === 'cuenta') router.post(`/pedidos/${pedido.id}/cuenta`, {}, opciones);
        if (confirmar === 'cancelar') router.delete(`/pedidos/${pedido.id}`, opciones);
    }

    return (
        <AppLayout title={`Mesa ${pedido.mesa?.numero ?? ''}`}>
            <Head title={`Mesa ${pedido.mesa?.numero ?? ''}`} />

            <div className="mb-3 flex flex-wrap items-center gap-3">
                <Link
                    href={salon}
                    className="flex items-center gap-1 text-sm font-medium text-primary-700 hover:underline"
                >
                    <ArrowLeft className="h-4 w-4" /> Salón
                </Link>
                <h1 className="font-display text-xl font-extrabold text-warm-900">Mesa {pedido.mesa?.numero}</h1>
                <span className="flex items-center gap-1 text-sm text-warm-500">
                    <Users className="h-4 w-4" /> {pedido.personas} · {pedido.user?.name}
                </span>
            </div>

            {!abierto && (
                <Alert variant="info" className="mb-3">
                    La cuenta ya fue pedida: este pedido pasa a caja para cobrarse.
                </Alert>
            )}
            {error && (
                <Alert variant="error" className="mb-3">
                    {error}
                </Alert>
            )}

            <div className="grid gap-4 lg:grid-cols-[1fr_380px]">
                {abierto && (
                    <section className="min-w-0">
                        <div className="mb-3 max-w-sm">
                            <Input
                                icon={Search}
                                placeholder="Buscar en la carta"
                                value={buscar}
                                onChange={(e) => setBuscar(e.target.value)}
                            />
                        </div>
                        {!texto && (
                            <div className="mb-3 flex flex-wrap gap-2">
                                {carta.map((c) => (
                                    <button
                                        key={c.id}
                                        type="button"
                                        onClick={() => setCategoriaId(c.id)}
                                        className={cn(
                                            'cursor-pointer rounded-full border px-4 py-1.5 text-sm font-medium transition',
                                            c.id === categoriaId
                                                ? 'border-primary-600 bg-primary-600 text-white'
                                                : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                                        )}
                                    >
                                        {c.nombre}
                                    </button>
                                ))}
                            </div>
                        )}

                        {carta.length === 0 && (
                            <p className="text-sm text-warm-500">La carta no tiene productos a la venta.</p>
                        )}
                        <div className="grid grid-cols-2 gap-2 sm:grid-cols-3 xl:grid-cols-4">
                            {productos.map((p) => (
                                <button
                                    key={p.id}
                                    type="button"
                                    onClick={() => agregar(p)}
                                    className="flex min-h-24 cursor-pointer flex-col justify-between rounded-xl border border-slate-200 bg-white p-3 text-left shadow-sm transition hover:border-primary-400 hover:shadow-md active:scale-[0.98]"
                                >
                                    <span className="text-sm font-semibold text-warm-900">{p.nombre}</span>
                                    <span className="mt-2 text-sm font-bold tabular-nums text-primary-700">
                                        S/ {p.precio}
                                    </span>
                                </button>
                            ))}
                        </div>
                    </section>
                )}

                <aside
                    className={cn(
                        'rounded-xl border border-slate-200 bg-white shadow-sm',
                        !abierto && 'lg:col-start-2',
                    )}
                >
                    <div className="border-b border-slate-200 px-4 py-3">
                        <h2 className="font-semibold text-warm-900">Pedido</h2>
                    </div>

                    <div className="max-h-[50vh] overflow-y-auto px-4 py-2">
                        {items.length === 0 && ronda.length === 0 && (
                            <p className="py-6 text-center text-sm text-warm-500">
                                Toca los platos de la carta para agregarlos.
                            </p>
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
                                                </p>
                                                {i.nota && <p className="text-xs text-warm-500">“{i.nota}”</p>}
                                            </div>
                                            <div className="flex shrink-0 items-center gap-2">
                                                <Badge variant={estadoItem[i.estado].variant}>
                                                    {estadoItem[i.estado].label}
                                                </Badge>
                                                <span className="w-16 text-right tabular-nums">
                                                    {soles(Number(i.precio) * i.cantidad)}
                                                </span>
                                            </div>
                                        </div>
                                    ))}
                            </div>
                        ))}

                        {ronda.length > 0 && (
                            <div className="my-2 rounded-lg border border-dashed border-primary-300 bg-primary-600/5 p-2">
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
                                            <span className="min-w-0 flex-1 truncate text-warm-900">{l.nombre}</span>
                                            <button
                                                type="button"
                                                aria-label="Agregar nota"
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
                                        {(notaDe === i || l.nota) && (
                                            <input
                                                value={l.nota}
                                                onChange={(e) => cambiar(i, { nota: e.target.value })}
                                                placeholder="Nota para cocina: sin cebolla, término medio…"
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
                        {ronda.length > 0 && (
                            <div className="flex items-center justify-between text-sm text-primary-700">
                                <span>Nueva ronda</span>
                                <span className="tabular-nums">{soles(totalRonda)}</span>
                            </div>
                        )}
                        <div className="flex items-center justify-between font-semibold text-warm-900">
                            <span>Total</span>
                            <span className="text-lg tabular-nums">{soles(Number(pedido.total) + totalRonda)}</span>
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
                                    Liberar mesa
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
                open={confirmar !== null}
                onClose={() => setConfirmar(null)}
                title={confirmar === 'cuenta' ? 'Pedir la cuenta' : 'Liberar mesa'}
                size="sm"
                mensaje={
                    confirmar === 'cuenta'
                        ? `La mesa ${pedido.mesa?.numero} pasa a caja con un total de S/ ${pedido.total}. Ya no se podrán agregar platos.`
                        : `La mesa ${pedido.mesa?.numero} vuelve a quedar libre.`
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setConfirmar(null)}>
                            Volver
                        </Button>
                        <Button variant={confirmar === 'cuenta' ? 'primary' : 'danger'} onClick={confirmarAccion}>
                            {confirmar === 'cuenta' ? 'Pedir cuenta' : 'Liberar mesa'}
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

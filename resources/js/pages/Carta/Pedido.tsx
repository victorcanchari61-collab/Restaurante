import { Head, Link, usePoll } from '@inertiajs/react';
import { Ban, Check, ChefHat, Clock, ConciergeBell, HandPlatter, Plus, ThumbsUp } from 'lucide-react';
import { useEffect, useState, type ComponentType } from 'react';
import { cn } from '@/components/ui/cn';
import CartaLayout from '@/layouts/CartaLayout';
import { leerUltimoPedido, soles } from '@/lib/cartaQr';
import { detalleElecciones, type Eleccion } from '@/lib/modificadores';

type Estado = 'pendiente' | 'confirmado' | 'preparando' | 'listo' | 'servido' | 'rechazado' | 'anulado';

interface Props {
    sucursal: { nombre: string };
    mesa: { numero: string };
    pedido: {
        codigo: string;
        estado: Estado;
        cliente_nombre: string | null;
        total: string;
        motivo: string | null;
        created_at: string;
        items: {
            id: number;
            nombre: string;
            cantidad: number;
            nota: string | null;
            precio: string;
            opciones: Eleccion[] | null;
        }[];
    };
}

const PASOS: { estado: Estado; label: string; icono: ComponentType<{ className?: string }> }[] = [
    { estado: 'pendiente', label: 'Por confirmar', icono: Clock },
    { estado: 'confirmado', label: 'Confirmado', icono: ThumbsUp },
    { estado: 'preparando', label: 'En preparación', icono: ChefHat },
    { estado: 'listo', label: 'Listo', icono: ConciergeBell },
    { estado: 'servido', label: 'Servido', icono: HandPlatter },
];

const AVISOS: Partial<Record<Estado, string>> = {
    pendiente: 'El mozo revisará tu pedido en un momento.',
    confirmado: 'Tu pedido ya está en cocina.',
    preparando: 'Estamos preparando tu pedido.',
    listo: 'Tu pedido está listo y va camino a tu mesa.',
    servido: '¡Buen provecho!',
};

const FINALES: Estado[] = ['servido', 'rechazado', 'anulado'];

export default function Pedido({ sucursal, mesa, pedido }: Props) {
    const [carta, setCarta] = useState<string | null>(null);
    const { stop } = usePoll(10000, { only: ['pedido'] });
    const final = FINALES.includes(pedido.estado);
    const paso = PASOS.findIndex((p) => p.estado === pedido.estado);

    useEffect(() => {
        if (final) stop();
    }, [final, stop]);

    useEffect(() => {
        const ultimo = leerUltimoPedido();
        if (ultimo?.pedido === window.location.pathname) setCarta(ultimo.carta);
    }, []);

    return (
        <CartaLayout>
            <Head title={`Mi pedido · ${sucursal.nombre}`} />

            <header className="bg-slate-950 px-5 pt-6 pb-5 text-white">
                <p className="text-xs text-slate-300">
                    {sucursal.nombre} · Mesa {mesa.numero}
                </p>
                <h1 className="mt-1 text-xl font-extrabold tracking-tight">
                    {pedido.cliente_nombre ? `Pedido de ${pedido.cliente_nombre}` : 'Mi pedido'}
                </h1>
                <p className="text-xs text-slate-400">
                    Enviado a las{' '}
                    {new Date(pedido.created_at).toLocaleTimeString('es-PE', { hour: '2-digit', minute: '2-digit' })}
                </p>
            </header>

            <main className="space-y-6 px-5 py-6">
                {pedido.estado === 'rechazado' || pedido.estado === 'anulado' ? (
                    <div className="flex gap-3 rounded-2xl bg-red-50 p-4 text-red-800">
                        <Ban className="mt-0.5 h-5 w-5 shrink-0" />
                        <div>
                            <p className="font-bold">
                                {pedido.estado === 'rechazado' ? 'No pudimos tomar tu pedido' : 'Tu pedido se anuló'}
                            </p>
                            {pedido.motivo && <p className="mt-1 text-sm">{pedido.motivo}</p>}
                            <p className="mt-1 text-sm">Consulta con el mozo.</p>
                        </div>
                    </div>
                ) : (
                    <>
                        <ol className="space-y-3">
                            {PASOS.map((p, i) => {
                                const hecho = i < paso;
                                const actual = i === paso;
                                const Icono = hecho ? Check : p.icono;
                                return (
                                    <li key={p.estado} className="flex items-center gap-3">
                                        <span
                                            className={cn(
                                                'flex h-9 w-9 shrink-0 items-center justify-center rounded-full',
                                                hecho && 'bg-emerald-500 text-white',
                                                actual && 'bg-rose-600 text-white ring-4 ring-rose-100',
                                                !hecho && !actual && 'bg-slate-100 text-slate-400',
                                            )}
                                        >
                                            <Icono className={cn('h-4 w-4', actual && !final && 'animate-pulse')} />
                                        </span>
                                        <span
                                            className={cn(
                                                'text-sm',
                                                actual ? 'font-bold text-slate-900' : 'text-slate-500',
                                            )}
                                        >
                                            {p.label}
                                        </span>
                                    </li>
                                );
                            })}
                        </ol>
                        {AVISOS[pedido.estado] && (
                            <p className="rounded-2xl bg-slate-50 px-4 py-3 text-sm text-slate-700">
                                {AVISOS[pedido.estado]}
                            </p>
                        )}
                    </>
                )}

                <section>
                    <h2 className="mb-2 text-sm font-bold text-slate-900">Lo que pediste</h2>
                    <ul className="divide-y divide-slate-100 rounded-2xl border border-slate-100">
                        {pedido.items.map((i) => (
                            <li key={i.id} className="flex justify-between gap-3 px-4 py-3 text-sm">
                                <div className="min-w-0">
                                    <p className="font-medium">
                                        {i.cantidad} × {i.nombre}
                                    </p>
                                    {i.opciones && i.opciones.length > 0 && (
                                        <p className="text-xs text-slate-600">{detalleElecciones(i.opciones)}</p>
                                    )}
                                    {i.nota && <p className="text-xs text-slate-500">{i.nota}</p>}
                                </div>
                                <span className="shrink-0 font-semibold">{soles(Number(i.precio) * i.cantidad)}</span>
                            </li>
                        ))}
                        <li className="flex justify-between px-4 py-3 text-sm font-extrabold">
                            <span>Total</span>
                            <span>{soles(pedido.total)}</span>
                        </li>
                    </ul>
                </section>

                {carta && (
                    <Link
                        href={carta}
                        className="flex w-full items-center justify-center gap-2 rounded-2xl border border-slate-200 py-3.5 text-sm font-bold text-slate-800"
                    >
                        <Plus className="h-4 w-4" /> Pedir algo más
                    </Link>
                )}
            </main>
        </CartaLayout>
    );
}

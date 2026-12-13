import { router } from '@inertiajs/react';
import { Check, QrCode, X } from 'lucide-react';
import { useState } from 'react';
import { Button, Modal } from '@/components/ui';
import { detalleElecciones, type Eleccion } from '@/lib/modificadores';

export interface PedidoQr {
    id: number;
    mesa_id: number;
    mesa?: { numero: string };
    cliente_nombre: string | null;
    total: string;
    created_at: string;
    items?: {
        id: number;
        nombre: string;
        cantidad: number;
        nota: string | null;
        precio: string;
        opciones: Eleccion[] | null;
    }[];
}

const soles = (n: string | number) => `S/ ${Number(n).toFixed(2)}`;

function hace(desde: string) {
    const minutos = Math.max(0, Math.floor((Date.now() - new Date(desde).getTime()) / 60000));
    return minutos < 1 ? 'recién' : `hace ${minutos} min`;
}

/**
 * Los pedidos que los clientes mandaron desde la carta QR de su mesa y esperan al mozo: al
 * confirmarlos entran al pedido de la mesa y van a cocina; al rechazarlos el cliente ve el motivo.
 */
export default function PedidosQrPorConfirmar({
    pedidos,
    puedeAtender,
}: {
    pedidos: PedidoQr[];
    puedeAtender: boolean;
}) {
    const [abierto, setAbierto] = useState(false);
    const [rechazando, setRechazando] = useState<number | null>(null);
    const [motivo, setMotivo] = useState('');
    const [errores, setErrores] = useState<Record<number, string[]>>({});
    const [enviando, setEnviando] = useState<number | null>(null);

    if (pedidos.length === 0) return null;

    const opciones = (id: number) => ({
        preserveScroll: true,
        onStart: () => setEnviando(id),
        onFinish: () => setEnviando(null),
        onError: (e: Record<string, string>) => setErrores((actuales) => ({ ...actuales, [id]: Object.values(e) })),
        onSuccess: () => {
            setRechazando(null);
            setMotivo('');
            setErrores((actuales) => ({ ...actuales, [id]: [] }));
        },
    });

    return (
        <>
            <button
                type="button"
                onClick={() => setAbierto(true)}
                className="flex cursor-pointer items-center gap-1.5 rounded-full bg-rose-600 px-3 py-1.5 text-xs font-bold text-white shadow-sm hover:bg-rose-700"
            >
                <QrCode className="h-3.5 w-3.5" />
                Pedidos QR
                <span className="rounded-full bg-white px-1.5 text-[10px] text-rose-700">{pedidos.length}</span>
            </button>

            <Modal open={abierto} onClose={() => setAbierto(false)} title="Pedidos QR por confirmar" size="lg">
                <div className="space-y-3">
                    {pedidos.map((p) => (
                        <div key={p.id} className="rounded-xl border border-slate-200 p-3">
                            <div className="mb-2 flex items-center justify-between gap-2">
                                <p className="flex items-center gap-2 font-bold text-slate-900">
                                    <QrCode className="h-4 w-4 text-rose-600" />
                                    Mesa {p.mesa?.numero ?? '?'}
                                    {p.cliente_nombre && (
                                        <span className="font-medium text-slate-500">· {p.cliente_nombre}</span>
                                    )}
                                </p>
                                <span className="text-xs text-slate-500">{hace(p.created_at)}</span>
                            </div>
                            <ul className="space-y-1 text-sm">
                                {(p.items ?? []).map((i) => (
                                    <li key={i.id} className="flex justify-between gap-3">
                                        <span>
                                            <strong>{i.cantidad}×</strong> {i.nombre}
                                            {i.opciones && i.opciones.length > 0 && (
                                                <span className="block text-xs text-slate-600">
                                                    {detalleElecciones(i.opciones)}
                                                </span>
                                            )}
                                            {i.nota && <span className="block text-xs text-amber-700">{i.nota}</span>}
                                        </span>
                                        <span className="shrink-0 text-slate-600">
                                            {soles(Number(i.precio) * i.cantidad)}
                                        </span>
                                    </li>
                                ))}
                            </ul>
                            <p className="mt-2 text-right text-sm font-bold">{soles(p.total)}</p>

                            {(errores[p.id] ?? []).map((m) => (
                                <p key={m} className="mt-1 text-xs text-red-600">
                                    {m}
                                </p>
                            ))}

                            {puedeAtender &&
                                (rechazando === p.id ? (
                                    <div className="mt-3 flex gap-2">
                                        <input
                                            value={motivo}
                                            autoFocus
                                            maxLength={150}
                                            onChange={(e) => setMotivo(e.target.value)}
                                            placeholder="Motivo (lo ve el cliente)"
                                            className="min-w-0 flex-1 rounded-lg border border-slate-200 px-3 py-1.5 text-sm outline-none focus:border-rose-400"
                                        />
                                        <Button variant="secondary" size="sm" onClick={() => setRechazando(null)}>
                                            Cancelar
                                        </Button>
                                        <Button
                                            variant="danger"
                                            size="sm"
                                            loading={enviando === p.id}
                                            onClick={() =>
                                                router.post(`/pedidos-qr/${p.id}/rechazo`, { motivo }, opciones(p.id))
                                            }
                                        >
                                            Rechazar
                                        </Button>
                                    </div>
                                ) : (
                                    <div className="mt-3 flex justify-end gap-2">
                                        <Button
                                            variant="secondary"
                                            size="sm"
                                            onClick={() => {
                                                setRechazando(p.id);
                                                setMotivo('');
                                            }}
                                        >
                                            <X className="h-4 w-4" /> Rechazar
                                        </Button>
                                        <Button
                                            size="sm"
                                            loading={enviando === p.id}
                                            onClick={() =>
                                                router.post(`/pedidos-qr/${p.id}/confirmacion`, {}, opciones(p.id))
                                            }
                                        >
                                            <Check className="h-4 w-4" /> Confirmar y enviar a cocina
                                        </Button>
                                    </div>
                                ))}
                        </div>
                    ))}
                </div>
            </Modal>
        </>
    );
}

import { Head, Link, router } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import { Bike, CheckCheck, ChefHat, Clock, HandCoins, MapPin, Phone, Undo2 } from 'lucide-react';
import { type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Button, Card, Select, TarjetaResumen } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

type Reparto = 'preparando' | 'en_camino' | 'entregado';

interface Pedido {
    id: number;
    estado: 'abierto' | 'por_cobrar' | 'pagado';
    total: string;
    descuento: string;
    propina: string;
    envio: string;
    rondas: number;
    cliente_nombre: string | null;
    telefono: string | null;
    direccion: string | null;
    zona_id: number | null;
    repartidor_id: number | null;
    reparto: Reparto | null;
    salio_en: string | null;
    entregado_en: string | null;
    created_at: string;
    zona?: { nombre: string; minutos: number } | null;
    repartidor?: { nombre: string } | null;
    items?: { cantidad: number; nombre: string; estado: string }[] | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    pedidos: Pedido[];
    repartidores: { id: number; nombre: string; telefono: string | null }[];
    zonas: { id: number; nombre: string; tarifa: string }[];
}

const COLUMNAS: { estado: Reparto; titulo: string; icono: typeof Bike; clase: string }[] = [
    { estado: 'preparando', titulo: 'Preparando', icono: ChefHat, clase: 'bg-amber-100 text-amber-800' },
    { estado: 'en_camino', titulo: 'En camino', icono: Bike, clase: 'bg-violet-100 text-violet-700' },
    { estado: 'entregado', titulo: 'Entregados', icono: CheckCheck, clase: 'bg-emerald-100 text-emerald-700' },
];

const aCobrar = (p: Pedido) => Number(p.total) - Number(p.descuento) + Number(p.envio) + Number(p.propina);
const minutos = (desde: string) => Math.max(0, Math.floor((Date.now() - Date.parse(desde)) / 60000));
const hora = (s: string) => new Date(s).toLocaleTimeString('es-PE', { hour: '2-digit', minute: '2-digit' });

export default function DeliveryIndex({ sucursal, sucursales, pedidos, repartidores, zonas }: Props) {
    const puede = usePermisos();
    const mover = puede('reparto.estado');
    useRespaldo(15000, { only: ['pedidos'] });

    const estadoDe = (p: Pedido): Reparto => p.reparto ?? 'preparando';
    const cambiar = (p: Pedido, cambio: { estado?: Reparto; repartidor_id?: number | null; zona_id?: number | null }) =>
        router.put(
            `/pedidos/${p.id}/reparto`,
            {
                estado: cambio.estado ?? estadoDe(p),
                repartidor_id: cambio.repartidor_id !== undefined ? cambio.repartidor_id : p.repartidor_id,
                zona_id: cambio.zona_id !== undefined ? cambio.zona_id : p.zona_id,
            },
            { preserveScroll: true },
        );

    const enCamino = pedidos.filter((p) => estadoDe(p) === 'en_camino');
    const entregados = pedidos.filter((p) => estadoDe(p) === 'entregado');
    const porRendir = (l: Pedido[]) => l.filter((p) => p.estado !== 'pagado').reduce((t, p) => t + aCobrar(p), 0);

    // Lo que tiene que rendir cada repartidor: lo que lleva en la calle y lo entregado aún sin cobrar en caja.
    const cuadre = repartidores
        .map((r) => {
            const suyos = pedidos.filter((p) => p.repartidor_id === r.id);
            const calle = suyos.filter((p) => estadoDe(p) === 'en_camino');
            const listos = suyos.filter((p) => estadoDe(p) === 'entregado');
            return {
                ...r,
                llevados: calle.length + listos.length,
                entregados: listos.length,
                enCalle: porRendir(calle),
                porRendir: porRendir(listos),
            };
        })
        .filter((r) => r.llevados > 0);

    return (
        <AppLayout title="Delivery">
            <Head title="Delivery" />
            <PageHeader
                title={`Delivery · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/delivery`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('pedido.create') && (
                            <Link href="/llevar">
                                <Button>
                                    <Bike className="h-4 w-4" /> Nuevo delivery
                                </Button>
                            </Link>
                        )}
                    </div>
                }
            />

            <div className="mb-4 grid grid-cols-2 gap-2.5 xl:grid-cols-4">
                <TarjetaResumen
                    label="Preparando"
                    valor={String(pedidos.filter((p) => estadoDe(p) === 'preparando').length)}
                    icono={ChefHat}
                    tono="ambar"
                />
                <TarjetaResumen label="En camino" valor={String(enCamino.length)} icono={Bike} tono="modulo" />
                <TarjetaResumen
                    label="Entregados hoy"
                    valor={String(entregados.length)}
                    icono={CheckCheck}
                    tono="verde"
                />
                <TarjetaResumen
                    label="Por rendir en caja"
                    valor={soles(porRendir(enCamino) + porRendir(entregados))}
                    icono={HandCoins}
                    tono="rojo"
                />
            </div>

            {repartidores.length === 0 && (
                <p className="mb-4 rounded-xl bg-amber-50 px-4 py-3 text-sm text-amber-800">
                    No hay repartidores en esta sucursal. Registra empleados con cargo "Delivery" en Personal ›
                    Empleados.
                </p>
            )}

            <div className="grid gap-4 lg:grid-cols-3">
                {COLUMNAS.map((col) => {
                    const lista = pedidos.filter((p) => estadoDe(p) === col.estado);
                    return (
                        <div key={col.estado} className="flex min-w-0 flex-col gap-3 rounded-2xl bg-slate-50 p-3">
                            <div className="flex items-center justify-between px-1">
                                <span
                                    className={cn(
                                        'inline-flex items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-bold',
                                        col.clase,
                                    )}
                                >
                                    <col.icono className="h-3.5 w-3.5" /> {col.titulo}
                                </span>
                                <span className="text-sm font-semibold text-slate-500">{lista.length}</span>
                            </div>
                            {lista.length === 0 && (
                                <p className="py-6 text-center text-sm text-slate-400">Nada por aquí</p>
                            )}
                            {lista.map((p) => (
                                <div
                                    key={p.id}
                                    className="space-y-2.5 rounded-xl border border-slate-200 bg-white p-3 shadow-sm"
                                >
                                    <div className="flex items-start justify-between gap-2">
                                        <Link href={`/pedidos/${p.id}`} className="min-w-0 hover:underline">
                                            <p className="truncate font-bold text-slate-900">{p.cliente_nombre}</p>
                                            <p className="text-xs text-slate-500">Pedido #{p.id}</p>
                                        </Link>
                                        <div className="text-right">
                                            <p className="font-bold text-slate-900">{soles(aCobrar(p))}</p>
                                            {p.estado === 'pagado' ? (
                                                <Badge variant="green">Cobrado</Badge>
                                            ) : (
                                                <Badge variant="amber">Contra entrega</Badge>
                                            )}
                                        </div>
                                    </div>
                                    <div className="space-y-1 text-sm text-slate-600">
                                        {p.direccion && (
                                            <p className="flex items-start gap-1.5">
                                                <MapPin className="mt-0.5 h-4 w-4 shrink-0 text-slate-400" />
                                                <span>{p.direccion}</span>
                                            </p>
                                        )}
                                        {p.telefono && (
                                            <p className="flex items-center gap-1.5">
                                                <Phone className="h-4 w-4 shrink-0 text-slate-400" /> {p.telefono}
                                            </p>
                                        )}
                                        <p className="flex items-center gap-1.5 text-xs text-slate-500">
                                            <Clock className="h-3.5 w-3.5" />
                                            {col.estado === 'preparando' && `Hace ${minutos(p.created_at)} min`}
                                            {col.estado === 'en_camino' &&
                                                p.salio_en &&
                                                `Salió ${hora(p.salio_en)} · hace ${minutos(p.salio_en)} min`}
                                            {col.estado === 'entregado' &&
                                                p.entregado_en &&
                                                `Entregado ${hora(p.entregado_en)}`}
                                            {p.zona && ` · ${p.zona.nombre}`}
                                        </p>
                                    </div>

                                    {mover && col.estado === 'preparando' ? (
                                        <div className="grid grid-cols-2 gap-2">
                                            <Select
                                                icon={null}
                                                aria-label="Repartidor"
                                                value={p.repartidor_id ?? ''}
                                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                                    cambiar(p, {
                                                        repartidor_id: e.target.value ? Number(e.target.value) : null,
                                                    })
                                                }
                                                options={[
                                                    { value: '', label: 'Repartidor…' },
                                                    ...repartidores.map((r) => ({ value: r.id, label: r.nombre })),
                                                ]}
                                            />
                                            <Select
                                                icon={null}
                                                aria-label="Zona"
                                                value={p.zona_id ?? ''}
                                                disabled={p.estado === 'pagado'}
                                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                                    cambiar(p, {
                                                        zona_id: e.target.value ? Number(e.target.value) : null,
                                                    })
                                                }
                                                options={[
                                                    { value: '', label: 'Sin zona' },
                                                    ...zonas.map((z) => ({
                                                        value: z.id,
                                                        label: `${z.nombre} · ${soles(z.tarifa)}`,
                                                    })),
                                                ]}
                                            />
                                        </div>
                                    ) : (
                                        p.repartidor && (
                                            <p className="flex items-center gap-1.5 text-sm font-medium text-slate-700">
                                                <Bike className="h-4 w-4 text-violet-600" /> {p.repartidor.nombre}
                                            </p>
                                        )
                                    )}

                                    {mover && (
                                        <div className="flex gap-2">
                                            {col.estado !== 'preparando' && (
                                                <Button
                                                    variant="secondary"
                                                    size="sm"
                                                    title="Regresar"
                                                    onClick={() =>
                                                        cambiar(p, {
                                                            estado:
                                                                col.estado === 'entregado' ? 'en_camino' : 'preparando',
                                                        })
                                                    }
                                                >
                                                    <Undo2 className="h-4 w-4" />
                                                </Button>
                                            )}
                                            {col.estado === 'preparando' && (
                                                <Button
                                                    size="sm"
                                                    className="flex-1"
                                                    disabled={!p.repartidor_id}
                                                    title={p.repartidor_id ? '' : 'Elige quién lo lleva'}
                                                    onClick={() => cambiar(p, { estado: 'en_camino' })}
                                                >
                                                    <Bike className="h-4 w-4" /> Salió
                                                </Button>
                                            )}
                                            {col.estado === 'en_camino' && (
                                                <Button
                                                    size="sm"
                                                    className="flex-1"
                                                    onClick={() => cambiar(p, { estado: 'entregado' })}
                                                >
                                                    <CheckCheck className="h-4 w-4" /> Entregado
                                                </Button>
                                            )}
                                        </div>
                                    )}
                                </div>
                            ))}
                        </div>
                    );
                })}
            </div>

            {cuadre.length > 0 && (
                <Card title="Cuadre de repartidores" className="mt-4">
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="text-left text-xs text-warm-500">
                                <th className="pb-2 font-semibold">Repartidor</th>
                                <th className="pb-2 text-right font-semibold">Llevó</th>
                                <th className="pb-2 text-right font-semibold">Entregó</th>
                                <th className="pb-2 text-right font-semibold">En la calle</th>
                                <th className="pb-2 text-right font-semibold">Por rendir</th>
                            </tr>
                        </thead>
                        <tbody>
                            {cuadre.map((r) => (
                                <tr key={r.id} className="border-t border-slate-100">
                                    <td className="py-1.5 font-medium text-warm-900">{r.nombre}</td>
                                    <td className="py-1.5 text-right tabular-nums">{r.llevados}</td>
                                    <td className="py-1.5 text-right tabular-nums">{r.entregados}</td>
                                    <td className="py-1.5 text-right tabular-nums">{soles(r.enCalle)}</td>
                                    <td
                                        className={cn(
                                            'py-1.5 text-right font-semibold tabular-nums',
                                            r.porRendir > 0 && 'text-rose-700',
                                        )}
                                    >
                                        {soles(r.porRendir)}
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </Card>
            )}
        </AppLayout>
    );
}

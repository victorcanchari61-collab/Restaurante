import { Head, Link, router } from '@inertiajs/react';
import { Ban, Eye, Gift, Receipt, TrendingUp, Wallet } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, ConResumen, DataTable, Input, Reparto, Select, TarjetaResumen } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { TIPOS_PEDIDO, type TipoPedido } from '@/lib/pedidos';

interface Pago {
    metodo: string;
    monto: string;
}

interface Pedido {
    id: number;
    tipo: TipoPedido;
    estado: 'pagado' | 'anulado';
    total: string;
    descuento: string;
    propina: string;
    envio: string;
    cliente_nombre: string | null;
    created_at: string;
    cobrado_en: string | null;
    items_count?: number;
    mesa?: { numero: string } | null;
    user?: { name: string } | null;
    pagos?: Pago[] | null;
    comprobantes?: { serie: string; numero: number }[] | null;
}

interface Resumen {
    vendido: string;
    pedidos: number;
    anulados: number;
    promedio: string;
    propinas: string;
    por_metodo: Record<string, string>;
}

interface Filtros {
    desde: string;
    hasta: string;
    tipo: string;
    estado: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    filtros: Filtros;
    pedidos: Pedido[];
    resumen: Resumen;
}

const METODOS: Record<string, { nombre: string; color: string }> = {
    efectivo: { nombre: 'Efectivo', color: '#1baf7a' },
    tarjeta: { nombre: 'Tarjeta', color: '#2a78d6' },
    yape: { nombre: 'Yape', color: '#7c3aed' },
    plin: { nombre: 'Plin', color: '#0ea5e9' },
    transferencia: { nombre: 'Transferencia', color: '#eda100' },
    credito: { nombre: 'Crédito', color: '#eb6834' },
};

const soles = (v: string | number) => `S/ ${Number(v || 0).toFixed(2)}`;
const porPagar = (p: Pedido) => Number(p.total) - Number(p.descuento) + Number(p.envio) + Number(p.propina);
const hora = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

export default function VentasIndex({ sucursal, sucursales, filtros, pedidos, resumen }: Props) {
    const [f, setF] = useState(filtros);

    const hoy = () => new Date().toLocaleDateString('en-CA', { timeZone: 'America/Lima' });
    const filtrosPuestos =
        (f.desde !== hoy() || f.hasta !== hoy() ? 1 : 0) + (f.tipo !== '' ? 1 : 0) + (f.estado !== '' ? 1 : 0);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== ''));
        router.get(`/sucursales/${sucursal.id}/ventas`, query, { preserveState: true, preserveScroll: true });
    }

    const columnas = [
        {
            key: 'id',
            label: 'Pedido',
            render: (p: Pedido) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <Receipt className="h-4 w-4 shrink-0 text-primary-600" />#{p.id}
                </span>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (p: Pedido) => <span className="whitespace-nowrap">{hora(p.cobrado_en ?? p.created_at)}</span>,
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (p: Pedido) => TIPOS_PEDIDO[p.tipo],
            render: (p: Pedido) => <span className="whitespace-nowrap">{TIPOS_PEDIDO[p.tipo]}</span>,
        },
        {
            key: 'mesa',
            label: 'Mesa / Cliente',
            getSearchValue: (p: Pedido) => (p.mesa ? `Mesa ${p.mesa.numero}` : (p.cliente_nombre ?? '')),
            render: (p: Pedido) => (
                <span className="whitespace-nowrap">{p.mesa ? `Mesa ${p.mesa.numero}` : p.cliente_nombre}</span>
            ),
        },
        {
            key: 'user',
            label: 'Atendió',
            getSearchValue: (p: Pedido) => p.user?.name ?? '',
            render: (p: Pedido) => <span className="whitespace-nowrap">{p.user?.name}</span>,
        },
        { key: 'items_count', label: 'Platos', align: 'right', render: (p: Pedido) => p.items_count ?? 0 },
        {
            key: 'pago',
            label: 'Pago',
            getSearchValue: (p: Pedido) => (p.pagos ?? []).map((x) => METODOS[x.metodo]?.nombre).join(', '),
            render: (p: Pedido) => (
                <span className="whitespace-nowrap">
                    {[...new Set((p.pagos ?? []).map((x) => METODOS[x.metodo]?.nombre ?? x.metodo))].join(', ') || '—'}
                </span>
            ),
        },
        {
            key: 'comprobante',
            label: 'Comprobante',
            getSearchValue: (p: Pedido) => (p.comprobantes ?? []).map((c) => `${c.serie}-${c.numero}`).join(', '),
            render: (p: Pedido) => (
                <span className="whitespace-nowrap">
                    {(p.comprobantes ?? []).map((c) => `${c.serie}-${c.numero}`)[0] ?? '—'}
                </span>
            ),
        },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            render: (p: Pedido) => (
                <span className={p.estado === 'anulado' ? 'text-warm-400 line-through' : 'font-semibold'}>
                    {soles(porPagar(p))}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (p: Pedido) => (p.estado === 'pagado' ? 'Cobrado' : 'Cancelado'),
            render: (p: Pedido) =>
                p.estado === 'pagado' ? <Badge variant="green">Cobrado</Badge> : <Badge variant="red">Cancelado</Badge>,
        },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Pedido) => (
                <Link
                    href={`/pedidos/${p.id}`}
                    aria-label="Ver pedido"
                    title="Ver pedido"
                    className={claseAccion('ver')}
                >
                    <Eye className="h-4 w-4" />
                </Link>
            ),
        },
    ];

    const metodos = Object.entries(resumen.por_metodo);

    return (
        <AppLayout title="Historial de ventas">
            <Head title="Historial de ventas" />
            <PageHeader
                title={`Historial de ventas · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <div className="w-48">
                            <Select
                                value={sucursal.id}
                                icon={null}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    router.get(`/sucursales/${e.target.value}/ventas`, {
                                        desde: f.desde,
                                        hasta: f.hasta,
                                    })
                                }
                                options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                            />
                        </div>
                    )
                }
            />

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen
                            label="Vendido"
                            valor={soles(resumen.vendido)}
                            icono={TrendingUp}
                            tono="modulo"
                        />
                        <TarjetaResumen label="Pedidos cobrados" valor={resumen.pedidos} icono={Receipt} tono="verde" />
                        <TarjetaResumen label="Ticket promedio" valor={soles(resumen.promedio)} icono={Wallet} />
                        <TarjetaResumen label="Propinas" valor={soles(resumen.propinas)} icono={Gift} tono="ambar" />
                        <TarjetaResumen label="Cancelados" valor={resumen.anulados} icono={Ban} tono="rojo" />
                        <Reparto
                            titulo="Por forma de pago"
                            formato={soles}
                            partes={metodos.map(([m, v]) => ({
                                nombre: METODOS[m]?.nombre ?? m,
                                valor: Number(v),
                                color: METODOS[m]?.color ?? '#94a3b8',
                            }))}
                        />
                    </>
                }
            >
                <DataTable
                    columns={columnas}
                    rows={pedidos}
                    searchPlaceholder="Buscar por pedido, mesa, cliente o mozo..."
                    filtrosExtraActivos={filtrosPuestos}
                    onRestablecerFiltrosExtra={() => buscar({ desde: hoy(), hasta: hoy(), tipo: '', estado: '' })}
                    filtrosExtra={
                        <>
                            <div className="grid grid-cols-2 gap-2">
                                <Input
                                    label="Desde"
                                    type="date"
                                    value={f.desde}
                                    max={f.hasta}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ desde: e.target.value })}
                                />
                                <Input
                                    label="Hasta"
                                    type="date"
                                    value={f.hasta}
                                    min={f.desde}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ hasta: e.target.value })}
                                />
                            </div>
                            <Select
                                label="Tipo de pedido"
                                value={f.tipo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ tipo: e.target.value })}
                                options={[
                                    { value: '', label: 'Todos' },
                                    ...Object.entries(TIPOS_PEDIDO).map(([value, label]) => ({ value, label })),
                                ]}
                            />
                            <Select
                                label="Estado del pedido"
                                value={f.estado}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ estado: e.target.value })}
                                options={[
                                    { value: '', label: 'Cobrados y cancelados' },
                                    { value: 'pagado', label: 'Solo cobrados' },
                                    { value: 'anulado', label: 'Solo cancelados' },
                                ]}
                            />
                        </>
                    }
                />
            </ConResumen>
        </AppLayout>
    );
}

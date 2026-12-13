import { Head, router } from '@inertiajs/react';
import {
    ArrowDownToLine,
    ArrowRightLeft,
    ArrowUpFromLine,
    History,
    PackageX,
    Scale,
    Soup,
    UtensilsCrossed,
} from 'lucide-react';
import PageHeader from '@/components/PageHeader';
import { Badge, ConResumen, DataTable, SearchSelect } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { cantidadTexto } from '@/lib/inventario';

interface Movimiento {
    id: number;
    insumo_id: number;
    pedido_id: number | null;
    tipo: 'entrada' | 'salida' | 'ajuste' | 'venta' | 'merma' | 'traslado' | 'produccion';
    cantidad: string;
    saldo: string;
    motivo: string | null;
    created_at: string;
    insumo?: { nombre: string; unidad: string } | null;
    user?: { name: string } | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    movimientos: Movimiento[];
    insumos: { id: number; nombre: string; unidad: string }[];
    filtro: { insumo: number };
}

const TIPOS: Record<
    Movimiento['tipo'],
    {
        label: string;
        plural: string;
        variant: 'green' | 'amber' | 'blue' | 'gray' | 'red';
        icono: unknown;
        tono: string;
        color: string;
    }
> = {
    entrada: {
        label: 'Entrada',
        plural: 'Entradas',
        variant: 'green',
        icono: ArrowDownToLine,
        tono: 'verde',
        color: '#0ca30c',
    },
    salida: {
        label: 'Salida',
        plural: 'Salidas',
        variant: 'amber',
        icono: ArrowUpFromLine,
        tono: 'ambar',
        color: '#eda100',
    },
    venta: {
        label: 'Venta',
        plural: 'Ventas',
        variant: 'gray',
        icono: UtensilsCrossed,
        tono: 'neutro',
        color: '#2a78d6',
    },
    ajuste: { label: 'Ajuste', plural: 'Ajustes', variant: 'blue', icono: Scale, tono: 'neutro', color: '#7c3aed' },
    merma: { label: 'Merma', plural: 'Mermas', variant: 'red', icono: PackageX, tono: 'rojo', color: '#d03b3b' },
    traslado: {
        label: 'Traslado',
        plural: 'Traslados',
        variant: 'blue',
        icono: ArrowRightLeft,
        tono: 'neutro',
        color: '#0891b2',
    },
    produccion: {
        label: 'Producción',
        plural: 'Producciones',
        variant: 'amber',
        icono: Soup,
        tono: 'ambar',
        color: '#c2410c',
    },
};

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

export default function KardexIndex({ sucursal, sucursales, movimientos, insumos, filtro }: Props) {
    const ir = (sucursalId: number, insumo: number) =>
        router.get(`/sucursales/${sucursalId}/kardex`, insumo ? { insumo } : {}, { preserveScroll: true });

    const total = movimientos.length;
    const tipos = Object.keys(TIPOS) as Movimiento['tipo'][];
    const contar = (t: Movimiento['tipo']) => movimientos.filter((m) => m.tipo === t).length;
    const cifras = {
        tarjetas: [
            { label: 'Movimientos', valor: total, icono: History, tono: 'modulo', todas: true },
            ...tipos.map((t) => ({
                label: TIPOS[t].plural,
                valor: contar(t),
                icono: TIPOS[t].icono,
                tono: TIPOS[t].tono,
                filtro: (m: Movimiento) => m.tipo === t,
                parte: total ? contar(t) / total : 0,
            })),
        ],
        reparto: {
            titulo: 'Por tipo',
            formato: String,
            partes: tipos.map((t) => ({ nombre: TIPOS[t].plural, valor: contar(t), color: TIPOS[t].color })),
        },
    };

    const columnas = [
        {
            key: 'created_at',
            label: 'Fecha',
            render: (m: Movimiento) => <span className="whitespace-nowrap">{fecha(m.created_at)}</span>,
        },
        {
            key: 'insumo',
            label: 'Insumo',
            getSearchValue: (m: Movimiento) => m.insumo?.nombre ?? '',
            render: (m: Movimiento) => <span className="whitespace-nowrap">{m.insumo?.nombre}</span>,
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (m: Movimiento) => TIPOS[m.tipo].label,
            render: (m: Movimiento) => <Badge variant={TIPOS[m.tipo].variant}>{TIPOS[m.tipo].label}</Badge>,
        },
        {
            key: 'cantidad',
            label: 'Cantidad',
            align: 'right',
            render: (m: Movimiento) => (
                <span
                    className={cn(
                        'whitespace-nowrap font-semibold',
                        Number(m.cantidad) < 0 ? 'text-red-600' : 'text-emerald-600',
                    )}
                >
                    {Number(m.cantidad) > 0 ? '+' : ''}
                    {cantidadTexto(m.cantidad)} {m.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'saldo',
            label: 'Saldo',
            align: 'right',
            render: (m: Movimiento) => (
                <span className="whitespace-nowrap">
                    {cantidadTexto(m.saldo)} {m.insumo?.unidad}
                </span>
            ),
        },
        {
            key: 'motivo',
            label: 'Motivo',
            getSearchValue: (m: Movimiento) => m.motivo ?? '',
            render: (m: Movimiento) =>
                m.pedido_id ? (
                    <a href={`/pedidos/${m.pedido_id}`} className="text-primary-700 hover:underline">
                        {m.motivo}
                    </a>
                ) : (
                    (m.motivo ?? '—')
                ),
        },
        {
            key: 'user',
            label: 'Usuario',
            getSearchValue: (m: Movimiento) => m.user?.name ?? '',
            render: (m: Movimiento) => <span className="whitespace-nowrap">{m.user?.name ?? '—'}</span>,
        },
    ];

    return (
        <AppLayout title="Kardex">
            <Head title="Kardex" />
            <PageHeader
                title={`Kardex · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => ir(id, filtro.insumo)}
                        />
                    )
                }
            />
            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={movimientos}
                    searchPlaceholder="Buscar en el kardex..."
                    filtrosExtraActivos={filtro.insumo ? 1 : 0}
                    onRestablecerFiltrosExtra={() => filtro.insumo && ir(sucursal.id, 0)}
                    filtrosExtra={
                        <SearchSelect
                            label="Insumo"
                            value={filtro.insumo || ''}
                            onChange={(id: number) => ir(sucursal.id, Number(id) || 0)}
                            placeholder="Todos los insumos"
                            options={[
                                { value: 0, label: 'Todos los insumos' },
                                ...insumos.map((i) => ({ value: i.id, label: i.nombre, detalle: i.unidad })),
                            ]}
                        />
                    }
                />
            </ConResumen>
        </AppLayout>
    );
}

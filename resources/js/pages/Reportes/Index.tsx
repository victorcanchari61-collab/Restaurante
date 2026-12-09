import { Head, router } from '@inertiajs/react';
import { HandCoins, Receipt, Scale, ShoppingCart, TrendingUp } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Button, Card, Input, Reparto, Select, TarjetaResumen } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { CATEGORIAS_GASTO, METODOS, soles } from '@/lib/compras';

interface Fila {
    nombre: string;
    cantidad: number;
    monto: string;
}

interface Reporte {
    desde: string;
    hasta: string;
    vendido: string;
    pedidos: number;
    promedio: string;
    descuentos: string;
    propinas: string;
    comprado: string;
    gastado: string;
    resultado: string;
    por_dia: { fecha: string; vendido: string; pedidos: number }[];
    productos: Fila[];
    meseros: Fila[];
    tipos: Fila[];
    metodos: Fila[];
    categorias: Fila[];
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    reporte: Reporte;
    hoy: string;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#e11d48', '#0891b2', '#94a3b8'];
const TIPOS: Record<string, string> = { mesa: 'En mesa', llevar: 'Para llevar', delivery: 'Delivery' };
const corta = (f: string) => `${f.slice(8, 10)}/${f.slice(5, 7)}`;

function sumarDias(fecha: string, dias: number) {
    const d = new Date(`${fecha}T12:00:00`);
    d.setDate(d.getDate() + dias);
    return d.toISOString().slice(0, 10);
}

function periodos(hoy: string) {
    const mes = `${hoy.slice(0, 7)}-01`;
    const finPasado = sumarDias(mes, -1);
    return [
        { label: 'Hoy', desde: hoy, hasta: hoy },
        { label: '7 días', desde: sumarDias(hoy, -6), hasta: hoy },
        { label: 'Este mes', desde: mes, hasta: hoy },
        { label: 'Mes pasado', desde: `${finPasado.slice(0, 7)}-01`, hasta: finPasado },
    ];
}

const partes = (filas: Fila[], nombre: (n: string) => string = (n) => n) =>
    filas.map((f, i) => ({ nombre: nombre(f.nombre), valor: Number(f.monto), color: COLORES[i % COLORES.length] }));

export default function ReportesIndex({ sucursal, sucursales, reporte, hoy }: Props) {
    const [desde, setDesde] = useState(reporte.desde);
    const [hasta, setHasta] = useState(reporte.hasta);
    const base = `/sucursales/${sucursal.id}/reportes`;

    function ver(d: string, h: string) {
        setDesde(d);
        setHasta(h);
        router.get(base, { desde: d, hasta: h }, { preserveScroll: true, preserveState: true });
    }

    const resultado = Number(reporte.resultado);
    const maximo = Math.max(1, ...reporte.por_dia.map((d) => Number(d.vendido)));
    const topProducto = Math.max(1, ...reporte.productos.map((p) => Number(p.monto)));

    return (
        <AppLayout title="Reportes">
            <Head title="Reportes" />
            <PageHeader
                title={`Reportes · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <div className="w-48">
                            <Select
                                value={sucursal.id}
                                icon={null}
                                aria-label="Sucursal"
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    router.get(`/sucursales/${e.target.value}/reportes`, { desde, hasta })
                                }
                                options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                            />
                        </div>
                    )
                }
            />

            <div className="mb-4 flex flex-wrap items-end gap-2">
                {periodos(hoy).map((p) => (
                    <button
                        key={p.label}
                        type="button"
                        onClick={() => ver(p.desde, p.hasta)}
                        className={cn(
                            'cursor-pointer rounded-lg border px-3 py-2 text-sm font-semibold transition',
                            reporte.desde === p.desde && reporte.hasta === p.hasta
                                ? 'border-primary-600 bg-primary-50 text-primary-700'
                                : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                        )}
                    >
                        {p.label}
                    </button>
                ))}
                <div className="w-40">
                    <Input
                        type="date"
                        aria-label="Desde"
                        max={hoy}
                        value={desde}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => setDesde(e.target.value)}
                    />
                </div>
                <div className="w-40">
                    <Input
                        type="date"
                        aria-label="Hasta"
                        max={hoy}
                        value={hasta}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => setHasta(e.target.value)}
                    />
                </div>
                <Button variant="secondary" onClick={() => ver(desde, hasta)} disabled={!desde || !hasta}>
                    Ver
                </Button>
            </div>

            <div className="mb-4 grid grid-cols-2 gap-2.5 md:grid-cols-3 xl:grid-cols-5">
                <TarjetaResumen label="Vendido" valor={soles(reporte.vendido)} icono={TrendingUp} tono="modulo" />
                <TarjetaResumen
                    label={`${reporte.pedidos} pedidos · ticket promedio`}
                    valor={soles(reporte.promedio)}
                    icono={Receipt}
                    tono="neutro"
                />
                <TarjetaResumen label="Comprado" valor={soles(reporte.comprado)} icono={ShoppingCart} tono="ambar" />
                <TarjetaResumen label="Gastado" valor={soles(reporte.gastado)} icono={HandCoins} tono="ambar" />
                <TarjetaResumen
                    label="Resultado"
                    valor={soles(reporte.resultado)}
                    icono={Scale}
                    tono={resultado >= 0 ? 'verde' : 'rojo'}
                />
            </div>

            <Card title="Ventas por día" className="mb-4">
                <div className="flex h-48 items-end gap-1 overflow-x-auto">
                    {reporte.por_dia.map((d) => {
                        const v = Number(d.vendido);
                        return (
                            <div
                                key={d.fecha}
                                className="group flex h-full min-w-5 flex-1 flex-col items-center justify-end gap-1"
                                title={`${corta(d.fecha)}: ${soles(v)} · ${d.pedidos} pedidos`}
                            >
                                <div
                                    className="w-full rounded-t bg-primary-600/80 transition group-hover:bg-primary-600"
                                    style={{ height: `${(v / maximo) * 100}%`, minHeight: v > 0 ? 2 : 0 }}
                                />
                                {reporte.por_dia.length <= 31 && (
                                    <span className="text-[10px] text-warm-500 tabular-nums">
                                        {d.fecha.slice(8, 10)}
                                    </span>
                                )}
                            </div>
                        );
                    })}
                </div>
                <p className="mt-3 text-xs text-warm-500">
                    Descuentos {soles(reporte.descuentos)} · Propinas {soles(reporte.propinas)}
                </p>
            </Card>

            <div className="grid gap-4 lg:grid-cols-3">
                <Card title="Lo más vendido" className="lg:col-span-2">
                    {reporte.productos.length === 0 ? (
                        <p className="text-sm text-warm-500">Sin ventas en este periodo.</p>
                    ) : (
                        <ol className="space-y-2.5">
                            {reporte.productos.map((p, i) => (
                                <li key={p.nombre} className="text-sm">
                                    <div className="flex justify-between gap-3">
                                        <span className="truncate font-medium text-warm-900">
                                            {i + 1}. {p.nombre}
                                        </span>
                                        <span className="shrink-0 tabular-nums text-warm-700">
                                            {p.cantidad} u · <b>{soles(p.monto)}</b>
                                        </span>
                                    </div>
                                    <div className="mt-1 h-1.5 rounded-full bg-slate-100">
                                        <div
                                            className="h-full rounded-full bg-primary-600"
                                            style={{ width: `${(Number(p.monto) / topProducto) * 100}%` }}
                                        />
                                    </div>
                                </li>
                            ))}
                        </ol>
                    )}
                </Card>
                <div className="space-y-3">
                    <Reparto
                        titulo="Por método de pago"
                        formato={soles}
                        partes={partes(reporte.metodos, (m) => METODOS[m] ?? m)}
                    />
                    <Reparto
                        titulo="Por tipo de pedido"
                        formato={soles}
                        partes={partes(reporte.tipos, (t) => TIPOS[t] ?? t)}
                    />
                    <Reparto titulo="Por mesero" formato={soles} partes={partes(reporte.meseros)} />
                    <Reparto
                        titulo="Gastos por categoría"
                        formato={soles}
                        partes={partes(reporte.categorias, (c) => CATEGORIAS_GASTO[c] ?? c)}
                    />
                </div>
            </div>
        </AppLayout>
    );
}

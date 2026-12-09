import { Head, router } from '@inertiajs/react';
import { ArrowDownLeft, ArrowUpRight, PiggyBank, Scale } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Button, Card, Input, Reparto, Select, TarjetaResumen } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { CATEGORIAS_GASTO, METODOS, soles } from '@/lib/compras';

interface Fila {
    nombre: string;
    monto: string;
}

interface Flujo {
    desde: string;
    hasta: string;
    sucursal_id: number;
    entro: string;
    salio: string;
    neto: string;
    en_cuentas: string;
    por_dia: { fecha: string; entro: string; salio: string }[];
    entradas: Fila[];
    salidas: Fila[];
    sucursales: { nombre: string; entro: string; salio: string }[];
}

interface Props {
    flujo: Flujo;
    sucursales: { id: number; nombre: string }[];
    hoy: string;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#e11d48', '#0891b2', '#94a3b8'];
const SALIDAS: Record<string, string> = { compras: 'Pagos a proveedores', ...CATEGORIAS_GASTO };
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

const partes = (filas: Fila[], nombre: (n: string) => string) =>
    filas.map((f, i) => ({ nombre: nombre(f.nombre), valor: Number(f.monto), color: COLORES[i % COLORES.length] }));

export default function FlujoIndex({ flujo, sucursales, hoy }: Props) {
    const [desde, setDesde] = useState(flujo.desde);
    const [hasta, setHasta] = useState(flujo.hasta);

    function ver(d: string, h: string, sucursal = flujo.sucursal_id) {
        setDesde(d);
        setHasta(h);
        router.get(
            '/flujo',
            { desde: d, hasta: h, sucursal: sucursal || undefined },
            { preserveScroll: true, preserveState: true },
        );
    }

    const neto = Number(flujo.neto);
    const maximo = Math.max(1, ...flujo.por_dia.flatMap((d) => [Number(d.entro), Number(d.salio)]));

    return (
        <AppLayout title="Flujo de caja">
            <Head title="Flujo de caja" />
            <PageHeader
                title="Flujo de caja"
                actions={
                    sucursales.length > 1 && (
                        <div className="w-52">
                            <Select
                                value={flujo.sucursal_id}
                                icon={null}
                                aria-label="Sucursal"
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    ver(desde, hasta, Number(e.target.value))
                                }
                                options={[
                                    { value: 0, label: 'Todas las sucursales' },
                                    ...sucursales.map((s) => ({ value: s.id, label: s.nombre })),
                                ]}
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
                            flujo.desde === p.desde && flujo.hasta === p.hasta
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

            <div className="mb-4 grid grid-cols-2 gap-2.5 xl:grid-cols-4">
                <TarjetaResumen
                    label="Entró (ventas cobradas)"
                    valor={soles(flujo.entro)}
                    icono={ArrowDownLeft}
                    tono="verde"
                />
                <TarjetaResumen
                    label="Salió (proveedores y gastos)"
                    valor={soles(flujo.salio)}
                    icono={ArrowUpRight}
                    tono="rojo"
                />
                <TarjetaResumen
                    label="Neto"
                    valor={soles(flujo.neto)}
                    icono={Scale}
                    tono={neto >= 0 ? 'modulo' : 'rojo'}
                />
                <TarjetaResumen
                    label="Hoy en bancos y billeteras"
                    valor={soles(flujo.en_cuentas)}
                    icono={PiggyBank}
                    tono="neutro"
                />
            </div>

            <Card title="Entradas y salidas por día" className="mb-4">
                <div className="flex h-48 items-end gap-1.5 overflow-x-auto">
                    {flujo.por_dia.map((d) => (
                        <div
                            key={d.fecha}
                            className="flex h-full min-w-6 flex-1 flex-col items-center justify-end gap-1"
                            title={`${corta(d.fecha)} · entró ${soles(d.entro)} · salió ${soles(d.salio)}`}
                        >
                            <div className="flex h-full w-full items-end justify-center gap-0.5">
                                <div
                                    className="w-1/2 rounded-t bg-emerald-500"
                                    style={{ height: `${(Number(d.entro) / maximo) * 100}%` }}
                                />
                                <div
                                    className="w-1/2 rounded-t bg-rose-500"
                                    style={{ height: `${(Number(d.salio) / maximo) * 100}%` }}
                                />
                            </div>
                            {flujo.por_dia.length <= 31 && (
                                <span className="text-[10px] text-warm-500 tabular-nums">{d.fecha.slice(8, 10)}</span>
                            )}
                        </div>
                    ))}
                </div>
                <p className="mt-3 flex gap-4 text-xs text-warm-500">
                    <span className="inline-flex items-center gap-1.5">
                        <span className="size-2.5 rounded-sm bg-emerald-500" /> Entró
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <span className="size-2.5 rounded-sm bg-rose-500" /> Salió
                    </span>
                </p>
            </Card>

            <div className="grid gap-4 lg:grid-cols-3">
                <Reparto
                    titulo="Entradas por método"
                    formato={soles}
                    partes={partes(flujo.entradas, (m) => METODOS[m] ?? m)}
                />
                <Reparto
                    titulo="Salidas por concepto"
                    formato={soles}
                    partes={partes(flujo.salidas, (s) => SALIDAS[s] ?? s)}
                />
                <Card title="Por sucursal">
                    <table className="w-full text-sm">
                        <thead>
                            <tr className="text-left text-xs text-warm-500">
                                <th className="pb-2 font-semibold">Sucursal</th>
                                <th className="pb-2 text-right font-semibold">Entró</th>
                                <th className="pb-2 text-right font-semibold">Salió</th>
                                <th className="pb-2 text-right font-semibold">Neto</th>
                            </tr>
                        </thead>
                        <tbody>
                            {flujo.sucursales.map((s) => {
                                const n = Number(s.entro) - Number(s.salio);
                                return (
                                    <tr key={s.nombre} className="border-t border-slate-100">
                                        <td className="py-1.5 font-medium text-warm-900">{s.nombre}</td>
                                        <td className="py-1.5 text-right tabular-nums">{soles(s.entro)}</td>
                                        <td className="py-1.5 text-right tabular-nums">{soles(s.salio)}</td>
                                        <td
                                            className={cn(
                                                'py-1.5 text-right font-semibold tabular-nums',
                                                n < 0 && 'text-rose-700',
                                            )}
                                        >
                                            {soles(n)}
                                        </td>
                                    </tr>
                                );
                            })}
                        </tbody>
                    </table>
                </Card>
            </div>
        </AppLayout>
    );
}

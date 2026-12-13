import { Head, router, useForm } from '@inertiajs/react';
import {
    Building2,
    CalendarClock,
    CalendarDays,
    ChevronLeft,
    ChevronRight,
    ListChecks,
    Pencil,
    Receipt,
    Soup,
    Target,
    Trash2,
    TrendingUp,
    Trophy,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Button, Card, ConResumen, DataTable, Input, Modal, Tabs, TarjetaResumen } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Meta {
    id: number;
    mes: string;
    monto: string;
    ticket_objetivo: string | null;
    pesos: number[] | null;
}

interface Dia {
    fecha: string;
    meta: string | null;
    vendido: string;
    pedidos: number;
}

interface Avance {
    sucursal_id: number;
    sucursal: string;
    mes: string;
    meta: Meta | null;
    vendido: string;
    pedidos: number;
    ticket: string;
    cumplimiento: string | null;
    meta_a_la_fecha: string | null;
    ritmo: string | null;
    proyeccion: string | null;
    proyeccion_cumplimiento: string | null;
    faltante: string | null;
    necesario_por_dia: string | null;
    dias_mes: number;
    dias_transcurridos: number;
    dias_restantes: number;
    dias: Dia[];
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    mes: string;
    mes_actual: string;
    avance: Avance;
    ranking: Avance[];
    metas: Meta[];
    food_cost: { objetivo: string; carta: string | null };
}

const DIAS_SEMANA = ['Lu', 'Ma', 'Mi', 'Ju', 'Vi', 'Sá', 'Do'];
const PESOS_SUGERIDOS = ['10', '10', '12', '14', '18', '20', '16'];

const nombreMes = (mes: string) =>
    new Date(`${mes}-15T12:00:00`).toLocaleDateString('es-PE', { month: 'long', year: 'numeric' });
const moverMes = (mes: string, n: number) => {
    const d = new Date(`${mes}-15T12:00:00`);
    d.setMonth(d.getMonth() + n);
    return d.toISOString().slice(0, 7);
};
const pct = (v: string | null) => (v === null ? '—' : `${Number(v).toFixed(1)}%`);
const diaCorto = (f: string) =>
    new Date(`${f}T12:00:00`).toLocaleDateString('es-PE', { weekday: 'short', day: '2-digit', month: '2-digit' });

function Progreso({ valor, marca }: { valor: number | null; marca?: number | null }) {
    const ancho = Math.min(100, Math.max(0, valor ?? 0));
    return (
        <div className="relative h-2.5 min-w-24 rounded-full bg-slate-100">
            <div
                className={cn(
                    'h-full rounded-full',
                    (valor ?? 0) >= 100 ? 'bg-emerald-500' : (valor ?? 0) >= 70 ? 'bg-primary-600' : 'bg-amber-500',
                )}
                style={{ width: `${ancho}%` }}
            />
            {marca !== null && marca !== undefined && (
                <span
                    title="Lo que tocaba llevar a la fecha"
                    className="absolute -top-1 h-4.5 w-0.5 bg-slate-700"
                    style={{ left: `${Math.min(100, Math.max(0, marca))}%` }}
                />
            )}
        </div>
    );
}

const formVacio = { mes: '', monto: '', ticket_objetivo: '', por_dia: false, pesos: PESOS_SUGERIDOS };

export default function MetasIndex({
    sucursal,
    sucursales,
    mes,
    mes_actual,
    avance,
    ranking,
    metas,
    food_cost,
}: Props) {
    const puede = usePermisos();
    const [tab, setTab] = useState('avance');
    const [abierto, setAbierto] = useState(false);
    const [editando, setEditando] = useState<Meta | null>(null);
    const [eliminando, setEliminando] = useState<Meta | null>(null);
    const form = useForm(formVacio);
    const base = `/sucursales/${sucursal.id}/metas`;
    const meta = avance.meta;

    function irA(nuevo: string) {
        router.get(base, nuevo === mes_actual ? {} : { mes: nuevo }, { preserveState: true, preserveScroll: true });
    }

    function abrir(m: Meta | null) {
        setEditando(m);
        form.clearErrors();
        form.setData(
            m
                ? {
                      mes: m.mes,
                      monto: m.monto,
                      ticket_objetivo: m.ticket_objetivo ?? '',
                      por_dia: m.pesos !== null,
                      pesos: (m.pesos ?? PESOS_SUGERIDOS).map(String),
                  }
                : { ...formVacio, mes },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            mes: d.mes,
            monto: d.monto,
            ticket_objetivo: d.ticket_objetivo === '' ? null : d.ticket_objetivo,
            pesos: d.por_dia ? d.pesos.map((p) => Number(p || 0)) : [],
        }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/metas/${editando.id}`, opciones);
        else form.post(base, opciones);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/metas/${eliminando.id}`, { preserveScroll: true, onSuccess: () => setEliminando(null) });
    }

    const errores = form.errors as Record<string, string | undefined>;
    const cumplimiento = avance.cumplimiento === null ? null : Number(avance.cumplimiento);
    const marca =
        meta && avance.meta_a_la_fecha !== null ? (Number(avance.meta_a_la_fecha) / Number(meta.monto)) * 100 : null;
    const ticketObjetivo = meta?.ticket_objetivo ?? null;
    const enEsteMes = mes === mes_actual;

    const selectorMes = (
        <div className="flex items-end gap-2">
            <Button variant="secondary" aria-label="Mes anterior" onClick={() => irA(moverMes(mes, -1))}>
                <ChevronLeft className="h-4 w-4" />
            </Button>
            <div className="flex-1">
                <Input
                    label="Mes"
                    type="month"
                    value={mes}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => e.target.value && irA(e.target.value)}
                />
            </div>
            <Button variant="secondary" aria-label="Mes siguiente" onClick={() => irA(moverMes(mes, 1))}>
                <ChevronRight className="h-4 w-4" />
            </Button>
            <Button variant="secondary" disabled={enEsteMes} onClick={() => irA(mes_actual)}>
                Este mes
            </Button>
        </div>
    );
    const filtroMes = {
        filtrosExtra: selectorMes,
        filtrosExtraActivos: enEsteMes ? 0 : 1,
        onRestablecerFiltrosExtra: () => !enEsteMes && irA(mes_actual),
    };

    let acumulado = 0;
    let metaAcumulada = 0;
    const filasDias = avance.dias.map((d) => {
        acumulado += Number(d.vendido);
        metaAcumulada += Number(d.meta ?? 0);
        return { ...d, acumulado, meta_acumulada: metaAcumulada };
    });
    type FilaDia = (typeof filasDias)[number];

    const columnasDias = [
        {
            key: 'fecha',
            label: 'Día',
            render: (d: FilaDia) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <CalendarDays className="h-4 w-4 shrink-0 text-primary-600" />
                    {diaCorto(d.fecha)}
                </span>
            ),
        },
        {
            key: 'meta',
            label: 'Meta del día',
            align: 'right',
            render: (d: FilaDia) => (d.meta === null ? '—' : soles(d.meta)),
        },
        { key: 'pedidos', label: 'Pedidos', align: 'right' },
        {
            key: 'vendido',
            label: 'Vendido',
            align: 'right',
            render: (d: FilaDia) => {
                const v = Number(d.vendido);
                const ok = d.meta !== null && v >= Number(d.meta);
                return <b className={cn(d.meta !== null && v > 0 && (ok ? 'text-emerald-700' : ''))}>{soles(v)}</b>;
            },
        },
        {
            key: 'acumulado',
            label: 'Acumulado',
            align: 'right',
            render: (d: FilaDia) => (
                <span className="whitespace-nowrap">
                    {soles(d.acumulado)}
                    {meta && <span className="text-xs text-warm-500"> / {soles(d.meta_acumulada)}</span>}
                </span>
            ),
        },
    ];

    const columnasRanking = [
        {
            key: 'puesto',
            label: 'Puesto',
            render: (a: Avance) => <b>{ranking.indexOf(a) + 1}</b>,
        },
        {
            key: 'sucursal',
            label: 'Sucursal',
            render: (a: Avance) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <Building2 className="h-4 w-4 shrink-0 text-primary-600" />
                    {a.sucursal}
                </span>
            ),
        },
        { key: 'vendido', label: 'Vendido', align: 'right', render: (a: Avance) => soles(a.vendido) },
        {
            key: 'meta',
            label: 'Meta',
            align: 'right',
            getSortValue: (a: Avance) => Number(a.meta?.monto ?? 0),
            render: (a: Avance) => (a.meta ? soles(a.meta.monto) : <span className="text-warm-400">Sin meta</span>),
        },
        {
            key: 'cumplimiento',
            label: 'Cumplimiento',
            getSortValue: (a: Avance) => Number(a.cumplimiento ?? -1),
            render: (a: Avance) =>
                a.cumplimiento === null ? (
                    '—'
                ) : (
                    <span className="flex items-center gap-2">
                        <Progreso
                            valor={Number(a.cumplimiento)}
                            marca={
                                a.meta && a.meta_a_la_fecha !== null
                                    ? (Number(a.meta_a_la_fecha) / Number(a.meta.monto)) * 100
                                    : null
                            }
                        />
                        <b className="w-14 text-right tabular-nums">{pct(a.cumplimiento)}</b>
                    </span>
                ),
        },
        {
            key: 'proyeccion_cumplimiento',
            label: 'Proyección',
            align: 'right',
            getSortValue: (a: Avance) => Number(a.proyeccion_cumplimiento ?? -1),
            render: (a: Avance) =>
                a.proyeccion === null ? '—' : `${soles(a.proyeccion)} · ${pct(a.proyeccion_cumplimiento)}`,
        },
        { key: 'ticket', label: 'Ticket prom.', align: 'right', render: (a: Avance) => soles(a.ticket) },
    ];

    const columnasMetas = [
        {
            key: 'mes',
            label: 'Mes',
            render: (m: Meta) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900 capitalize">
                    <Target className="h-4 w-4 shrink-0 text-primary-600" />
                    {nombreMes(m.mes)}
                </span>
            ),
        },
        { key: 'monto', label: 'Meta', align: 'right', render: (m: Meta) => <b>{soles(m.monto)}</b> },
        {
            key: 'ticket_objetivo',
            label: 'Ticket objetivo',
            align: 'right',
            render: (m: Meta) => (m.ticket_objetivo ? soles(m.ticket_objetivo) : '—'),
        },
        {
            key: 'pesos',
            label: 'Reparto',
            render: (m: Meta) =>
                m.pesos ? (
                    <span className="text-xs whitespace-nowrap text-warm-600">
                        {m.pesos.map((p, i) => `${DIAS_SEMANA[i]} ${p}`).join(' · ')}
                    </span>
                ) : (
                    'Parejo'
                ),
        },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            actions: (m: Meta) => (
                <>
                    {puede('meta.edit') && (
                        <button
                            type="button"
                            aria-label="Editar meta"
                            title="Editar meta"
                            className={claseAccion('editar')}
                            onClick={() => abrir(m)}
                        >
                            <Pencil />
                        </button>
                    )}
                    {puede('meta.delete') && (
                        <button
                            type="button"
                            aria-label="Eliminar meta"
                            title="Eliminar meta"
                            className={claseAccion('eliminar')}
                            onClick={() => setEliminando(m)}
                        >
                            <Trash2 />
                        </button>
                    )}
                </>
            ),
        },
    ];

    return (
        <AppLayout title="Metas de venta">
            <Head title="Metas de venta" />
            <PageHeader
                title={`Metas de venta · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/metas`, enEsteMes ? {} : { mes })}
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'avance', label: 'Avance', icon: TrendingUp },
                        { key: 'ranking', label: 'Ranking', icon: Trophy, badge: ranking.length || undefined },
                        { key: 'metas', label: 'Metas', icon: ListChecks, badge: metas.length || undefined },
                    ]}
                    value={tab}
                    onChange={setTab}
                    extra={puede('meta.create') && <CreateButton onClick={() => abrir(null)}>Nueva meta</CreateButton>}
                />
            </div>

            {tab === 'avance' && (
                <ConResumen
                    key="avance"
                    tarjetas={
                        <>
                            <TarjetaResumen
                                label={meta ? `Vendido de ${soles(meta.monto)}` : 'Vendido'}
                                valor={soles(avance.vendido)}
                                icono={TrendingUp}
                                tono="modulo"
                                parte={cumplimiento === null ? undefined : cumplimiento / 100}
                            />
                            <TarjetaResumen
                                label={
                                    avance.proyeccion_cumplimiento === null
                                        ? 'Proyección al cierre'
                                        : `Proyección · ${pct(avance.proyeccion_cumplimiento)}`
                                }
                                valor={avance.proyeccion === null ? '—' : soles(avance.proyeccion)}
                                icono={Target}
                                tono={
                                    avance.proyeccion_cumplimiento === null
                                        ? 'neutro'
                                        : Number(avance.proyeccion_cumplimiento) >= 100
                                          ? 'verde'
                                          : 'ambar'
                                }
                            />
                            <TarjetaResumen
                                label={`Falta · ${avance.dias_restantes} días restantes`}
                                valor={
                                    avance.necesario_por_dia === null
                                        ? avance.faltante === null
                                            ? '—'
                                            : soles(avance.faltante)
                                        : `${soles(avance.necesario_por_dia)} / día`
                                }
                                icono={CalendarClock}
                                tono={avance.faltante !== null && Number(avance.faltante) === 0 ? 'verde' : 'neutro'}
                            />
                            <TarjetaResumen
                                label={
                                    ticketObjetivo
                                        ? `Ticket promedio · objetivo ${soles(ticketObjetivo)}`
                                        : 'Ticket promedio'
                                }
                                valor={soles(avance.ticket)}
                                icono={Receipt}
                                tono={
                                    ticketObjetivo === null
                                        ? 'neutro'
                                        : Number(avance.ticket) >= Number(ticketObjetivo)
                                          ? 'verde'
                                          : 'rojo'
                                }
                            />
                            <TarjetaResumen
                                label={`Food cost de la carta · objetivo ${Number(food_cost.objetivo)}%`}
                                valor={food_cost.carta === null ? '—' : pct(food_cost.carta)}
                                icono={Soup}
                                tono={
                                    food_cost.carta === null
                                        ? 'neutro'
                                        : Number(food_cost.carta) <= Number(food_cost.objetivo)
                                          ? 'verde'
                                          : 'rojo'
                                }
                            />
                        </>
                    }
                >
                    {meta ? (
                        <Card className="mb-4">
                            <div className="mb-2 flex flex-wrap items-baseline justify-between gap-2">
                                <p className="text-sm font-semibold text-warm-900 capitalize">{nombreMes(mes)}</p>
                                <p className="text-sm text-warm-600">
                                    Cumplimiento <b className="text-warm-900">{pct(avance.cumplimiento)}</b>
                                    {avance.ritmo !== null && (
                                        <>
                                            {' '}
                                            · ritmo <b className="text-warm-900">{pct(avance.ritmo)}</b> de lo esperado
                                            a la fecha
                                        </>
                                    )}
                                </p>
                            </div>
                            <Progreso valor={cumplimiento} marca={marca} />
                        </Card>
                    ) : (
                        <div className="mb-4">
                            <Alert variant="info">
                                Sin meta para <span className="capitalize">{nombreMes(mes)}</span>.
                            </Alert>
                        </div>
                    )}
                    <DataTable
                        keyField="fecha"
                        columns={columnasDias}
                        rows={filasDias}
                        searchable={false}
                        emptyMessage="Sin días"
                        {...filtroMes}
                    />
                </ConResumen>
            )}

            {tab === 'ranking' && (
                <DataTable
                    key="ranking"
                    keyField="sucursal_id"
                    columns={columnasRanking}
                    rows={ranking}
                    searchPlaceholder="Buscar sucursal..."
                    emptyMessage="Sin sucursales"
                    {...filtroMes}
                />
            )}

            {tab === 'metas' && (
                <DataTable
                    key="metas"
                    columns={columnasMetas}
                    rows={metas}
                    searchPlaceholder="Buscar mes..."
                    emptyMessage="Aún no hay metas"
                />
            )}

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar meta' : 'Nueva meta'}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-meta" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-meta" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Input
                        label="Mes"
                        type="month"
                        value={form.data.mes}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('mes', e.target.value)}
                        error={errores.mes}
                    />
                    <Input
                        label="Meta de venta (S/)"
                        type="number"
                        min="0"
                        step="0.01"
                        autoFocus
                        value={form.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('monto', e.target.value)}
                        error={errores.monto}
                    />
                    <Input
                        label="Ticket promedio objetivo (S/)"
                        opcional
                        type="number"
                        min="0"
                        step="0.01"
                        value={form.data.ticket_objetivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('ticket_objetivo', e.target.value)}
                        error={errores.ticket_objetivo}
                    />
                    <label className="mt-6 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.por_dia}
                            onChange={(e) => form.setData('por_dia', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Repartir por día de la semana
                    </label>
                    {form.data.por_dia && (
                        <div className="col-span-2">
                            <p className="mb-1 text-xs font-semibold text-warm-600">Peso de cada día</p>
                            <div className="grid grid-cols-7 gap-1.5">
                                {DIAS_SEMANA.map((d, i) => (
                                    <Input
                                        key={d}
                                        label={d}
                                        type="number"
                                        min="0"
                                        max="100"
                                        step="1"
                                        value={form.data.pesos[i]}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            form.setData(
                                                'pesos',
                                                form.data.pesos.map((p, j) => (j === i ? e.target.value : p)),
                                            )
                                        }
                                    />
                                ))}
                            </div>
                            {errores.pesos && <p className="mt-1 text-sm text-red-600">{errores.pesos}</p>}
                        </div>
                    )}
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar meta"
                size="sm"
                mensaje={<>¿Eliminar la meta de {eliminando ? nombreMes(eliminando.mes) : ''}?</>}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={eliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

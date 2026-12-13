import { Head, router } from '@inertiajs/react';
import { Frown, MessageSquareText, Smile, Star, Users } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, ConResumen, DataTable, Input, Select, Tabs, TarjetaResumen } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { TIPOS_PEDIDO, type TipoPedido } from '@/lib/pedidos';

interface Respuesta {
    id: number;
    pedido_id: number;
    puntaje: number;
    comida: number | null;
    atencion: number | null;
    rapidez: number | null;
    limpieza: number | null;
    comentario: string | null;
    nombre: string | null;
    contacto: string | null;
    created_at: string;
    mesa: string | null;
    tipo: TipoPedido | '';
    mozo: string | null;
    cajero: string | null;
}

interface Persona {
    nombre: string;
    respuestas: number;
    promedio: string | null;
    bajas: number;
}

interface Resumen {
    respuestas: number;
    promedio: string | null;
    satisfechos: string | null;
    bajas: number;
    cobrados: number;
    tasa: string | null;
    aspectos: { clave: string; nombre: string; respuestas: number; promedio: string | null }[];
    mozos: Persona[];
}

interface Filtros {
    desde: string;
    hasta: string;
    puntaje: string;
    comentario: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    filtros: Filtros;
    encuestas: Respuesta[];
    resumen: Resumen;
}

const PUNTAJE_BAJO = 2;
const ASPECTOS = [
    { clave: 'comida', corto: 'Comida' },
    { clave: 'atencion', corto: 'Atención' },
    { clave: 'rapidez', corto: 'Rapidez' },
    { clave: 'limpieza', corto: 'Limpieza' },
] as const;

const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const pct = (v: string | null) => (v === null ? '—' : `${Math.round(Number(v))}%`);
const nota = (v: string | null) => (v === null ? '—' : Number(v).toFixed(1));

function Estrellas({ n }: { n: number }) {
    return (
        <span className="inline-flex" aria-label={`${n} de 5`}>
            {[1, 2, 3, 4, 5].map((i) => (
                <Star
                    key={i}
                    className={cn('h-3.5 w-3.5', i <= n ? 'fill-amber-400 text-amber-400' : 'text-slate-300')}
                />
            ))}
        </span>
    );
}

function PorAspecto({ aspectos }: { aspectos: Resumen['aspectos'] }) {
    return (
        <figure className="col-span-full rounded-xl border border-edge bg-white p-3 shadow-sm">
            <figcaption className="mb-2.5 text-xs font-bold text-warm-900">Por aspecto</figcaption>
            <ul className="space-y-2">
                {aspectos.map((a) => (
                    <li key={a.clave} className="text-xs">
                        <div className="flex justify-between text-warm-700">
                            <span>{a.nombre}</span>
                            <span className="font-bold tabular-nums text-warm-900">{nota(a.promedio)}</span>
                        </div>
                        <div className="mt-1 h-1.5 rounded-full bg-slate-100">
                            <div
                                className="h-full rounded-full bg-amber-400"
                                style={{ width: `${(Number(a.promedio ?? 0) / 5) * 100}%` }}
                            />
                        </div>
                    </li>
                ))}
            </ul>
        </figure>
    );
}

export default function EncuestasIndex({ sucursal, sucursales, filtros, encuestas, resumen }: Props) {
    const [f, setF] = useState(filtros);
    const [tab, setTab] = useState('respuestas');
    const base = `/sucursales/${sucursal.id}/encuestas`;

    const inicioMes = () => {
        const hoy = new Date().toLocaleDateString('en-CA', { timeZone: 'America/Lima' });
        return { desde: `${hoy.slice(0, 7)}-01`, hasta: hoy };
    };
    const filtrosPuestos =
        (f.desde !== inicioMes().desde || f.hasta !== inicioMes().hasta ? 1 : 0) +
        (f.puntaje !== '' ? 1 : 0) +
        (f.comentario !== '' ? 1 : 0);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== ''));
        router.get(base, query, { preserveState: true, preserveScroll: true });
    }

    const columnas = [
        {
            key: 'puntaje',
            label: 'Calificación',
            getSearchValue: (r: Respuesta) => `${r.puntaje} estrellas`,
            render: (r: Respuesta) => (
                <span className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Star
                        className={cn(
                            'h-4 w-4 shrink-0',
                            r.puntaje <= PUNTAJE_BAJO ? 'text-rose-500' : 'fill-amber-400 text-amber-400',
                        )}
                    />
                    <Estrellas n={r.puntaje} />
                    {r.puntaje <= PUNTAJE_BAJO && <Badge variant="red">Baja</Badge>}
                </span>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (r: Respuesta) => <span className="whitespace-nowrap">{fecha(r.created_at)}</span>,
        },
        {
            key: 'pedido_id',
            label: 'Pedido',
            getSearchValue: (r: Respuesta) => `#${r.pedido_id} ${r.mesa ? `Mesa ${r.mesa}` : ''}`,
            render: (r: Respuesta) => (
                <span className="whitespace-nowrap">
                    #{r.pedido_id} · {r.mesa ? `Mesa ${r.mesa}` : r.tipo ? TIPOS_PEDIDO[r.tipo] : ''}
                </span>
            ),
        },
        {
            key: 'mozo',
            label: 'Mozo',
            getSearchValue: (r: Respuesta) => r.mozo ?? '',
            render: (r: Respuesta) => <span className="whitespace-nowrap">{r.mozo ?? '—'}</span>,
        },
        {
            key: 'cajero',
            label: 'Cajero',
            getSearchValue: (r: Respuesta) => r.cajero ?? '',
            render: (r: Respuesta) => <span className="whitespace-nowrap">{r.cajero ?? '—'}</span>,
        },
        {
            key: 'aspectos',
            label: 'Aspectos',
            render: (r: Respuesta) => (
                <span className="flex flex-wrap gap-x-2 text-xs whitespace-nowrap text-warm-600">
                    {ASPECTOS.filter((a) => r[a.clave] !== null).map((a) => (
                        <span key={a.clave}>
                            {a.corto} <b className="text-warm-900">{r[a.clave]}</b>
                        </span>
                    ))}
                    {ASPECTOS.every((a) => r[a.clave] === null) && '—'}
                </span>
            ),
        },
        {
            key: 'comentario',
            label: 'Comentario',
            getSearchValue: (r: Respuesta) => r.comentario ?? '',
            render: (r: Respuesta) => <span className="line-clamp-2 min-w-48 text-sm">{r.comentario ?? '—'}</span>,
        },
        {
            key: 'contacto',
            label: 'Cliente',
            getSearchValue: (r: Respuesta) => `${r.nombre ?? ''} ${r.contacto ?? ''}`,
            render: (r: Respuesta) => (
                <span className="whitespace-nowrap">
                    {r.nombre ?? '—'}
                    {r.contacto && <span className="block text-xs text-warm-500">{r.contacto}</span>}
                </span>
            ),
        },
    ];

    const columnasMozos = [
        {
            key: 'nombre',
            label: 'Mozo',
            render: (p: Persona) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <Users className="h-4 w-4 shrink-0 text-primary-600" />
                    {p.nombre}
                </span>
            ),
        },
        { key: 'respuestas', label: 'Respuestas', align: 'right' },
        {
            key: 'promedio',
            label: 'Promedio',
            align: 'right',
            getSortValue: (p: Persona) => Number(p.promedio ?? 0),
            render: (p: Persona) => <b>{nota(p.promedio)}</b>,
        },
        {
            key: 'bajas',
            label: 'Bajas',
            align: 'right',
            render: (p: Persona) => (p.bajas > 0 ? <span className="font-semibold text-rose-600">{p.bajas}</span> : 0),
        },
    ];

    const filtrosExtra = (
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
                label="Calificación"
                value={f.puntaje}
                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ puntaje: e.target.value })}
                options={[
                    { value: '', label: 'Todas' },
                    { value: 'bajas', label: 'Bajas (1 y 2)' },
                    ...[5, 4, 3, 2, 1].map((n) => ({ value: String(n), label: `${n} estrellas` })),
                ]}
            />
            <Select
                label="Comentario"
                value={f.comentario}
                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ comentario: e.target.value })}
                options={[
                    { value: '', label: 'Con y sin comentario' },
                    { value: 'si', label: 'Solo con comentario' },
                ]}
            />
        </>
    );
    const restablecer = () => buscar({ ...inicioMes(), puntaje: '', comentario: '' });

    return (
        <AppLayout title="Encuestas">
            <Head title="Encuestas" />
            <PageHeader
                title={`Encuestas · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) =>
                                router.get(`/sucursales/${id}/encuestas`, { desde: f.desde, hasta: f.hasta })
                            }
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'respuestas', label: 'Respuestas', icon: MessageSquareText },
                        { key: 'mozos', label: 'Por mozo', icon: Users },
                    ]}
                    value={tab}
                    onChange={setTab}
                />
            </div>

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen
                            label="Promedio"
                            valor={resumen.promedio === null ? '—' : `${nota(resumen.promedio)} / 5`}
                            icono={Star}
                            tono="modulo"
                        />
                        <TarjetaResumen
                            label="Satisfechos (4 y 5)"
                            valor={pct(resumen.satisfechos)}
                            icono={Smile}
                            tono="verde"
                            parte={resumen.satisfechos === null ? undefined : Number(resumen.satisfechos) / 100}
                        />
                        <TarjetaResumen
                            label={`Respuestas de ${resumen.cobrados} cobrados`}
                            valor={resumen.respuestas}
                            icono={MessageSquareText}
                            parte={resumen.tasa === null ? undefined : Number(resumen.tasa) / 100}
                        />
                        <TarjetaResumen
                            label="Calificaciones bajas"
                            valor={resumen.bajas}
                            icono={Frown}
                            tono={resumen.bajas > 0 ? 'rojo' : 'neutro'}
                        />
                        <PorAspecto aspectos={resumen.aspectos} />
                    </>
                }
            >
                {tab === 'respuestas' ? (
                    <DataTable
                        key="respuestas"
                        columns={columnas}
                        rows={encuestas}
                        searchPlaceholder="Buscar por mozo, comentario o cliente..."
                        emptyMessage="Sin respuestas en este periodo"
                        rowClassName={(r: Respuesta) => (r.puntaje <= PUNTAJE_BAJO ? 'bg-rose-50/60' : '')}
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={restablecer}
                        filtrosExtra={filtrosExtra}
                    />
                ) : (
                    <DataTable
                        key="mozos"
                        keyField="nombre"
                        columns={columnasMozos}
                        rows={resumen.mozos}
                        searchPlaceholder="Buscar mozo..."
                        emptyMessage="Sin respuestas en este periodo"
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={restablecer}
                        filtrosExtra={filtrosExtra}
                    />
                )}
            </ConResumen>
        </AppLayout>
    );
}

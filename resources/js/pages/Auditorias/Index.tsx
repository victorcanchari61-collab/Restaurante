import { Head, router, useForm } from '@inertiajs/react';
import {
    AlertTriangle,
    CalendarCheck,
    CircleCheck,
    CircleX,
    ClipboardCheck,
    Gauge,
    History,
    ListChecks,
    Minus,
    Thermometer,
} from 'lucide-react';
import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import SucursalDePagina from '@/components/SucursalDePagina';
import {
    Alert,
    Badge,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    SearchSelect,
    Spinner,
    Tabs,
} from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { FRECUENCIAS, TIPOS_CHECKLIST, enRango, rango, tonoPuntaje, type ItemChecklist } from '@/lib/checklists';
import { usePermisos } from '@/lib/permisos';

interface Registro {
    id: number;
    checklist_id: number;
    nombre: string;
    tipo: string;
    fecha: string;
    evaluados: number;
    cumplidos: number;
    fuera_de_rango: number;
    puntaje: string;
    observacion: string | null;
    created_at: string;
    user?: { name: string } | null;
}

interface RespuestaGuardada {
    id: number;
    texto: string;
    tipo: ItemChecklist['tipo'];
    minimo: string | null;
    maximo: string | null;
    unidad: string | null;
    si: boolean | null;
    numero: string | null;
    respuesta: string | null;
    cumple: boolean | null;
}

interface DelDia {
    id: number;
    nombre: string;
    tipo: string;
    frecuencia: string;
    items?: ItemChecklist[];
    ultimo: Registro | null;
    pendiente: boolean;
}

interface Filtros {
    desde: string;
    hasta: string;
    checklist_id: number | string;
    incumplidos: boolean;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    checklists: DelDia[];
    registros: Registro[];
    filtros: Filtros;
    hoy: string;
}

interface Respuesta {
    item_id: number;
    si: boolean | null;
    numero: string;
    respuesta: string;
}

const opciones = { preserveScroll: true };
const fechaCorta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
const hora = (s: string) => new Date(s).toLocaleTimeString('es-PE', { hour: '2-digit', minute: '2-digit' });
const porcentaje = (v: string | number) => `${Math.round(Number(v))} %`;

function Puntaje({ valor }: { valor: string | number }) {
    return <Badge variant={tonoPuntaje(Number(valor))}>{porcentaje(valor)}</Badge>;
}

/** Cuántos ítems se evalúan y cuántos cumplen con lo respondido hasta ahora. */
function calificar(items: ItemChecklist[], respuestas: Respuesta[]) {
    let evaluados = 0;
    let cumplidos = 0;
    items.forEach((it, i) => {
        const r = respuestas[i];
        let cumple: boolean | null = null;
        if (it.tipo === 'si_no' && r.si !== null) cumple = r.si;
        if (it.tipo === 'numero' && r.numero !== '') cumple = enRango(it, Number(r.numero));
        if (cumple === null) return;
        evaluados++;
        if (cumple) cumplidos++;
    });
    return { evaluados, cumplidos, puntaje: evaluados ? (cumplidos * 100) / evaluados : 100 };
}

export default function AuditoriasIndex({ sucursal, sucursales, checklists, registros, filtros, hoy }: Props) {
    const puede = usePermisos();
    const [f, setF] = useState<Filtros>({ ...filtros, checklist_id: filtros.checklist_id || '' });
    const filtrosPuestos = [f.desde, f.hasta, f.checklist_id, f.incumplidos].filter(Boolean).length;
    const [tab, setTab] = useState(filtrosPuestos > 0 ? 'historial' : 'hoy');
    const [llenando, setLlenando] = useState<DelDia | null>(null);
    const [viendo, setViendo] = useState<number | null>(null);
    const form = useForm({ fecha: hoy, observacion: '', respuestas: [] as Respuesta[] });
    const errores = form.errors as Record<string, string>;
    const base = `/sucursales/${sucursal.id}/auditorias`;

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== '' && v !== false));
        router.get(base, query, { preserveState: true, preserveScroll: true });
    }

    function abrir(c: DelDia) {
        form.clearErrors();
        form.setData({
            fecha: hoy,
            observacion: '',
            respuestas: (c.items ?? []).map((it) => ({ item_id: it.id, si: null, numero: '', respuesta: '' })),
        });
        setLlenando(c);
    }

    const items = llenando?.items ?? [];
    const responder = (i: number, cambio: Partial<Respuesta>) =>
        form.setData(
            'respuestas',
            form.data.respuestas.map((r, j) => (j === i ? { ...r, ...cambio } : r)),
        );

    function registrar(e: FormEvent) {
        e.preventDefault();
        if (!llenando) return;
        form.transform((d) => ({
            checklist_id: llenando.id,
            fecha: d.fecha || null,
            observacion: d.observacion || null,
            respuestas: d.respuestas.map((r) => ({
                item_id: r.item_id,
                si: r.si,
                numero: r.numero === '' ? null : r.numero,
                respuesta: r.respuesta || null,
            })),
        }));
        form.post(base, { ...opciones, onSuccess: () => setLlenando(null) });
    }

    const pendientes = checklists.filter((c) => c.pendiente);
    const totalHoy = checklists.length;
    const cifrasHoy = {
        tarjetas: [
            { label: 'Checklists', valor: totalHoy, icono: ListChecks, tono: 'modulo', todas: true },
            {
                label: 'Pendientes de hoy',
                valor: pendientes.length,
                icono: AlertTriangle,
                tono: pendientes.length ? 'ambar' : 'neutro',
                filtro: (c: DelDia) => c.pendiente,
                parte: totalHoy ? pendientes.length / totalHoy : 0,
            },
            {
                label: 'Al día',
                valor: checklists.filter((c) => !c.pendiente && c.ultimo).length,
                icono: CalendarCheck,
                tono: 'verde',
                filtro: (c: DelDia) => !c.pendiente && Boolean(c.ultimo),
            },
        ],
    };

    const totalRegistros = registros.length;
    const promedio = totalRegistros ? registros.reduce((t, r) => t + Number(r.puntaje), 0) / totalRegistros : 0;
    const incumplidos = registros.filter((r) => Number(r.puntaje) < 100).length;
    const cifrasHistorial = {
        tarjetas: [
            { label: 'Llenados', valor: totalRegistros, icono: History, tono: 'modulo', todas: true },
            {
                label: 'Puntaje promedio',
                valor: totalRegistros ? porcentaje(promedio) : '—',
                icono: Gauge,
                tono: totalRegistros
                    ? { green: 'verde', amber: 'ambar', red: 'rojo' }[tonoPuntaje(promedio)]
                    : 'neutro',
            },
            {
                label: 'Con incumplimientos',
                valor: incumplidos,
                icono: CircleX,
                tono: 'rojo',
                filtro: (r: Registro) => Number(r.puntaje) < 100,
                parte: totalRegistros ? incumplidos / totalRegistros : 0,
            },
            {
                label: 'Fuera de rango',
                valor: registros.reduce((t, r) => t + r.fuera_de_rango, 0),
                icono: Thermometer,
                tono: 'ambar',
                filtro: (r: Registro) => r.fuera_de_rango > 0,
            },
        ],
    };

    const columnasHoy = [
        {
            key: 'nombre',
            label: 'Checklist',
            render: (c: DelDia) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <ListChecks className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{c.nombre}</p>
                        <p className="text-xs text-warm-500">{c.items?.length ?? 0} ítems</p>
                    </div>
                </div>
            ),
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (c: DelDia) => TIPOS_CHECKLIST[c.tipo] ?? c.tipo,
            render: (c: DelDia) => TIPOS_CHECKLIST[c.tipo] ?? c.tipo,
        },
        {
            key: 'frecuencia',
            label: 'Frecuencia',
            getSearchValue: (c: DelDia) => FRECUENCIAS[c.frecuencia] ?? c.frecuencia,
            render: (c: DelDia) => FRECUENCIAS[c.frecuencia] ?? c.frecuencia,
        },
        {
            key: 'ultimo',
            label: 'Último',
            getSortValue: (c: DelDia) => c.ultimo?.fecha ?? '',
            getSearchValue: (c: DelDia) => c.ultimo?.user?.name ?? '',
            render: (c: DelDia) =>
                c.ultimo ? (
                    <span className="inline-flex items-center gap-2 whitespace-nowrap">
                        {fechaCorta(c.ultimo.fecha)}
                        <span className="text-xs text-warm-500">{c.ultimo.user?.name}</span>
                        <Puntaje valor={c.ultimo.puntaje} />
                    </span>
                ) : (
                    <span className="text-warm-400">Nunca</span>
                ),
        },
        {
            key: 'pendiente',
            label: 'Estado',
            render: (c: DelDia) =>
                c.pendiente ? (
                    <Badge variant="amber">Pendiente</Badge>
                ) : c.ultimo ? (
                    <Badge variant="green">Al día</Badge>
                ) : (
                    <Badge variant="gray">Cuando toque</Badge>
                ),
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: DelDia) =>
                puede('auditoria.registrar') && (
                    <button
                        aria-label="Llenar"
                        title="Llenar"
                        onClick={() => abrir(c)}
                        className={claseAccion('confirmar')}
                    >
                        <ClipboardCheck className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    const columnasHistorial = [
        {
            key: 'fecha',
            label: 'Fecha',
            render: (r: Registro) => (
                <span className="whitespace-nowrap">
                    {fechaCorta(r.fecha)} <span className="text-xs text-warm-500">{hora(r.created_at)}</span>
                </span>
            ),
        },
        {
            key: 'nombre',
            label: 'Checklist',
            getSearchValue: (r: Registro) => `${r.nombre} ${TIPOS_CHECKLIST[r.tipo] ?? r.tipo}`,
            render: (r: Registro) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <ListChecks className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{r.nombre}</p>
                        <p className="text-xs text-warm-500">{TIPOS_CHECKLIST[r.tipo] ?? r.tipo}</p>
                    </div>
                </div>
            ),
        },
        {
            key: 'user',
            label: 'Llenó',
            getSearchValue: (r: Registro) => r.user?.name ?? '',
            render: (r: Registro) => <span className="whitespace-nowrap">{r.user?.name ?? '—'}</span>,
        },
        {
            key: 'puntaje',
            label: 'Puntaje',
            align: 'right',
            getSortValue: (r: Registro) => Number(r.puntaje),
            render: (r: Registro) => <Puntaje valor={r.puntaje} />,
        },
        {
            key: 'cumplidos',
            label: 'Cumplen',
            align: 'right',
            render: (r: Registro) => (r.evaluados ? `${r.cumplidos} de ${r.evaluados}` : '—'),
        },
        {
            key: 'fuera_de_rango',
            label: 'Fuera de rango',
            align: 'right',
            render: (r: Registro) =>
                r.fuera_de_rango > 0 ? <Badge variant="red">{r.fuera_de_rango}</Badge> : <span>0</span>,
        },
        {
            key: 'observacion',
            label: 'Observación',
            render: (r: Registro) => <span className="line-clamp-1 max-w-64">{r.observacion ?? '—'}</span>,
        },
    ];

    const opcionesChecklist = [
        ...new Map(
            [...checklists, ...registros.map((r) => ({ id: r.checklist_id, nombre: r.nombre }))].map((c) => [
                c.id,
                c.nombre,
            ]),
        ),
    ].map(([value, label]) => ({ value, label }));

    const nota = llenando ? calificar(items, form.data.respuestas) : null;

    return (
        <AppLayout title="Checklists">
            <Head title="Checklists" />
            <PageHeader
                title={`Checklists · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/auditorias`)}
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'hoy', label: 'Hoy', icon: CalendarCheck, badge: pendientes.length || undefined },
                        { key: 'historial', label: 'Historial', icon: History },
                    ]}
                    value={tab}
                    onChange={setTab}
                />
            </div>

            {tab === 'hoy' ? (
                <ConResumen key="hoy" cifras={cifrasHoy}>
                    <DataTable
                        columns={columnasHoy}
                        rows={checklists}
                        searchPlaceholder="Buscar checklist..."
                        emptyMessage="Esta sucursal no tiene checklists asignados"
                    />
                </ConResumen>
            ) : (
                <ConResumen key="historial" cifras={cifrasHistorial}>
                    <DataTable
                        columns={columnasHistorial}
                        rows={registros}
                        searchPlaceholder="Buscar por checklist o persona..."
                        onRowClick={(r: Registro) => setViendo(r.id)}
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={() =>
                            buscar({ desde: '', hasta: '', checklist_id: '', incumplidos: false })
                        }
                        filtrosExtra={
                            <>
                                <div className="grid grid-cols-2 gap-2">
                                    <Input
                                        label="Desde"
                                        type="date"
                                        value={f.desde}
                                        max={f.hasta || hoy}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            buscar({ desde: e.target.value })
                                        }
                                    />
                                    <Input
                                        label="Hasta"
                                        type="date"
                                        value={f.hasta}
                                        min={f.desde}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            buscar({ hasta: e.target.value })
                                        }
                                    />
                                </div>
                                <SearchSelect
                                    label="Checklist"
                                    value={f.checklist_id}
                                    onChange={(id: number) => buscar({ checklist_id: id || '' })}
                                    placeholder="Todos"
                                    options={opcionesChecklist}
                                />
                                <label className="flex items-center gap-2 text-sm text-gray-700">
                                    <input
                                        type="checkbox"
                                        checked={f.incumplidos}
                                        onChange={(e) => buscar({ incumplidos: e.target.checked })}
                                        className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                                    />
                                    Solo con incumplimientos
                                </label>
                            </>
                        }
                    />
                </ConResumen>
            )}

            <Modal
                open={llenando !== null}
                onClose={() => setLlenando(null)}
                title={`Llenar · ${llenando?.nombre ?? ''}`}
                size="xl"
                footer={
                    <>
                        {nota && (
                            <span className="mr-auto inline-flex items-center gap-2 text-sm text-warm-600">
                                Puntaje
                                <Puntaje valor={nota.puntaje} />
                                {nota.evaluados > 0 && `${nota.cumplidos} de ${nota.evaluados}`}
                            </span>
                        )}
                        <Button variant="secondary" onClick={() => setLlenando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-llenado" loading={form.processing}>
                            Registrar
                        </Button>
                    </>
                }
            >
                <form id="form-llenado" onSubmit={registrar} className="flex flex-col gap-3">
                    {errores.checklist_id && <Alert variant="error">{errores.checklist_id}</Alert>}
                    {errores.respuestas && <Alert variant="error">{errores.respuestas}</Alert>}
                    <ol className="flex flex-col divide-y divide-slate-100 rounded-xl border border-slate-200">
                        {items.map((it, i) => {
                            const r = form.data.respuestas[i];
                            if (!r) return null;
                            const error =
                                errores[`respuestas.${i}.si`] ??
                                errores[`respuestas.${i}.numero`] ??
                                errores[`respuestas.${i}.respuesta`];
                            const textoRango = rango(it);
                            const fuera =
                                it.tipo === 'numero' && r.numero !== '' && enRango(it, Number(r.numero)) === false;
                            return (
                                <li key={it.id} className="flex flex-col gap-2 p-3 sm:flex-row sm:items-center">
                                    <div className="flex-1">
                                        <p className="text-sm font-medium text-warm-900">
                                            {i + 1}. {it.texto}
                                            {!it.requerido && (
                                                <span className="ml-1 text-xs text-warm-400">(opcional)</span>
                                            )}
                                        </p>
                                        {textoRango && <p className="text-xs text-warm-500">Rango: {textoRango}</p>}
                                        {error && <p className="text-xs text-red-600">{error}</p>}
                                    </div>
                                    <div className="sm:w-56">
                                        {it.tipo === 'si_no' && (
                                            <div className="flex gap-1.5">
                                                {[
                                                    {
                                                        valor: true,
                                                        label: 'Sí',
                                                        on: 'border-emerald-500 bg-emerald-50 text-emerald-700',
                                                    },
                                                    {
                                                        valor: false,
                                                        label: 'No',
                                                        on: 'border-rose-500 bg-rose-50 text-rose-700',
                                                    },
                                                ].map((o) => (
                                                    <button
                                                        key={o.label}
                                                        type="button"
                                                        aria-pressed={r.si === o.valor}
                                                        onClick={() =>
                                                            responder(i, { si: r.si === o.valor ? null : o.valor })
                                                        }
                                                        className={cn(
                                                            'flex-1 cursor-pointer rounded-lg border px-3 py-1.5 text-sm font-semibold transition',
                                                            r.si === o.valor
                                                                ? o.on
                                                                : 'border-slate-200 bg-white text-slate-600',
                                                        )}
                                                    >
                                                        {o.label}
                                                    </button>
                                                ))}
                                            </div>
                                        )}
                                        {it.tipo === 'numero' && (
                                            <div className="flex items-center gap-2">
                                                <Input
                                                    type="number"
                                                    step="0.01"
                                                    aria-label={it.texto}
                                                    value={r.numero}
                                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                        responder(i, { numero: e.target.value })
                                                    }
                                                    className={cn(fuera && 'border-red-400 text-red-700')}
                                                />
                                                {it.unidad && (
                                                    <span className="text-sm text-warm-500">{it.unidad}</span>
                                                )}
                                                {fuera && <Badge variant="red">Fuera de rango</Badge>}
                                            </div>
                                        )}
                                        {it.tipo === 'texto' && (
                                            <Input
                                                aria-label={it.texto}
                                                value={r.respuesta}
                                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                    responder(i, { respuesta: e.target.value })
                                                }
                                            />
                                        )}
                                    </div>
                                </li>
                            );
                        })}
                    </ol>
                    <div className="grid grid-cols-[12rem_1fr] gap-3">
                        <Input
                            label="Fecha"
                            type="date"
                            max={hoy}
                            value={form.data.fecha}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('fecha', e.target.value)}
                            error={form.errors.fecha}
                        />
                        <Input
                            label="Observación"
                            opcional
                            value={form.data.observacion}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('observacion', e.target.value)}
                            error={form.errors.observacion}
                        />
                    </div>
                </form>
            </Modal>

            {viendo !== null && <DetalleRegistro id={viendo} onClose={() => setViendo(null)} />}
        </AppLayout>
    );
}

function DetalleRegistro({ id, onClose }: { id: number; onClose: () => void }) {
    const [detalle, setDetalle] = useState<(Registro & { respuestas: RespuestaGuardada[] }) | null>(null);
    const [error, setError] = useState(false);

    useEffect(() => {
        let vigente = true;
        fetch(`/auditorias/${id}`, { headers: { Accept: 'application/json' } })
            .then((r) => (r.ok ? r.json() : Promise.reject()))
            .then(({ data }) => vigente && setDetalle(data))
            .catch(() => vigente && setError(true));
        return () => {
            vigente = false;
        };
    }, [id]);

    const valor = (r: RespuestaGuardada) => {
        if (r.tipo === 'si_no') return r.si === null ? '—' : r.si ? 'Sí' : 'No';
        if (r.tipo === 'numero')
            return r.numero === null ? '—' : `${Number(r.numero)}${r.unidad ? ` ${r.unidad}` : ''}`;
        return r.respuesta ?? '—';
    };

    return (
        <Modal
            open
            onClose={onClose}
            title={detalle ? `${detalle.nombre} · ${fechaCorta(detalle.fecha)}` : 'Checklist'}
            size="xl"
            footer={<Button onClick={onClose}>Cerrar</Button>}
        >
            {error && <Alert variant="error">No se pudo cargar el checklist.</Alert>}
            {!detalle && !error && (
                <div className="flex justify-center py-8">
                    <Spinner />
                </div>
            )}
            {detalle && (
                <div className="flex flex-col gap-3">
                    <div className="flex flex-wrap items-center gap-x-4 gap-y-1 text-sm text-warm-600">
                        <span>
                            Llenó <span className="font-medium text-warm-900">{detalle.user?.name ?? '—'}</span> a las{' '}
                            {hora(detalle.created_at)}
                        </span>
                        <span className="inline-flex items-center gap-1.5">
                            Puntaje <Puntaje valor={detalle.puntaje} />
                            {detalle.evaluados > 0 && `${detalle.cumplidos} de ${detalle.evaluados}`}
                        </span>
                    </div>
                    <ol className="flex flex-col divide-y divide-slate-100 rounded-xl border border-slate-200">
                        {detalle.respuestas.map((r, i) => {
                            const textoRango = rango(r);
                            return (
                                <li
                                    key={r.id}
                                    className={cn(
                                        'flex items-center gap-3 px-3 py-2',
                                        r.cumple === false && 'bg-rose-50/60',
                                    )}
                                >
                                    {r.cumple === true && <CircleCheck className="h-4 w-4 shrink-0 text-emerald-600" />}
                                    {r.cumple === false && <CircleX className="h-4 w-4 shrink-0 text-rose-600" />}
                                    {r.cumple === null && <Minus className="h-4 w-4 shrink-0 text-slate-300" />}
                                    <div className="flex-1">
                                        <p className="text-sm text-warm-900">
                                            {i + 1}. {r.texto}
                                        </p>
                                        {textoRango && <p className="text-xs text-warm-500">Rango: {textoRango}</p>}
                                    </div>
                                    <span
                                        className={cn(
                                            'text-sm font-semibold',
                                            r.cumple === false ? 'text-rose-700' : 'text-warm-800',
                                        )}
                                    >
                                        {valor(r)}
                                    </span>
                                    {r.cumple === false && r.tipo === 'numero' && (
                                        <Badge variant="red">Fuera de rango</Badge>
                                    )}
                                </li>
                            );
                        })}
                    </ol>
                    {detalle.observacion && (
                        <p className="text-sm text-warm-700">
                            <span className="font-medium">Observación:</span> {detalle.observacion}
                        </p>
                    )}
                </div>
            )}
        </Modal>
    );
}

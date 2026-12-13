import { Head, router } from '@inertiajs/react';
import { useRespaldo } from '@/hooks/useEnVivo';
import { BellRing, Check, ChefHat, Clock, Flame, RotateCcw, Undo2, Volume2, VolumeX } from 'lucide-react';
import { useEffect, useMemo, useRef, useState } from 'react';
import PageHeader from '@/components/PageHeader';
import SucursalDePagina from '@/components/SucursalDePagina';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { type Eleccion } from '@/lib/modificadores';
import { nombrePedido } from '@/lib/pedidos';
import { usePermisos } from '@/lib/permisos';

type Estado = 'enviado' | 'preparando' | 'listo';

interface Item {
    id: number;
    pedido_id: number;
    estacion_id: number | null;
    nombre: string;
    opciones: Eleccion[] | null;
    cantidad: number;
    nota: string | null;
    comensal: number | null;
    ronda: number;
    estado: Estado;
    listo_en: string | null;
    created_at: string;
    pedido?: {
        id: number;
        tipo: string;
        cliente_nombre: string | null;
        mesa?: { numero: string } | null;
        user?: { name: string } | null;
    };
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    estaciones: { id: number; nombre: string }[];
    items: Item[];
}

/** Una comanda: los platos de una ronda de un pedido, como el papelito que llega a la cocina. */
interface Comanda {
    clave: string;
    mesa: string;
    mozo: string;
    ronda: number;
    desde: string;
    items: Item[];
}

const SIGUIENTE: Record<Estado, Estado> = { enviado: 'preparando', preparando: 'listo', listo: 'enviado' };

const ESTILO: Record<Estado, { label: string; fila: string; chip: string }> = {
    enviado: { label: 'Nuevo', fila: 'bg-white', chip: 'bg-slate-100 text-slate-600' },
    preparando: { label: 'Preparando', fila: 'bg-amber-50', chip: 'bg-amber-100 text-amber-800' },
    listo: { label: 'Listo', fila: 'bg-emerald-50 text-emerald-900', chip: 'bg-emerald-100 text-emerald-700' },
};

const minutosDesde = (fecha: string, ahora: number) => Math.max(0, Math.floor((ahora - Date.parse(fecha)) / 60000));

/** Verde hasta 10 minutos, ámbar hasta 20 y rojo después: lo que lleva esperando la mesa. */
const tonoDeEspera = (min: number) =>
    min < 10 ? 'bg-emerald-100 text-emerald-700' : min < 20 ? 'bg-amber-100 text-amber-800' : 'bg-red-100 text-red-700';

function comandasDe(items: Item[]): Comanda[] {
    const grupos = new Map<string, Comanda>();
    for (const item of items) {
        const clave = `${item.pedido_id}-${item.ronda}`;
        const comanda = grupos.get(clave) ?? {
            clave,
            mesa: item.pedido ? nombrePedido(item.pedido) : `Pedido #${item.pedido_id}`,
            mozo: item.pedido?.user?.name ?? '',
            ronda: item.ronda,
            desde: item.created_at,
            items: [],
        };
        comanda.items.push(item);
        grupos.set(clave, comanda);
    }
    return [...grupos.values()].sort((a, b) => Date.parse(a.desde) - Date.parse(b.desde));
}

/** Un "ding" corto cuando llega una comanda nueva, sin archivos de audio. */
function sonar() {
    try {
        const ctx = new AudioContext();
        const osc = ctx.createOscillator();
        const vol = ctx.createGain();
        osc.frequency.value = 880;
        vol.gain.setValueAtTime(0.25, ctx.currentTime);
        vol.gain.exponentialRampToValueAtTime(0.001, ctx.currentTime + 0.6);
        osc.connect(vol).connect(ctx.destination);
        osc.start();
        osc.stop(ctx.currentTime + 0.6);
    } catch {
        /* sin audio */
    }
}

export default function CocinaIndex({ sucursal, sucursales, estaciones, items }: Props) {
    const puede = usePermisos();
    const prepara = puede('cocina.preparar');
    const [estacion, setEstacion] = useState<number | 'todas' | 'sin'>(() => {
        const guardada = localStorage.getItem('cocina.estacion');
        return guardada === null || guardada === 'todas' ? 'todas' : guardada === 'sin' ? 'sin' : Number(guardada);
    });
    const [conSonido, setConSonido] = useState(() => localStorage.getItem('cocina.sonido') !== 'no');
    const [ahora, setAhora] = useState(() => Date.now());
    const [ocupados, setOcupados] = useState<number[]>([]);

    useRespaldo(8000, { only: ['items'] });

    useEffect(() => {
        const id = window.setInterval(() => setAhora(Date.now()), 30000);
        return () => window.clearInterval(id);
    }, []);

    const deLaEstacion = useMemo(
        () =>
            items.filter((i) =>
                estacion === 'todas' ? true : estacion === 'sin' ? i.estacion_id === null : i.estacion_id === estacion,
            ),
        [items, estacion],
    );

    // Suena cuando aparece un plato que no estaba, solo de la estación que se mira.
    const vistos = useRef<Set<number> | null>(null);
    useEffect(() => {
        const ids = new Set(deLaEstacion.map((i) => i.id));
        if (vistos.current && conSonido && [...ids].some((id) => !vistos.current!.has(id))) sonar();
        vistos.current = ids;
    }, [deLaEstacion, conSonido]);

    const comandas = comandasDe(deLaEstacion);
    const enMarcha = comandas.filter((c) => c.items.some((i) => i.estado !== 'listo'));
    const listas = comandas.filter((c) => c.items.every((i) => i.estado === 'listo'));
    const cuenta = (e: Estado) => deLaEstacion.filter((i) => i.estado === e).length;

    function cambiar(ids: number[], estado: Estado) {
        if (!prepara || ids.length === 0) return;
        router.put(
            '/pedido-items/estado',
            { items: ids, estado },
            {
                preserveScroll: true,
                only: ['items', 'flash', 'errors'],
                onStart: () => setOcupados((o) => [...o, ...ids]),
                onFinish: () => setOcupados((o) => o.filter((id) => !ids.includes(id))),
            },
        );
    }

    function elegirEstacion(valor: number | 'todas' | 'sin') {
        setEstacion(valor);
        localStorage.setItem('cocina.estacion', String(valor));
    }

    function alternarSonido() {
        setConSonido(!conSonido);
        localStorage.setItem('cocina.sonido', conSonido ? 'no' : 'si');
        if (!conSonido) sonar();
    }

    const filtros: { valor: number | 'todas' | 'sin'; label: string; total: number }[] = [
        { valor: 'todas', label: 'Todas', total: items.length },
        ...estaciones.map((e) => ({
            valor: e.id,
            label: e.nombre,
            total: items.filter((i) => i.estacion_id === e.id).length,
        })),
        ...(items.some((i) => i.estacion_id === null)
            ? [
                  {
                      valor: 'sin' as const,
                      label: 'Sin estación',
                      total: items.filter((i) => i.estacion_id === null).length,
                  },
              ]
            : []),
    ];

    return (
        <AppLayout title="Cocina">
            <Head title="Cocina" />
            <PageHeader
                title={`Cocina · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        <button
                            type="button"
                            onClick={alternarSonido}
                            title={conSonido ? 'Silenciar avisos' : 'Activar sonido de avisos'}
                            aria-label={conSonido ? 'Silenciar avisos' : 'Activar sonido de avisos'}
                            className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg border border-slate-200 bg-white text-slate-600 hover:bg-slate-50"
                        >
                            {conSonido ? <Volume2 className="h-4 w-4" /> : <VolumeX className="h-4 w-4" />}
                        </button>
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/cocina`)}
                            />
                        )}
                    </div>
                }
            />

            <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
                <div role="tablist" className="flex flex-wrap gap-2">
                    {filtros.map((f) => (
                        <button
                            key={String(f.valor)}
                            type="button"
                            role="tab"
                            aria-selected={estacion === f.valor}
                            onClick={() => elegirEstacion(f.valor)}
                            className={cn(
                                'flex h-9 cursor-pointer items-center gap-2 rounded-lg border px-3.5 text-sm font-medium transition',
                                estacion === f.valor
                                    ? 'border-primary-600/40 bg-white font-semibold text-primary-700 shadow-sm ring-2 ring-primary-600/15'
                                    : 'border-slate-200 bg-white text-slate-500 hover:text-slate-800',
                            )}
                        >
                            {f.valor !== 'todas' && <Flame className="h-4 w-4" />}
                            {f.label}
                            <span className="rounded-full bg-slate-100 px-1.5 text-xs font-semibold text-slate-600">
                                {f.total}
                            </span>
                        </button>
                    ))}
                </div>
                <div className="flex gap-2 text-xs font-semibold">
                    <span className="rounded-full bg-slate-100 px-2.5 py-1 text-slate-600">
                        {cuenta('enviado')} nuevos
                    </span>
                    <span className="rounded-full bg-amber-100 px-2.5 py-1 text-amber-800">
                        {cuenta('preparando')} preparando
                    </span>
                    <span className="rounded-full bg-emerald-100 px-2.5 py-1 text-emerald-700">
                        {cuenta('listo')} listos
                    </span>
                </div>
            </div>

            {enMarcha.length === 0 ? (
                <div className="flex flex-col items-center justify-center rounded-2xl border border-dashed border-slate-300 bg-white py-16 text-center">
                    <ChefHat className="mb-3 h-10 w-10 text-slate-300" />
                    <p className="font-semibold text-slate-700">No hay comandas pendientes</p>
                    <p className="text-sm text-slate-500">Lo que envíen los mozos aparece aquí solo.</p>
                </div>
            ) : (
                <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3 2xl:grid-cols-4">
                    {enMarcha.map((c) => {
                        const min = minutosDesde(c.desde, ahora);
                        const nuevos = c.items.filter((i) => i.estado === 'enviado').map((i) => i.id);
                        const faltan = c.items.filter((i) => i.estado !== 'listo').map((i) => i.id);
                        return (
                            <article
                                key={c.clave}
                                className="flex flex-col overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm"
                            >
                                <header className="flex items-start justify-between gap-2 border-b border-slate-100 px-4 py-3">
                                    <div className="min-w-0">
                                        <p className="truncate text-lg font-bold text-slate-900">{c.mesa}</p>
                                        <p className="truncate text-xs text-slate-500">
                                            Ronda {c.ronda}
                                            {c.mozo && ` · ${c.mozo}`}
                                        </p>
                                    </div>
                                    <span
                                        className={cn(
                                            'flex shrink-0 items-center gap-1 rounded-full px-2 py-0.5 text-xs font-bold tabular-nums',
                                            tonoDeEspera(min),
                                        )}
                                        title="Tiempo desde que se envió"
                                    >
                                        <Clock className="h-3.5 w-3.5" />
                                        {min} min
                                    </span>
                                </header>

                                <ul className="flex-1 divide-y divide-slate-100">
                                    {c.items.map((i) => (
                                        <li key={i.id}>
                                            <button
                                                type="button"
                                                disabled={!prepara || ocupados.includes(i.id)}
                                                onClick={() => cambiar([i.id], SIGUIENTE[i.estado])}
                                                title={prepara ? 'Toca para pasar al siguiente estado' : undefined}
                                                className={cn(
                                                    'flex w-full items-start gap-3 px-4 py-2.5 text-left transition enabled:cursor-pointer enabled:hover:brightness-95 disabled:opacity-60',
                                                    ESTILO[i.estado].fila,
                                                )}
                                            >
                                                <span className="w-7 shrink-0 text-lg leading-6 font-bold tabular-nums">
                                                    {i.cantidad}
                                                </span>
                                                <span className="min-w-0 flex-1">
                                                    <span
                                                        className={cn(
                                                            'block leading-6 font-semibold',
                                                            i.estado === 'listo' && 'line-through decoration-2',
                                                        )}
                                                    >
                                                        {i.nombre}
                                                    </span>
                                                    {i.opciones?.map((o, k) => (
                                                        <span
                                                            key={k}
                                                            className="block text-sm leading-5 font-medium text-slate-700"
                                                        >
                                                            {o.opcion_id ? '· ' : `${o.grupo}: `}
                                                            {o.nombre}
                                                        </span>
                                                    ))}
                                                    {i.nota && (
                                                        <span className="block text-sm font-medium text-amber-700">
                                                            “{i.nota}”
                                                        </span>
                                                    )}
                                                    {i.comensal && (
                                                        <span className="block text-xs text-slate-500">
                                                            Comensal {i.comensal}
                                                        </span>
                                                    )}
                                                </span>
                                                <span
                                                    className={cn(
                                                        'shrink-0 rounded-full px-2 py-0.5 text-[11px] font-semibold',
                                                        ESTILO[i.estado].chip,
                                                    )}
                                                >
                                                    {ESTILO[i.estado].label}
                                                </span>
                                            </button>
                                        </li>
                                    ))}
                                </ul>

                                {prepara && (
                                    <footer className="grid grid-cols-2 gap-2 border-t border-slate-100 p-3">
                                        <button
                                            type="button"
                                            disabled={nuevos.length === 0}
                                            onClick={() => cambiar(nuevos, 'preparando')}
                                            className="flex cursor-pointer items-center justify-center gap-1.5 rounded-lg border border-amber-300 bg-amber-50 py-2 text-sm font-semibold text-amber-800 hover:bg-amber-100 disabled:cursor-not-allowed disabled:opacity-40"
                                        >
                                            <Flame className="h-4 w-4" />
                                            Empezar
                                        </button>
                                        <button
                                            type="button"
                                            onClick={() => cambiar(faltan, 'listo')}
                                            className="flex cursor-pointer items-center justify-center gap-1.5 rounded-lg bg-emerald-600 py-2 text-sm font-semibold text-white hover:bg-emerald-700"
                                        >
                                            <Check className="h-4 w-4" />
                                            Todo listo
                                        </button>
                                    </footer>
                                )}
                            </article>
                        );
                    })}
                </div>
            )}

            {listas.length > 0 && (
                <section className="mt-8">
                    <h2 className="mb-3 flex items-center gap-2 text-sm font-semibold text-slate-700">
                        <BellRing className="h-4 w-4 text-emerald-600" />
                        Listos para llevar a la mesa
                    </h2>
                    <div className="flex flex-wrap gap-3">
                        {listas.map((c) => (
                            <div
                                key={c.clave}
                                className="flex items-center gap-3 rounded-xl border border-emerald-200 bg-emerald-50 px-3 py-2"
                            >
                                <div>
                                    <p className="text-sm font-bold text-emerald-900">
                                        {c.mesa} · Ronda {c.ronda}
                                    </p>
                                    <p className="text-xs text-emerald-700">
                                        {c.items.reduce((s, i) => s + i.cantidad, 0)} platos ·{' '}
                                        {minutosDesde(c.items[0].listo_en ?? c.desde, ahora)} min esperando
                                    </p>
                                </div>
                                {prepara && (
                                    <button
                                        type="button"
                                        onClick={() =>
                                            cambiar(
                                                c.items.map((i) => i.id),
                                                'preparando',
                                            )
                                        }
                                        title="Deshacer: volver a preparando"
                                        aria-label="Deshacer"
                                        className="cursor-pointer rounded-lg p-1.5 text-emerald-700 hover:bg-emerald-100"
                                    >
                                        <Undo2 className="h-4 w-4" />
                                    </button>
                                )}
                            </div>
                        ))}
                    </div>
                </section>
            )}

            {!prepara && (
                <p className="mt-6 flex items-center gap-2 text-xs text-slate-500">
                    <RotateCcw className="h-3.5 w-3.5" />
                    Solo ves las comandas: para marcarlas necesitas el permiso de preparar en Cocina.
                </p>
            )}
        </AppLayout>
    );
}

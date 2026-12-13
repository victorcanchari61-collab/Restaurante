import { Head, Link, router } from '@inertiajs/react';
import { AlertTriangle, Building2, ChefHat, Network, Receipt, Star, Target, TrendingUp, Wallet } from 'lucide-react';
import { useState, type ChangeEvent, type ReactNode } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Card, ConResumen, DataTable, Input, Reparto, Select, TarjetaResumen } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Cifras {
    vendido: string;
    pedidos: number;
    promedio: string;
    en_mesa: string;
    comensales: number;
    por_persona: string | null;
    descuentos: string;
    promociones: string;
    cupones: string;
    canales: Record<string, string> | null;
    mermas: string;
    turnos_caja: number;
    faltantes: string;
    sobrantes: string;
    encuestas: number;
    puntaje: string | null;
    satisfechos: string | null;
    compras: string;
    checklists: number;
    checklist_puntaje: string | null;
    turnos: number;
    faltas: number;
    tardanzas: number;
}

interface Fila extends Cifras {
    sucursal_id: number;
    sucursal: string;
    puesto: number;
    food_cost: string | null;
    food_cost_objetivo: string | null;
    platos_sin_receta: number;
    meta: string | null;
    vendido_mes: string;
    meta_cumplimiento: string | null;
    meta_proyeccion: string | null;
    traslados_enviados: number;
    traslados_por_recibir: number;
    ordenes_por_recibir: number;
    checklists_pendientes: number;
    anterior: Cifras | null;
    alertas: string[];
}

interface Filtros {
    periodo: string;
    desde: string;
    hasta: string;
    comparar: boolean;
}

interface Panel {
    filtros: Filtros;
    anterior: { desde: string; hasta: string } | null;
    mes: string;
    hoy: string;
    sucursales: Fila[];
    cadena: Fila;
}

const PERIODOS: Record<string, string> = {
    hoy: 'Hoy',
    ayer: 'Ayer',
    semana: 'Esta semana',
    mes: 'Este mes',
    mes_anterior: 'Mes anterior',
    rango: 'Rango de fechas',
};

const CANALES: Record<string, { nombre: string; color: string }> = {
    mesa: { nombre: 'En mesa', color: '#2a78d6' },
    llevar: { nombre: 'Para llevar', color: '#eb6834' },
    delivery: { nombre: 'Delivery', color: '#1baf7a' },
    qr: { nombre: 'Carta QR', color: '#7c3aed' },
};

const ALERTAS: Record<string, string> = {
    food_cost: 'Food cost',
    faltante: 'Faltante',
    encuesta: 'Encuestas',
    checklist: 'Checklists',
    meta: 'Meta',
};

const num = (v: string | number | null | undefined) => Number(v ?? 0);
const pct = (v: string | null) => (v === null ? '—' : `${num(v).toFixed(1)}%`);
const corta = (f: string) => `${f.slice(8, 10)}/${f.slice(5, 7)}`;
const rango = (p: { desde: string; hasta: string }) =>
    p.desde === p.hasta ? corta(p.desde) : `${corta(p.desde)} – ${corta(p.hasta)}`;
const mermaSobreVentas = (f: Cifras) => (num(f.vendido) > 0 ? (num(f.mermas) / num(f.vendido)) * 100 : null);

/** Cuánto cambió frente al periodo anterior; en las cifras donde menos es mejor, bajar es verde. */
function Cambio({
    actual,
    anterior,
    menosEsMejor = false,
}: {
    actual: number;
    anterior?: number;
    menosEsMejor?: boolean;
}) {
    if (anterior === undefined || (anterior === 0 && actual === 0)) return null;
    if (anterior === 0) return <span className="block text-[11px] text-warm-400">antes 0</span>;
    const cambio = ((actual - anterior) / Math.abs(anterior)) * 100;
    const bueno = menosEsMejor ? cambio <= 0 : cambio >= 0;
    return (
        <span
            className={cn('block text-[11px] font-semibold tabular-nums', bueno ? 'text-emerald-600' : 'text-rose-600')}
            title={`Antes: ${anterior.toLocaleString('es-PE')}`}
        >
            {cambio >= 0 ? '▲' : '▼'} {Math.abs(cambio).toFixed(1)}%
        </span>
    );
}

/** Una celda que lleva a la página de la sucursal, si el usuario puede entrar. */
function Celda({ href, children, alerta = false }: { href?: string | null; children: ReactNode; alerta?: boolean }) {
    const clase = cn('whitespace-nowrap tabular-nums', alerta && 'font-semibold text-rose-600');
    if (!href) return <span className={clase}>{children}</span>;
    return (
        <Link href={href} className={cn(clase, 'hover:underline')}>
            {children}
        </Link>
    );
}

interface Barra {
    id: number;
    nombre: string;
    valor: number;
    texto: string;
    marca?: number | null;
    alerta?: boolean;
}

/** Un ranking como barras horizontales, del primero al último; marca es una referencia (el objetivo). */
function Ranking({
    titulo,
    barras,
    vacio = 'Sin datos en este periodo.',
}: {
    titulo: string;
    barras: Barra[];
    vacio?: string;
}) {
    const maximo = Math.max(1, ...barras.map((b) => Math.max(b.valor, b.marca ?? 0)));
    return (
        <Card title={titulo}>
            {barras.length === 0 ? (
                <p className="text-sm text-warm-500">{vacio}</p>
            ) : (
                <ol className="space-y-2.5">
                    {barras.map((b, i) => (
                        <li key={b.id} className="text-sm">
                            <div className="flex justify-between gap-3">
                                <span className="truncate font-medium text-warm-900">
                                    {i + 1}. {b.nombre}
                                </span>
                                <span
                                    className={cn(
                                        'shrink-0 tabular-nums',
                                        b.alerta ? 'font-bold text-rose-600' : 'text-warm-700',
                                    )}
                                >
                                    {b.texto}
                                </span>
                            </div>
                            <div className="relative mt-1 h-1.5 rounded-full bg-slate-100">
                                <div
                                    className={cn('h-full rounded-full', b.alerta ? 'bg-rose-500' : 'bg-primary-600')}
                                    style={{ width: `${(Math.max(0, b.valor) / maximo) * 100}%` }}
                                />
                                {b.marca !== undefined && b.marca !== null && (
                                    <span
                                        title="Objetivo"
                                        className="absolute -top-1 h-3.5 w-0.5 bg-slate-700"
                                        style={{ left: `${(b.marca / maximo) * 100}%` }}
                                    />
                                )}
                            </div>
                        </li>
                    ))}
                </ol>
            )}
        </Card>
    );
}

function ordenar(barras: Barra[], menosEsMejor = false) {
    return [...barras].sort((a, b) => (menosEsMejor ? a.valor - b.valor : b.valor - a.valor));
}

export default function CadenaIndex({ panel }: { panel: Panel }) {
    const puede = usePermisos();
    const [f, setF] = useState(panel.filtros);
    const { sucursales, cadena } = panel;
    const fechas = `desde=${panel.filtros.desde}&hasta=${panel.filtros.hasta}`;

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query: Record<string, string> = { periodo: siguientes.periodo };
        if (siguientes.periodo === 'rango') {
            if (!siguientes.desde || !siguientes.hasta) return;
            query.desde = siguientes.desde;
            query.hasta = siguientes.hasta;
        }
        if (siguientes.comparar) query.comparar = 'true';
        router.get('/cadena', query, { preserveState: true, preserveScroll: true });
    }

    /** La página de la sucursal, solo si el usuario tiene su permiso. */
    const enlace = (fila: Fila, permiso: string, ruta: string) =>
        fila.sucursal_id && puede(permiso) ? `/sucursales/${fila.sucursal_id}/${ruta}` : null;
    const antes = (fila: Fila, campo: keyof Cifras) =>
        fila.anterior ? num(fila.anterior[campo] as string | number) : undefined;

    const columnas = [
        {
            key: 'puesto',
            label: 'Puesto',
            align: 'right',
            getSortValue: (s: Fila) => s.puesto || Number.MAX_SAFE_INTEGER,
            render: (s: Fila) => (s.puesto ? <b>{s.puesto}</b> : ''),
        },
        {
            key: 'sucursal',
            label: 'Sucursal',
            render: (s: Fila) => (
                <span className="inline-flex flex-wrap items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    {s.sucursal_id ? (
                        <Building2 className="h-4 w-4 shrink-0 text-primary-600" />
                    ) : (
                        <Network className="h-4 w-4 shrink-0 text-primary-600" />
                    )}
                    {s.sucursal_id && puede('reporte.list') ? (
                        <Link href={`/sucursales/${s.sucursal_id}/reportes?${fechas}`} className="hover:underline">
                            {s.sucursal}
                        </Link>
                    ) : (
                        s.sucursal
                    )}
                    {s.alertas.map((a) => (
                        <Badge key={a} variant="red">
                            {ALERTAS[a] ?? a}
                        </Badge>
                    ))}
                </span>
            ),
        },
        {
            key: 'vendido',
            label: 'Ventas',
            align: 'right',
            getSortValue: (s: Fila) => num(s.vendido),
            render: (s: Fila) => (
                <>
                    <Celda href={enlace(s, 'venta.list', `ventas?${fechas}`)}>{soles(s.vendido)}</Celda>
                    <Cambio actual={num(s.vendido)} anterior={antes(s, 'vendido')} />
                </>
            ),
        },
        {
            key: 'pedidos',
            label: 'Cuentas',
            align: 'right',
            render: (s: Fila) => (
                <>
                    {s.pedidos}
                    <Cambio actual={s.pedidos} anterior={antes(s, 'pedidos')} />
                </>
            ),
        },
        {
            key: 'promedio',
            label: 'Ticket',
            align: 'right',
            getSortValue: (s: Fila) => num(s.promedio),
            render: (s: Fila) => (
                <>
                    {soles(s.promedio)}
                    <Cambio actual={num(s.promedio)} anterior={antes(s, 'promedio')} />
                </>
            ),
        },
        {
            key: 'por_persona',
            label: 'Por persona',
            align: 'right',
            getSortValue: (s: Fila) => num(s.por_persona),
            render: (s: Fila) => (
                <span className="whitespace-nowrap" title={`${s.comensales} comensales en mesa`}>
                    {s.por_persona === null ? '—' : soles(s.por_persona)}
                </span>
            ),
        },
        {
            key: 'descuentos',
            label: 'Descuentos',
            align: 'right',
            getSortValue: (s: Fila) => num(s.descuentos),
            render: (s: Fila) => (
                <span
                    className="whitespace-nowrap"
                    title={`Promociones ${soles(s.promociones)} · Cupones ${soles(s.cupones)}`}
                >
                    {soles(s.descuentos)}
                    <span className="block text-[11px] text-warm-500">Promos {soles(s.promociones)}</span>
                </span>
            ),
        },
        {
            key: 'food_cost',
            label: 'Food cost',
            align: 'right',
            getSortValue: (s: Fila) => num(s.food_cost),
            render: (s: Fila) => (
                <>
                    <Celda
                        href={enlace(s, 'foodcost.list', 'costo-por-plato')}
                        alerta={s.alertas.includes('food_cost')}
                    >
                        {pct(s.food_cost)}
                    </Celda>
                    {s.food_cost_objetivo !== null && (
                        <span className="block text-[11px] text-warm-500">obj. {pct(s.food_cost_objetivo)}</span>
                    )}
                </>
            ),
        },
        {
            key: 'mermas',
            label: 'Mermas',
            align: 'right',
            getSortValue: (s: Fila) => num(s.mermas),
            render: (s: Fila) => {
                const parte = mermaSobreVentas(s);
                return (
                    <>
                        <Celda href={enlace(s, 'merma.list', `mermas?${fechas}`)}>{soles(s.mermas)}</Celda>
                        {parte !== null && (
                            <span className="block text-[11px] text-warm-500">{parte.toFixed(1)}% de ventas</span>
                        )}
                    </>
                );
            },
        },
        {
            key: 'faltantes',
            label: 'Caja',
            align: 'right',
            getSortValue: (s: Fila) => num(s.sobrantes) - num(s.faltantes),
            render: (s: Fila) => (
                <>
                    <Celda href={enlace(s, 'caja.list', `cierres-caja?${fechas}`)} alerta={num(s.faltantes) > 0}>
                        {num(s.faltantes) > 0 ? `−${soles(s.faltantes)}` : soles(0)}
                    </Celda>
                    {num(s.sobrantes) > 0 && (
                        <span className="block text-[11px] text-emerald-600">+{soles(s.sobrantes)}</span>
                    )}
                </>
            ),
        },
        {
            key: 'meta_cumplimiento',
            label: `Meta ${panel.mes}`,
            align: 'right',
            getSortValue: (s: Fila) => num(s.meta_cumplimiento ?? -1),
            render: (s: Fila) =>
                s.meta === null ? (
                    <span className="text-warm-400">Sin meta</span>
                ) : (
                    <>
                        <Celda
                            href={enlace(s, 'meta.list', `metas?mes=${panel.mes}`)}
                            alerta={s.alertas.includes('meta')}
                        >
                            {pct(s.meta_cumplimiento)}
                        </Celda>
                        <span className="block text-[11px] text-warm-500">proy. {pct(s.meta_proyeccion)}</span>
                    </>
                ),
        },
        {
            key: 'puntaje',
            label: 'Encuestas',
            align: 'right',
            getSortValue: (s: Fila) => num(s.puntaje),
            render: (s: Fila) =>
                s.puntaje === null ? (
                    '—'
                ) : (
                    <>
                        <Celda
                            href={enlace(s, 'encuesta.list', `encuestas?${fechas}`)}
                            alerta={s.alertas.includes('encuesta')}
                        >
                            ★ {num(s.puntaje).toFixed(2)}
                        </Celda>
                        <span className="block text-[11px] text-warm-500">
                            {pct(s.satisfechos)} satisf. · {s.encuestas}
                        </span>
                    </>
                ),
        },
        {
            key: 'compras',
            label: 'Compras',
            align: 'right',
            getSortValue: (s: Fila) => num(s.compras),
            render: (s: Fila) => <Celda href={enlace(s, 'compra.list', 'compras')}>{soles(s.compras)}</Celda>,
        },
        {
            key: 'traslados',
            label: 'Traslados',
            align: 'right',
            getSortValue: (s: Fila) => s.traslados_por_recibir + s.traslados_enviados,
            render: (s: Fila) => (
                <Celda href={enlace(s, 'traslado.list', 'traslados')}>
                    <span title="Por recibir · enviados sin recibir">
                        {s.traslados_por_recibir} · {s.traslados_enviados}
                    </span>
                </Celda>
            ),
        },
        {
            key: 'ordenes_por_recibir',
            label: 'OC por recibir',
            align: 'right',
            render: (s: Fila) =>
                s.sucursal_id && puede('ordencompra.list') ? (
                    <Link href="/ordenes-compra" className="hover:underline">
                        {s.ordenes_por_recibir}
                    </Link>
                ) : (
                    s.ordenes_por_recibir
                ),
        },
        {
            key: 'checklist_puntaje',
            label: 'Checklists',
            align: 'right',
            getSortValue: (s: Fila) => num(s.checklist_puntaje),
            render: (s: Fila) => (
                <>
                    <Celda
                        href={enlace(s, 'auditoria.list', `auditorias?${fechas}`)}
                        alerta={s.alertas.includes('checklist')}
                    >
                        {pct(s.checklist_puntaje)}
                    </Celda>
                    <span
                        className={cn(
                            'block text-[11px]',
                            s.checklists_pendientes > 0 ? 'font-semibold text-amber-600' : 'text-warm-500',
                        )}
                    >
                        {s.checklists_pendientes} pend. hoy
                    </span>
                </>
            ),
        },
        {
            key: 'faltas',
            label: 'Faltas / tardanzas',
            align: 'right',
            getSortValue: (s: Fila) => s.faltas * 1000 + s.tardanzas,
            render: (s: Fila) => (
                <Celda href={enlace(s, 'turno.list', 'turnos')}>
                    <span title={`${s.turnos} turnos asignados`}>
                        {s.faltas} / {s.tardanzas}
                    </span>
                </Celda>
            ),
        },
    ];

    const barras = (
        valor: (s: Fila) => number | null,
        texto: (s: Fila) => string,
        extra?: (s: Fila) => Partial<Barra>,
    ) =>
        sucursales
            .filter((s) => valor(s) !== null)
            .map((s) => ({
                id: s.sucursal_id,
                nombre: s.sucursal,
                valor: valor(s) ?? 0,
                texto: texto(s),
                ...extra?.(s),
            }));

    const canales = Object.entries(cadena.canales ?? {});
    const filtrosPuestos = (f.periodo !== 'mes' ? 1 : 0) + (f.comparar ? 1 : 0);

    return (
        <AppLayout title="Panel de la cadena">
            <Head title="Panel de la cadena" />
            <PageHeader
                title="Panel de la cadena"
                actions={
                    <span className="rounded-lg border border-edge bg-white px-3 py-1.5 text-sm text-warm-700">
                        {PERIODOS[panel.filtros.periodo]} · {rango(panel.filtros)}
                        {panel.anterior && <span className="text-warm-500"> vs {rango(panel.anterior)}</span>}
                    </span>
                }
            />

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen
                            label="Ventas de la cadena"
                            valor={soles(cadena.vendido)}
                            icono={TrendingUp}
                            tono="modulo"
                        />
                        <TarjetaResumen
                            label={`${cadena.pedidos} cuentas · ticket promedio`}
                            valor={soles(cadena.promedio)}
                            icono={Receipt}
                        />
                        <TarjetaResumen
                            label="Descuentos"
                            valor={soles(cadena.descuentos)}
                            icono={Wallet}
                            tono="ambar"
                        />
                        <TarjetaResumen label="Mermas" valor={soles(cadena.mermas)} icono={ChefHat} tono="ambar" />
                        <TarjetaResumen
                            label="Faltantes de caja"
                            valor={soles(cadena.faltantes)}
                            icono={AlertTriangle}
                            tono={num(cadena.faltantes) > 0 ? 'rojo' : 'verde'}
                        />
                        <TarjetaResumen
                            label={`Meta ${panel.mes}`}
                            valor={pct(cadena.meta_cumplimiento)}
                            icono={Target}
                            tono="verde"
                        />
                        <TarjetaResumen
                            label="Encuestas"
                            valor={cadena.puntaje === null ? '—' : `★ ${num(cadena.puntaje).toFixed(2)}`}
                            icono={Star}
                        />
                        <Reparto
                            titulo="Ventas por canal"
                            formato={soles}
                            partes={canales.map(([c, v]) => ({
                                nombre: CANALES[c]?.nombre ?? c,
                                valor: num(v),
                                color: CANALES[c]?.color ?? '#94a3b8',
                            }))}
                        />
                    </>
                }
            >
                <DataTable
                    columns={columnas}
                    rows={[...sucursales, cadena]}
                    keyField="sucursal_id"
                    numbered={false}
                    paginated={false}
                    searchPlaceholder="Buscar sucursal..."
                    rowClassName={(s: Fila) => (s.sucursal_id ? '' : 'bg-slate-50 font-semibold')}
                    emptyMessage="No hay sucursales activas"
                    filtrosExtraActivos={filtrosPuestos}
                    onRestablecerFiltrosExtra={() => buscar({ periodo: 'mes', comparar: false })}
                    filtrosExtra={
                        <>
                            <Select
                                label="Periodo"
                                value={f.periodo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ periodo: e.target.value })}
                                options={Object.entries(PERIODOS).map(([value, label]) => ({ value, label }))}
                            />
                            {f.periodo === 'rango' && (
                                <div className="grid grid-cols-2 gap-2">
                                    <Input
                                        label="Desde"
                                        type="date"
                                        value={f.desde}
                                        max={f.hasta}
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
                            )}
                            <label className="flex items-center gap-2 text-sm text-gray-700">
                                <input
                                    type="checkbox"
                                    checked={f.comparar}
                                    onChange={(e) => buscar({ comparar: e.target.checked })}
                                    className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                                />
                                Comparar con el periodo anterior
                            </label>
                        </>
                    }
                />
            </ConResumen>

            <div className="mt-4 grid gap-4 md:grid-cols-2 xl:grid-cols-3">
                <Ranking
                    titulo="Ranking por ventas"
                    barras={ordenar(
                        barras(
                            (s) => num(s.vendido),
                            (s) => soles(s.vendido),
                        ),
                    )}
                />
                <Ranking
                    titulo="Ticket promedio"
                    barras={ordenar(
                        barras(
                            (s) => (s.pedidos ? num(s.promedio) : null),
                            (s) => soles(s.promedio),
                        ),
                    )}
                />
                <Ranking
                    titulo={`Cumplimiento de meta ${panel.mes}`}
                    vacio="Ninguna sucursal tiene meta este mes."
                    barras={ordenar(
                        barras(
                            (s) => (s.meta_cumplimiento === null ? null : num(s.meta_cumplimiento)),
                            (s) => pct(s.meta_cumplimiento),
                            (s) => ({ marca: 100, alerta: s.alertas.includes('meta') }),
                        ),
                    )}
                />
                <Ranking
                    titulo="Food cost vs objetivo"
                    vacio="Ninguna carta tiene recetas."
                    barras={ordenar(
                        barras(
                            (s) => (s.food_cost === null ? null : num(s.food_cost)),
                            (s) => `${pct(s.food_cost)} / ${pct(s.food_cost_objetivo)}`,
                            (s) => ({ marca: num(s.food_cost_objetivo), alerta: s.alertas.includes('food_cost') }),
                        ),
                        true,
                    )}
                />
                <Ranking
                    titulo="Encuestas (puntaje)"
                    barras={ordenar(
                        barras(
                            (s) => (s.puntaje === null ? null : num(s.puntaje)),
                            (s) => `★ ${num(s.puntaje).toFixed(2)} · ${pct(s.satisfechos)}`,
                            (s) => ({ alerta: s.alertas.includes('encuesta') }),
                        ),
                    )}
                />
                <Ranking
                    titulo="Mermas sobre ventas"
                    barras={ordenar(
                        barras(
                            mermaSobreVentas,
                            (s) => `${(mermaSobreVentas(s) ?? 0).toFixed(1)}% · ${soles(s.mermas)}`,
                        ),
                        true,
                    )}
                />
                <Card title="Ventas por canal" className="md:col-span-2 xl:col-span-3">
                    <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
                        {sucursales.map((s) => (
                            <Reparto
                                key={s.sucursal_id}
                                titulo={s.sucursal}
                                formato={soles}
                                partes={Object.entries(s.canales ?? {}).map(([c, v]) => ({
                                    nombre: CANALES[c]?.nombre ?? c,
                                    valor: num(v),
                                    color: CANALES[c]?.color ?? '#94a3b8',
                                }))}
                            />
                        ))}
                    </div>
                </Card>
            </div>
        </AppLayout>
    );
}

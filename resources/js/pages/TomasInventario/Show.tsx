import { Head, Link, router, useForm } from '@inertiajs/react';
import {
    ArrowLeft,
    Ban,
    CircleDashed,
    ClipboardList,
    Equal,
    MessageSquare,
    Package,
    Save,
    Scale,
    TrendingDown,
    TrendingUp,
    UserRound,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent, type KeyboardEvent } from 'react';
import AnularToma from '@/components/inventario/AnularToma';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Modal } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { CATEGORIAS_INSUMO, cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';
import { alcanceToma, fechaCorta, type TomaInventario, type TomaLinea } from '@/lib/tomas';

interface Props {
    toma: TomaInventario & { lineas: TomaLinea[] };
    sucursal: { id: number; nombre: string };
    /** Lo que hay ahora de cada insumo (solo en curso): el cierre ajusta contra esto. */
    stock_actual: Record<string, string>;
}

interface Fila extends TomaLinea {
    contado: string;
    /** Contado − sistema, o el ajuste aplicado si ya cerró; null si no se contó. */
    diferencia: number | null;
    /** La diferencia ya guardada: con ella filtran las tarjetas, para que una fila no se escape mientras se escribe. */
    guardada: number | null;
}

const guardado = (l: TomaLinea) => (l.cantidad_contada === null ? '' : String(Number(l.cantidad_contada)));
const distintos = (a: string, b: string) => (a === '' || b === '' ? a !== b : Number(a) !== Number(b));
const valorDe = (f: Fila) => (f.diferencia === null ? null : f.diferencia * Number(f.costo));

function diferenciaGuardada(l: TomaLinea) {
    if (l.ajuste !== null) return Number(l.ajuste);
    if (l.cantidad_contada === null) return null;
    return Number(l.cantidad_contada) - Number(l.stock_sistema);
}

/** Enter pasa al siguiente casillero visible, como en una planilla. */
function alSiguiente(e: KeyboardEvent<HTMLInputElement>) {
    if (e.key !== 'Enter') return;
    e.preventDefault();
    const casilleros = [...document.querySelectorAll<HTMLInputElement>('input[data-conteo]')].filter(
        (c) => c.offsetParent !== null,
    );
    casilleros[casilleros.indexOf(e.currentTarget) + 1]?.focus();
}

export default function TomaShow({ toma, sucursal, stock_actual }: Props) {
    const puede = usePermisos();
    const [editados, setEditados] = useState<Record<number, string>>({});
    const [guardando, setGuardando] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [cerrando, setCerrando] = useState(false);
    const [anulando, setAnulando] = useState(false);
    const anulacion = useForm({ motivo: '' });

    const enCurso = toma.estado === 'en_curso';
    const editable = enCurso && puede('toma.contar');
    const valor = (l: TomaLinea) => editados[l.id] ?? guardado(l);
    const cambios = toma.lineas.filter((l) => distintos(valor(l), guardado(l)));
    const sucio = cambios.length > 0;

    const filas: Fila[] = toma.lineas.map((l) => {
        const contado = valor(l);
        const diferencia = enCurso
            ? contado === ''
                ? null
                : Number(contado) - Number(l.stock_sistema)
            : diferenciaGuardada(l);
        return { ...l, contado, diferencia, guardada: diferenciaGuardada(l) };
    });

    const anotar = (id: number, v: string) => setEditados((e) => ({ ...e, [id]: v }));

    function guardar(despues?: () => void) {
        const enviados = cambios.map((l) => ({ id: l.id, cantidad_contada: valor(l) === '' ? null : valor(l) }));
        setGuardando(true);
        setError(null);
        router.put(
            `/tomas-inventario/${toma.id}/conteo`,
            { lineas: enviados },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: () => {
                    setEditados((e) => {
                        const quedan = { ...e };
                        enviados.forEach((x) => {
                            if (quedan[x.id] === (x.cantidad_contada ?? '')) delete quedan[x.id];
                        });
                        return quedan;
                    });
                    despues?.();
                },
                onError: (errores) => setError(Object.values(errores)[0] ?? 'No se pudo guardar el conteo.'),
                onFinish: () => setGuardando(false),
            },
        );
    }

    function cerrar() {
        const postear = () =>
            router.post(`/tomas-inventario/${toma.id}/cierre`, undefined, {
                preserveScroll: true,
                onSuccess: () => setCerrando(false),
                onError: (errores) => setError(Object.values(errores)[0] ?? 'No se pudo cerrar la toma.'),
            });
        if (sucio) guardar(postear);
        else postear();
    }

    function anular(e: FormEvent) {
        e.preventDefault();
        anulacion.post(`/tomas-inventario/${toma.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(false),
        });
    }

    // Lo que hará el cierre: cada insumo contado queda en lo contado, contra el stock de ahora.
    const alCierre = filas
        .filter((f) => f.contado !== '')
        .map((f) => {
            const ahora = Number(stock_actual[f.insumo_id] ?? f.stock_sistema);
            return { ajuste: Number(f.contado) - ahora, costo: Number(f.costo) };
        });
    const faltantes = alCierre.filter((a) => a.ajuste < 0);
    const sobrantes = alCierre.filter((a) => a.ajuste > 0);
    const valorDeAjustes = (l: typeof alCierre) => l.reduce((s, a) => s + Math.abs(a.ajuste * a.costo), 0);
    const movidos = toma.lineas.filter(
        (l) => stock_actual[l.insumo_id] !== undefined && Number(stock_actual[l.insumo_id]) !== Number(l.stock_sistema),
    ).length;

    const sinContar = filas.filter((f) => f.contado === '').length;
    const suma = (signo: number) =>
        filas.reduce((s, f) => {
            const v = valorDe(f);
            return v !== null && Math.sign(v) === signo ? s + Math.abs(v) : s;
        }, 0);
    const extra = [
        { label: 'Responsable', valor: toma.responsable, icono: UserRound, tono: 'neutro' },
        ...(toma.nota ? [{ label: 'Nota', valor: toma.nota, icono: MessageSquare, tono: 'neutro' }] : []),
        ...(toma.estado === 'anulada'
            ? [{ label: 'Anulada', valor: toma.motivo_anulacion ?? '—', icono: Ban, tono: 'neutro' }]
            : []),
    ];
    const cifras = {
        tarjetas: [
            {
                label: 'Contados',
                valor: `${filas.length - sinContar}/${filas.length}`,
                icono: ClipboardList,
                tono: 'modulo',
                todas: true,
            },
            {
                label: 'Sin contar',
                valor: sinContar,
                icono: CircleDashed,
                tono: 'ambar',
                filtro: (f: Fila) => f.cantidad_contada === null,
            },
            {
                label: 'Con diferencia',
                valor: filas.filter((f) => f.diferencia !== null && f.diferencia !== 0).length,
                icono: Scale,
                tono: 'neutro',
                filtro: (f: Fila) => f.guardada !== null && f.guardada !== 0,
            },
            {
                label: 'Faltante',
                valor: soles(suma(-1)),
                icono: TrendingDown,
                tono: 'rojo',
                filtro: (f: Fila) => f.guardada !== null && f.guardada < 0,
            },
            {
                label: 'Sobrante',
                valor: soles(suma(1)),
                icono: TrendingUp,
                tono: 'verde',
                filtro: (f: Fila) => f.guardada !== null && f.guardada > 0,
            },
            ...extra,
        ],
    };

    const columnas = [
        {
            key: 'insumo',
            label: 'Insumo',
            getSearchValue: (f: Fila) =>
                `${f.insumo?.nombre ?? ''} ${CATEGORIAS_INSUMO[f.insumo?.categoria ?? ''] ?? ''}`,
            getSortValue: (f: Fila) => f.insumo?.nombre ?? '',
            render: (f: Fila) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Package className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{f.insumo?.nombre}</p>
                        <p className="text-xs text-warm-500">{CATEGORIAS_INSUMO[f.insumo?.categoria ?? '']}</p>
                    </div>
                </div>
            ),
        },
        {
            key: 'stock_sistema',
            label: 'Sistema',
            align: 'right',
            getSortValue: (f: Fila) => Number(f.stock_sistema),
            render: (f: Fila) => {
                const ahora = enCurso ? stock_actual[f.insumo_id] : f.stock_cierre;
                const cambio = ahora != null && Number(ahora) !== Number(f.stock_sistema);
                return (
                    <span className="whitespace-nowrap">
                        {cantidadTexto(f.stock_sistema)} {f.insumo?.unidad}
                        {cambio && (
                            <span
                                className="ml-1.5 text-xs font-semibold text-amber-600"
                                title={enCurso ? 'Stock de ahora: el cierre ajusta contra este' : 'Stock al cerrar'}
                            >
                                ({enCurso ? 'ahora' : 'al cerrar'} {cantidadTexto(ahora)})
                            </span>
                        )}
                    </span>
                );
            },
        },
        {
            key: 'contado',
            label: 'Contado',
            align: 'right',
            width: '150px',
            getSearchValue: () => '',
            getSortValue: (f: Fila) => (f.contado === '' ? null : Number(f.contado)),
            render: (f: Fila) =>
                editable ? (
                    <input
                        data-conteo
                        type="number"
                        inputMode="decimal"
                        step="0.001"
                        min="0"
                        aria-label={`Contado de ${f.insumo?.nombre ?? ''}`}
                        placeholder="—"
                        value={f.contado}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => anotar(f.id, e.target.value)}
                        onKeyDown={alSiguiente}
                        onFocus={(e) => e.currentTarget.select()}
                        className={cn(
                            'h-7 w-28 rounded-md border px-2 text-right text-sm tabular-nums outline-none focus:border-primary-600 focus:ring-2 focus:ring-primary-600/20',
                            distintos(f.contado, guardado(f)) ? 'border-amber-400 bg-amber-50' : 'border-slate-200',
                        )}
                    />
                ) : (
                    <span className="whitespace-nowrap font-semibold">
                        {f.contado === '' ? '—' : `${cantidadTexto(f.contado)} ${f.insumo?.unidad ?? ''}`}
                    </span>
                ),
        },
        {
            key: 'diferencia',
            label: enCurso ? 'Diferencia' : 'Ajuste',
            align: 'right',
            getSortValue: (f: Fila) => f.diferencia,
            render: (f: Fila) =>
                f.diferencia === null ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span
                        className={cn(
                            'whitespace-nowrap font-semibold',
                            f.diferencia < 0 && 'text-red-600',
                            f.diferencia > 0 && 'text-emerald-700',
                        )}
                    >
                        {f.diferencia > 0 && '+'}
                        {cantidadTexto(f.diferencia)} {f.insumo?.unidad}
                    </span>
                ),
        },
        {
            key: 'valor',
            label: 'Valor',
            align: 'right',
            getSortValue: valorDe,
            render: (f: Fila) => {
                const v = valorDe(f);
                return v === null ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span className={cn('whitespace-nowrap', v < 0 && 'text-red-600', v > 0 && 'text-emerald-700')}>
                        {soles(v)}
                    </span>
                );
            },
        },
        ...(editable
            ? [
                  {
                      type: 'actions',
                      width: '90px',
                      key: 'actions',
                      label: 'Acciones',
                      actions: (f: Fila) => (
                          <button
                              aria-label="Igual al sistema"
                              title="Igual al sistema"
                              onClick={() => anotar(f.id, String(Number(f.stock_sistema)))}
                              className={claseAccion('confirmar')}
                          >
                              <Equal className="h-4 w-4" />
                          </button>
                      ),
                  },
              ]
            : []),
    ];

    const estado =
        toma.estado === 'en_curso' ? (
            <Badge variant="amber">En curso</Badge>
        ) : toma.estado === 'cerrada' ? (
            <Badge variant="green">Cerrada</Badge>
        ) : (
            <Badge variant="gray">Anulada</Badge>
        );

    return (
        <AppLayout title="Tomas de inventario">
            <Head title={`Toma #${toma.id}`} />
            <PageHeader
                title={
                    <span className="inline-flex flex-wrap items-center gap-2">
                        <Link
                            href={`/sucursales/${sucursal.id}/tomas-inventario`}
                            aria-label="Volver a las tomas"
                            title="Volver a las tomas"
                            className="text-primary-700 hover:text-primary-900"
                        >
                            <ArrowLeft className="h-5 w-5" />
                        </Link>
                        Toma #{toma.id} · {alcanceToma(toma)} · {fechaCorta(toma.fecha)}
                        {estado}
                    </span>
                }
                actions={
                    enCurso && (
                        <div className="flex items-center gap-2">
                            {puede('toma.anular') && (
                                <Button
                                    variant="secondary"
                                    onClick={() => {
                                        anulacion.reset();
                                        anulacion.clearErrors();
                                        setAnulando(true);
                                    }}
                                >
                                    <Ban className="h-4 w-4" /> Anular
                                </Button>
                            )}
                            {editable && (
                                <Button
                                    variant="secondary"
                                    disabled={!sucio}
                                    loading={guardando && !cerrando}
                                    onClick={() => guardar()}
                                >
                                    <Save className="h-4 w-4" /> Guardar{sucio && ` (${cambios.length})`}
                                </Button>
                            )}
                            {puede('toma.cerrar') && (
                                <Button
                                    variant="success"
                                    onClick={() => {
                                        setError(null);
                                        setCerrando(true);
                                    }}
                                >
                                    <Scale className="h-4 w-4" /> Cerrar y ajustar
                                </Button>
                            )}
                        </div>
                    )
                }
            />

            {error && !cerrando && (
                <div className="mb-3">
                    <Alert variant="error">{error}</Alert>
                </div>
            )}

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={filas}
                    paginated={false}
                    searchPlaceholder="Buscar insumo..."
                    emptyMessage="No hay insumos con ese filtro"
                />
            </ConResumen>

            <Modal
                open={cerrando}
                onClose={() => setCerrando(false)}
                title={`Cerrar toma #${toma.id}`}
                size="md"
                mensaje="El stock de cada insumo contado quedará en lo contado. No se puede deshacer."
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setCerrando(false)}>
                            Cancelar
                        </Button>
                        <Button variant="success" loading={guardando} onClick={cerrar}>
                            Cerrar y ajustar
                        </Button>
                    </>
                }
            >
                <div className="space-y-3">
                    {error && <Alert variant="error">{error}</Alert>}
                    <div className="grid grid-cols-2 gap-2 rounded-xl bg-slate-50 p-3 text-sm">
                        <Dato
                            etiqueta={`Faltante (${faltantes.length})`}
                            valor={soles(-valorDeAjustes(faltantes))}
                            tono="text-red-600"
                        />
                        <Dato
                            etiqueta={`Sobrante (${sobrantes.length})`}
                            valor={soles(valorDeAjustes(sobrantes))}
                            tono="text-emerald-700"
                        />
                        <Dato
                            etiqueta="Diferencia"
                            valor={soles(valorDeAjustes(sobrantes) - valorDeAjustes(faltantes))}
                        />
                        <Dato etiqueta="Sin contar (no se ajustan)" valor={String(sinContar)} />
                    </div>
                    {movidos > 0 && (
                        <Alert variant="warning">
                            {movidos === 1 ? '1 insumo tuvo' : `${movidos} insumos tuvieron`} movimientos desde que
                            empezó la toma: igual quedan en lo contado.
                        </Alert>
                    )}
                    {sucio && <Alert variant="info">Se guardarán antes {cambios.length} conteos sin guardar.</Alert>}
                </div>
            </Modal>

            <AnularToma
                toma={anulando ? toma : null}
                motivo={anulacion.data.motivo}
                error={anulacion.errors.motivo}
                procesando={anulacion.processing}
                onMotivo={(m) => anulacion.setData('motivo', m)}
                onSubmit={anular}
                onClose={() => setAnulando(false)}
            />
        </AppLayout>
    );
}

function Dato({ etiqueta, valor, tono }: { etiqueta: string; valor: string; tono?: string }) {
    return (
        <div>
            <p className="text-xs text-warm-500">{etiqueta}</p>
            <p className={cn('font-semibold text-warm-900', tono)}>{valor}</p>
        </div>
    );
}

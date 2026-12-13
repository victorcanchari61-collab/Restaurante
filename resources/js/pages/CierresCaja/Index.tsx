import { Head, Link, router } from '@inertiajs/react';
import {
    ArrowDownCircle,
    ArrowUpCircle,
    CalendarDays,
    Eye,
    FileText,
    ListOrdered,
    Printer,
    Receipt,
    TrendingDown,
    TrendingUp,
    Vault,
    Wallet,
} from 'lucide-react';
import { useEffect, useState, type ChangeEvent, type ReactNode } from 'react';
import { imprimir } from '@/components/Imprimir';
import PageHeader from '@/components/PageHeader';
import SucursalDePagina from '@/components/SucursalDePagina';
import {
    Badge,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    SearchSelect,
    Spinner,
    Tabs,
    TarjetaResumen,
} from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';

interface Usuario {
    id: number;
    name: string;
}

interface Conteo {
    denominacion: string;
    cantidad: number;
}

interface Cierre {
    id: number;
    user_id: number;
    estado: 'abierta' | 'cerrada';
    monto_inicial: string;
    desde_boveda: string;
    nota_apertura: string | null;
    monto_esperado: string | null;
    monto_contado: string | null;
    arqueo: Conteo[] | null;
    fondo_siguiente: string | null;
    nota: string | null;
    created_at: string;
    cerrada_en: string | null;
    user?: Usuario;
    cerrador?: Usuario | null;
    ventas: string;
    diferencia: string | null;
    a_boveda: string | null;
}

interface Totales {
    turnos: number;
    ventas: string;
    esperado: string;
    contado: string;
    faltantes: string;
    sobrantes: string;
    a_boveda: string;
}

interface Dia extends Totales {
    fecha: string;
}

interface Filtros {
    desde: string;
    hasta: string;
    cajero: number;
    diferencia: boolean;
}

interface Movimiento {
    id: number;
    tipo: 'ingreso' | 'egreso';
    monto: string;
    concepto: string;
    created_at: string;
    user?: Usuario;
}

interface MovimientoBoveda {
    id: number;
    tipo: 'ingreso' | 'egreso';
    origen: 'apertura' | 'cierre';
    monto: string;
    concepto: string;
    estado: 'vigente' | 'anulado';
}

interface Detalle {
    caja: Omit<Cierre, 'ventas' | 'diferencia' | 'a_boveda'>;
    resumen: {
        inicial: string;
        por_metodo: Record<string, string>;
        ventas: string;
        cuentas: number;
        ingresos: string;
        egresos: string;
        efectivo_esperado: string;
    };
    movimientos: Movimiento[];
    boveda: MovimientoBoveda[];
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    cajeros: { id: number; nombre: string }[];
    filtros: Filtros;
    cierres: Cierre[];
    resumen: Totales;
    por_dia: Dia[];
    limite: number;
}

const METODOS: Record<string, string> = {
    efectivo: 'Efectivo',
    tarjeta: 'Tarjeta',
    yape: 'Yape',
    plin: 'Plin',
    transferencia: 'Transferencia',
    credito: 'Crédito',
    adelanto: 'Adelanto de reserva',
};

/** El dinero se calcula en céntimos: así 0.1 + 0.2 no da 0.30000000000000004. */
const cent = (v: string | number | null | undefined) => Math.round(Number(v || 0) * 100);
const soles = (c: number) => `S/ ${(c / 100).toFixed(2)}`;

const LIMA = 'America/Lima';
const hora = (s: string) =>
    new Date(s).toLocaleTimeString('es-PE', { timeZone: LIMA, hour: '2-digit', minute: '2-digit' });
const fecha = (s: string) =>
    new Date(s).toLocaleDateString('es-PE', { timeZone: LIMA, day: '2-digit', month: '2-digit', year: 'numeric' });
const fechaHora = (s: string) => `${fecha(s)} ${hora(s)}`;
const dia = (ymd: string) =>
    new Date(`${ymd}T12:00:00`).toLocaleDateString('es-PE', {
        weekday: 'short',
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
    });

function duracion(desde: string, hasta: string) {
    const minutos = Math.round((new Date(hasta).getTime() - new Date(desde).getTime()) / 60000);
    return minutos < 60
        ? `${minutos} min`
        : `${Math.floor(minutos / 60)} h ${String(minutos % 60).padStart(2, '0')} min`;
}

const hoy = () => new Date().toLocaleDateString('en-CA', { timeZone: LIMA });
const haceUnaSemana = () => {
    const d = new Date(`${hoy()}T12:00:00`);
    d.setDate(d.getDate() - 6);
    return d.toLocaleDateString('en-CA');
};

const rutaArchivos = (id: number) => `/cajas/${id}/cierre/archivos`;

/** Cuadra, sobrante (verde) o faltante (rojo). */
function Diferencia({ valor }: { valor: string | null }) {
    if (valor === null) return <span className="text-warm-400">—</span>;
    const c = cent(valor);
    if (c === 0) return <span className="font-semibold text-emerald-700">Cuadra</span>;

    return (
        <span className={cn('font-semibold whitespace-nowrap', c < 0 ? 'text-red-600' : 'text-emerald-700')}>
            {c < 0 ? 'Faltan ' : 'Sobran '}
            {soles(Math.abs(c))}
        </span>
    );
}

const monto = (v: string | null) => (v === null ? <span className="text-warm-400">—</span> : soles(cent(v)));

export default function CierresCajaIndex({
    sucursal,
    sucursales,
    cajeros,
    filtros,
    cierres,
    resumen,
    por_dia,
    limite,
}: Props) {
    const [f, setF] = useState(filtros);
    const [vista, setVista] = useState<'turnos' | 'dias'>('turnos');
    const [viendo, setViendo] = useState<number | null>(null);

    const filtrosPuestos =
        (f.desde !== haceUnaSemana() || f.hasta !== hoy() ? 1 : 0) + (f.cajero ? 1 : 0) + (f.diferencia ? 1 : 0);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(
            Object.entries(siguientes).filter(([, v]) => v !== '' && v !== 0 && v !== false),
        );
        router.get(`/sucursales/${sucursal.id}/cierres-caja`, query, { preserveState: true, preserveScroll: true });
    }

    const columnas = [
        {
            key: 'id',
            label: 'Turno',
            render: (c: Cierre) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <Vault className="h-4 w-4 shrink-0 text-primary-600" />#{c.id}
                    {c.estado === 'abierta' && <Badge variant="amber">Abierta</Badge>}
                </span>
            ),
        },
        {
            key: 'created_at',
            label: 'Fecha',
            getSearchValue: (c: Cierre) => fecha(c.created_at),
            render: (c: Cierre) => <span className="whitespace-nowrap">{fecha(c.created_at)}</span>,
        },
        {
            key: 'user',
            label: 'Cajero',
            getSearchValue: (c: Cierre) => `${c.user?.name ?? ''} ${c.cerrador?.name ?? ''}`,
            render: (c: Cierre) => (
                <span className="whitespace-nowrap">
                    {c.user?.name}
                    {c.cerrador && c.cerrador.id !== c.user_id && (
                        <span className="block text-xs text-warm-500">Cerró: {c.cerrador.name}</span>
                    )}
                </span>
            ),
        },
        {
            key: 'horario',
            label: 'Horario',
            render: (c: Cierre) => (
                <span className="whitespace-nowrap">
                    {hora(c.created_at)} – {c.cerrada_en ? hora(c.cerrada_en) : '…'}
                    <span className="block text-xs text-warm-500">
                        {c.cerrada_en ? duracion(c.created_at, c.cerrada_en) : 'En curso'}
                    </span>
                </span>
            ),
        },
        { key: 'monto_inicial', label: 'Inicial', align: 'right', render: (c: Cierre) => monto(c.monto_inicial) },
        {
            key: 'ventas',
            label: 'Vendido',
            align: 'right',
            render: (c: Cierre) => <span className="font-semibold">{soles(cent(c.ventas))}</span>,
        },
        { key: 'monto_esperado', label: 'Esperado', align: 'right', render: (c: Cierre) => monto(c.monto_esperado) },
        { key: 'monto_contado', label: 'Contado', align: 'right', render: (c: Cierre) => monto(c.monto_contado) },
        {
            key: 'diferencia',
            label: 'Diferencia',
            align: 'right',
            getSearchValue: (c: Cierre) =>
                c.diferencia === null ? 'abierta' : cent(c.diferencia) === 0 ? 'cuadra' : 'diferencia',
            render: (c: Cierre) => <Diferencia valor={c.diferencia} />,
        },
        { key: 'fondo_siguiente', label: 'Fondo', align: 'right', render: (c: Cierre) => monto(c.fondo_siguiente) },
        { key: 'a_boveda', label: 'A bóveda', align: 'right', render: (c: Cierre) => monto(c.a_boveda) },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Cierre) =>
                c.estado === 'abierta' ? (
                    <Link
                        href={`/sucursales/${sucursal.id}/caja`}
                        aria-label="Ver caja"
                        title="Ver caja abierta"
                        className={claseAccion('ver')}
                    >
                        <Wallet className="h-4 w-4" />
                    </Link>
                ) : (
                    <>
                        <button
                            aria-label="Ver cierre"
                            title="Ver cierre"
                            onClick={() => setViendo(c.id)}
                            className={claseAccion('ver')}
                        >
                            <Eye className="h-4 w-4" />
                        </button>
                        <button
                            type="button"
                            onClick={() => imprimir(c.id, 'ticket', rutaArchivos(c.id), `Cierre de caja #${c.id}`)}
                            aria-label="Imprimir ticket"
                            title="Ticket 80 mm"
                            className={claseAccion('imprimir')}
                        >
                            <Printer className="h-4 w-4" />
                        </button>
                        <button
                            type="button"
                            onClick={() => imprimir(c.id, 'a4', rutaArchivos(c.id), `Cierre de caja #${c.id}`)}
                            aria-label="Imprimir A4"
                            title="Hoja A4"
                            className={claseAccion('documento')}
                        >
                            <FileText className="h-4 w-4" />
                        </button>
                    </>
                ),
        },
    ];

    const columnasDia = [
        {
            key: 'fecha',
            label: 'Fecha',
            getSearchValue: (d: Dia) => dia(d.fecha),
            render: (d: Dia) => (
                <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                    <CalendarDays className="h-4 w-4 shrink-0 text-primary-600" />
                    {dia(d.fecha)}
                </span>
            ),
        },
        { key: 'turnos', label: 'Turnos', align: 'right', render: (d: Dia) => d.turnos },
        {
            key: 'ventas',
            label: 'Vendido',
            align: 'right',
            render: (d: Dia) => <span className="font-semibold">{soles(cent(d.ventas))}</span>,
        },
        { key: 'esperado', label: 'Esperado', align: 'right', render: (d: Dia) => soles(cent(d.esperado)) },
        { key: 'contado', label: 'Contado', align: 'right', render: (d: Dia) => soles(cent(d.contado)) },
        {
            key: 'faltantes',
            label: 'Faltantes',
            align: 'right',
            render: (d: Dia) => (
                <span className={cn(cent(d.faltantes) > 0 && 'font-semibold text-red-600')}>
                    {soles(cent(d.faltantes))}
                </span>
            ),
        },
        {
            key: 'sobrantes',
            label: 'Sobrantes',
            align: 'right',
            render: (d: Dia) => (
                <span className={cn(cent(d.sobrantes) > 0 && 'font-semibold text-emerald-700')}>
                    {soles(cent(d.sobrantes))}
                </span>
            ),
        },
        { key: 'a_boveda', label: 'A bóveda', align: 'right', render: (d: Dia) => soles(cent(d.a_boveda)) },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            actions: (d: Dia) => (
                <button
                    aria-label="Ver turnos del día"
                    title="Ver turnos del día"
                    onClick={() => {
                        setVista('turnos');
                        buscar({ desde: d.fecha, hasta: d.fecha });
                    }}
                    className={claseAccion('ver')}
                >
                    <Eye className="h-4 w-4" />
                </button>
            ),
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
            <SearchSelect
                label="Cajero"
                clearable={false}
                value={f.cajero}
                onChange={(id: number) => id !== f.cajero && buscar({ cajero: id })}
                options={[{ value: 0, label: 'Todos' }, ...cajeros.map((c) => ({ value: c.id, label: c.nombre }))]}
            />
            <label className="flex items-center gap-2 text-sm text-gray-700">
                <input
                    type="checkbox"
                    checked={f.diferencia}
                    onChange={(e) => buscar({ diferencia: e.target.checked })}
                    className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                />
                Solo con diferencia
            </label>
        </>
    );
    const restablecer = () => buscar({ desde: haceUnaSemana(), hasta: hoy(), cajero: 0, diferencia: false });

    return (
        <AppLayout title="Cierres de caja">
            <Head title="Cierres de caja" />
            <PageHeader
                title={`Cierres de caja · ${sucursal.nombre}`}
                actions={
                    <>
                        {cierres.length >= limite && <Badge variant="amber">Últimos {limite} del periodo</Badge>}
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) =>
                                    router.get(`/sucursales/${id}/cierres-caja`, { desde: f.desde, hasta: f.hasta })
                                }
                            />
                        )}
                    </>
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'turnos', label: 'Turnos', icon: ListOrdered },
                        { key: 'dias', label: 'Resumen por día', icon: CalendarDays },
                    ]}
                    value={vista}
                    onChange={setVista}
                />
            </div>

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen label="Turnos" valor={resumen.turnos} icono={Vault} tono="modulo" />
                        <TarjetaResumen
                            label="Total vendido"
                            valor={soles(cent(resumen.ventas))}
                            icono={TrendingUp}
                            tono="verde"
                        />
                        <TarjetaResumen
                            label="Faltantes"
                            valor={soles(cent(resumen.faltantes))}
                            icono={TrendingDown}
                            tono="rojo"
                        />
                        <TarjetaResumen
                            label="Sobrantes"
                            valor={soles(cent(resumen.sobrantes))}
                            icono={Receipt}
                            tono="ambar"
                        />
                    </>
                }
            >
                {vista === 'turnos' ? (
                    <DataTable
                        key="turnos"
                        columns={columnas}
                        rows={cierres}
                        searchPlaceholder="Buscar por turno, fecha o cajero..."
                        emptyMessage="No hay turnos de caja en el periodo"
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={restablecer}
                        filtrosExtra={filtrosExtra}
                    />
                ) : (
                    <DataTable
                        key="dias"
                        columns={columnasDia}
                        rows={por_dia}
                        keyField="fecha"
                        numbered={false}
                        searchPlaceholder="Buscar por fecha..."
                        emptyMessage="No hay turnos de caja en el periodo"
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={restablecer}
                        filtrosExtra={filtrosExtra}
                    />
                )}
            </ConResumen>

            {viendo !== null && <DetalleCierre id={viendo} onClose={() => setViendo(null)} />}
        </AppLayout>
    );
}

function DetalleCierre({ id, onClose }: { id: number; onClose: () => void }) {
    const [detalle, setDetalle] = useState<Detalle | null>(null);
    const [error, setError] = useState(false);

    useEffect(() => {
        let vigente = true;
        fetch(`/cajas/${id}/cierre`, { headers: { Accept: 'application/json' } })
            .then((r) => (r.ok ? (r.json() as Promise<{ data: Detalle }>) : Promise.reject()))
            .then(({ data }) => vigente && setDetalle(data))
            .catch(() => vigente && setError(true));
        return () => {
            vigente = false;
        };
    }, [id]);

    return (
        <Modal
            open
            onClose={onClose}
            title={`Cierre de caja · Turno #${id}`}
            size="2xl"
            footer={
                <>
                    <Button
                        variant="secondary"
                        onClick={() => imprimir(id, 'ticket', rutaArchivos(id), `Cierre de caja #${id}`)}
                    >
                        <Printer className="h-4 w-4" /> Ticket
                    </Button>
                    <Button
                        variant="secondary"
                        onClick={() => imprimir(id, 'a4', rutaArchivos(id), `Cierre de caja #${id}`)}
                    >
                        <FileText className="h-4 w-4" /> A4
                    </Button>
                    <Button onClick={onClose}>Cerrar</Button>
                </>
            }
        >
            {error ? (
                <p className="py-8 text-center text-sm text-red-600">No se pudo cargar el cierre.</p>
            ) : detalle === null ? (
                <div className="flex justify-center py-10">
                    <Spinner />
                </div>
            ) : (
                <ContenidoCierre detalle={detalle} />
            )}
        </Modal>
    );
}

function ContenidoCierre({ detalle }: { detalle: Detalle }) {
    const { caja, resumen: r, movimientos, boveda } = detalle;
    const contado = cent(caja.monto_contado);
    const esperado = cent(caja.monto_esperado);
    const fondo = caja.fondo_siguiente === null ? null : cent(caja.fondo_siguiente);
    const arqueo = caja.arqueo ?? [];
    const metodos = Object.keys(METODOS).filter((m) => r.por_metodo[m] !== undefined);
    const alCerrar = boveda.filter((m) => m.origen === 'cierre');
    const alAbrir = boveda.filter((m) => m.origen === 'apertura');

    return (
        <div className="space-y-4 text-sm">
            <dl className="grid grid-cols-2 gap-3 rounded-xl border border-primary-100 bg-primary-50/60 p-3 sm:grid-cols-4">
                <Dato label="Cajero">{caja.user?.name}</Dato>
                {caja.cerrador && caja.cerrador.id !== caja.user_id && <Dato label="Cerró">{caja.cerrador.name}</Dato>}
                <Dato label="Apertura">{fechaHora(caja.created_at)}</Dato>
                <Dato label="Cierre">{caja.cerrada_en ? fechaHora(caja.cerrada_en) : '—'}</Dato>
                <Dato label="Duración">{caja.cerrada_en ? duracion(caja.created_at, caja.cerrada_en) : '—'}</Dato>
            </dl>

            <div className="grid gap-4 md:grid-cols-2">
                <Bloque titulo="Ventas por método de pago">
                    {metodos.length === 0 && <Vacio>Sin ventas.</Vacio>}
                    {metodos.map((m) => (
                        <Linea key={m} etiqueta={METODOS[m]} valor={soles(cent(r.por_metodo[m]))} />
                    ))}
                    <Linea
                        etiqueta={`Total vendido (${r.cuentas} ${r.cuentas === 1 ? 'cuenta' : 'cuentas'})`}
                        valor={soles(cent(r.ventas))}
                        fuerte
                    />
                </Bloque>

                <Bloque titulo="Efectivo">
                    <Linea etiqueta="Fondo inicial" valor={soles(cent(r.inicial))} />
                    <Linea etiqueta="Ventas en efectivo" valor={`+ ${soles(cent(r.por_metodo.efectivo))}`} />
                    <Linea etiqueta="Ingresos" valor={`+ ${soles(cent(r.ingresos))}`} />
                    <Linea etiqueta="Egresos" valor={`− ${soles(cent(r.egresos))}`} />
                    <Linea etiqueta="Esperado" valor={soles(esperado)} fuerte />
                    <Linea etiqueta="Contado" valor={soles(contado)} />
                    <div className="flex items-center justify-between py-1">
                        <span className="text-warm-500">Diferencia</span>
                        <Diferencia valor={String((contado - esperado) / 100)} />
                    </div>
                </Bloque>
            </div>

            <Bloque titulo="Ingresos y egresos de caja">
                {movimientos.length === 0 ? (
                    <Vacio>Sin movimientos de efectivo.</Vacio>
                ) : (
                    <ul className="divide-y divide-slate-100">
                        {movimientos.map((m) => (
                            <li key={m.id} className="flex items-center gap-2 py-1.5">
                                {m.tipo === 'ingreso' ? (
                                    <ArrowDownCircle className="h-4 w-4 shrink-0 text-emerald-600" />
                                ) : (
                                    <ArrowUpCircle className="h-4 w-4 shrink-0 text-red-500" />
                                )}
                                <span className="min-w-0 flex-1 truncate text-warm-700">
                                    {m.concepto}
                                    <span className="ml-1 text-xs text-warm-400">
                                        {hora(m.created_at)}
                                        {m.user && ` · ${m.user.name}`}
                                    </span>
                                </span>
                                <span
                                    className={cn(
                                        'font-semibold',
                                        m.tipo === 'ingreso' ? 'text-emerald-700' : 'text-red-600',
                                    )}
                                >
                                    {m.tipo === 'ingreso' ? '+' : '−'} {soles(cent(m.monto))}
                                </span>
                            </li>
                        ))}
                    </ul>
                )}
            </Bloque>

            <div className="grid gap-4 md:grid-cols-2">
                <Bloque titulo="Arqueo">
                    {arqueo.length === 0 ? (
                        <Vacio>Se contó sin detallar billetes y monedas.</Vacio>
                    ) : (
                        <>
                            {arqueo.map((c) => (
                                <Linea
                                    key={c.denominacion}
                                    etiqueta={`${c.cantidad} × ${soles(cent(c.denominacion))}`}
                                    valor={soles(cent(c.denominacion) * c.cantidad)}
                                />
                            ))}
                            <Linea etiqueta="Total contado" valor={soles(contado)} fuerte />
                        </>
                    )}
                </Bloque>

                <Bloque titulo="Fondo y bóveda">
                    {fondo !== null && <Linea etiqueta="Quedó de fondo" valor={soles(fondo)} />}
                    {alCerrar.length === 0 && fondo !== null && (
                        <Linea etiqueta="Enviado a la bóveda" valor={soles(contado - fondo)} />
                    )}
                    {alCerrar.map((m) => (
                        <Linea
                            key={m.id}
                            etiqueta={`Enviado a la bóveda${m.estado === 'anulado' ? ' (anulado)' : ''}`}
                            valor={soles(cent(m.monto))}
                        />
                    ))}
                    {alAbrir.map((m) => (
                        <Linea key={m.id} etiqueta="Traído de la bóveda al abrir" valor={soles(cent(m.monto))} tenue />
                    ))}
                </Bloque>
            </div>

            {(caja.nota_apertura || caja.nota) && (
                <Bloque titulo="Notas">
                    {caja.nota_apertura && <Linea etiqueta="Apertura" valor={caja.nota_apertura} />}
                    {caja.nota && <Linea etiqueta="Cierre" valor={caja.nota} />}
                </Bloque>
            )}
        </div>
    );
}

function Dato({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div>
            <dt className="text-xs text-warm-500">{label}</dt>
            <dd className="font-medium text-warm-900">{children || '—'}</dd>
        </div>
    );
}

function Bloque({ titulo, children }: { titulo: string; children: ReactNode }) {
    return (
        <section className="rounded-xl border border-slate-200 bg-white p-3">
            <h3 className="mb-1 font-bold text-warm-800">{titulo}</h3>
            {children}
        </section>
    );
}

function Vacio({ children }: { children: ReactNode }) {
    return <p className="py-2 text-center text-xs text-warm-400">{children}</p>;
}

function Linea({
    etiqueta,
    valor,
    fuerte,
    tenue,
}: {
    etiqueta: string;
    valor: string;
    fuerte?: boolean;
    tenue?: boolean;
}) {
    return (
        <div className={cn('flex items-center justify-between gap-3 py-1', fuerte && 'border-t border-slate-200 pt-2')}>
            <span className={cn('text-warm-500', fuerte && 'font-semibold text-warm-800', tenue && 'text-xs')}>
                {etiqueta}
            </span>
            <span
                className={cn('text-right font-semibold text-warm-800', fuerte && 'font-extrabold', tenue && 'text-xs')}
            >
                {valor}
            </span>
        </div>
    );
}

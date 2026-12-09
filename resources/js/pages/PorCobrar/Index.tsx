import { Head, useForm } from '@inertiajs/react';
import { AlarmClock, Ban, CalendarClock, CircleCheck, Eye, HandCoins, Handshake, Wallet } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { METODOS, soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Abono {
    id: number;
    metodo: string;
    monto: string;
    caja_movimiento_id: number | null;
    cuenta_movimiento_id: number | null;
    nota: string | null;
    estado: 'vigente' | 'anulado';
    motivo_anulacion: string | null;
    created_at: string;
    user?: { name: string } | null;
}

interface CuentaCobrar {
    id: number;
    sucursal_id: number;
    pedido_id: number | null;
    fecha: string;
    vence_en: string;
    monto: string;
    abonado: string;
    estado: 'pendiente' | 'pagada' | 'anulada';
    motivo_anulacion: string | null;
    cliente?: { nombre: string; num_doc: string | null } | null;
    comprobante?: { serie: string; numero: number } | null;
    abonos?: Abono[] | null;
}

interface Props {
    cuentas_cobrar: CuentaCobrar[];
    sucursales: { id: number; nombre: string }[];
    cuentas: { id: number; nombre: string }[];
    cajas_abiertas: number[];
    metodos: string[];
    hoy: string;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const fecha = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
const saldo = (c: CuentaCobrar) => (c.estado === 'anulada' ? 0 : Number(c.monto) - Number(c.abonado));
const pendiente = (c: CuentaCobrar) => c.estado === 'pendiente';
const documento = (c: CuentaCobrar) =>
    [c.pedido_id && `Venta #${c.pedido_id}`, c.comprobante && `${c.comprobante.serie}-${c.comprobante.numero}`]
        .filter(Boolean)
        .join(' · ');

function sumarDias(f: string, n: number) {
    const d = new Date(`${f}T12:00:00`);
    d.setDate(d.getDate() + n);
    return d.toISOString().slice(0, 10);
}

/** Qué se anula: un abono o toda la cuenta. */
type Anulando = { tipo: 'abono'; abono: Abono } | { tipo: 'cuenta'; cuenta: CuentaCobrar };

export default function PorCobrarIndex({ cuentas_cobrar, sucursales, cuentas, cajas_abiertas, metodos, hoy }: Props) {
    const puede = usePermisos();
    const [sucursal, setSucursal] = useState(0);
    const [abonando, setAbonando] = useState<CuentaCobrar | null>(null);
    const [viendo, setViendo] = useState<number | null>(null);
    const [anulando, setAnulando] = useState<Anulando | null>(null);
    const abono = useForm({ metodo: 'efectivo', monto: '', cuenta_id: '' as number | '', operacion: '', nota: '' });
    const anulacion = useForm({ motivo: '' });

    const semana = sumarDias(hoy, 7);
    const vencida = (c: CuentaCobrar) => pendiente(c) && c.vence_en.slice(0, 10) < hoy;
    const porVencer = (c: CuentaCobrar) => pendiente(c) && !vencida(c) && c.vence_en.slice(0, 10) <= semana;

    const filas = sucursal ? cuentas_cobrar.filter((c) => c.sucursal_id === sucursal) : cuentas_cobrar;
    const nombreSucursal = (id: number) => sucursales.find((s) => s.id === id)?.nombre ?? '—';
    const detalle = cuentas_cobrar.find((c) => c.id === viendo) ?? null;
    const cajaAbierta = abonando ? cajas_abiertas.includes(abonando.sucursal_id) : false;

    function abrirAbono(c: CuentaCobrar) {
        abono.setData({ metodo: 'efectivo', monto: saldo(c).toFixed(2), cuenta_id: '', operacion: '', nota: '' });
        abono.clearErrors();
        setAbonando(c);
    }

    function abonar(e: FormEvent) {
        e.preventDefault();
        if (!abonando) return;
        abono.transform((x) => {
            const cuenta = x.metodo !== 'efectivo' && x.cuenta_id ? x.cuenta_id : null;
            return { ...x, cuenta_id: cuenta, operacion: cuenta ? x.operacion : null, nota: x.nota || null };
        });
        abono.post(`/cuentas-por-cobrar/${abonando.id}/abonos`, {
            preserveScroll: true,
            onSuccess: () => setAbonando(null),
        });
    }

    function abrirAnulacion(a: Anulando) {
        anulacion.reset();
        anulacion.clearErrors();
        setAnulando(a);
    }

    function anular(e: FormEvent) {
        e.preventDefault();
        if (!anulando) return;
        const url =
            anulando.tipo === 'abono'
                ? `/abonos/${anulando.abono.id}/anulacion`
                : `/cuentas-por-cobrar/${anulando.cuenta.id}/anulacion`;
        anulacion.post(url, { preserveScroll: true, onSuccess: () => setAnulando(null) });
    }

    const suma = (l: CuentaCobrar[]) => l.reduce((t, c) => t + saldo(c), 0);
    const pendientes = filas.filter(pendiente);
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (c: CuentaCobrar) => boolean) => {
        const lista = filas.filter(filtro);
        return {
            label: `${label} (${lista.length})`,
            valor: soles(suma(lista)),
            icono,
            tono,
            filtro,
            parte: pendientes.length ? lista.length / pendientes.length : 0,
        };
    };
    const porCliente = new Map<string, number>();
    pendientes.forEach((c) => {
        const n = c.cliente?.nombre ?? '—';
        porCliente.set(n, (porCliente.get(n) ?? 0) + saldo(c));
    });
    const cobradas = filas.filter((c) => c.estado === 'pagada');
    const cifras = {
        tarjetas: [
            { ...tarjeta('Por cobrar', Wallet, 'modulo', pendiente), parte: undefined },
            tarjeta('Vencido', AlarmClock, 'rojo', vencida),
            tarjeta('Vence en 7 días', CalendarClock, 'ambar', porVencer),
            {
                label: `Cobradas (${cobradas.length})`,
                valor: soles(cobradas.reduce((t, c) => t + Number(c.monto), 0)),
                icono: CircleCheck,
                tono: 'verde',
                filtro: (c: CuentaCobrar) => c.estado === 'pagada',
            },
        ],
        reparto: {
            titulo: 'Por cliente',
            formato: soles,
            partes: [...porCliente]
                .sort((a, b) => b[1] - a[1])
                .map(([n, v], i) => ({ nombre: n, valor: v, color: COLORES[i % COLORES.length] })),
        },
    };

    const estado = (c: CuentaCobrar) => {
        if (c.estado === 'anulada')
            return (
                <span title={c.motivo_anulacion ?? ''}>
                    <Badge variant="gray">Anulada</Badge>
                </span>
            );
        if (c.estado === 'pagada') return <Badge variant="green">Pagada</Badge>;
        if (vencida(c)) return <Badge variant="red">Vencida</Badge>;
        return <Badge variant="amber">Pendiente</Badge>;
    };

    const columnas = [
        {
            key: 'cliente',
            label: 'Cliente',
            getSearchValue: (c: CuentaCobrar) =>
                `${c.cliente?.nombre ?? ''} ${c.cliente?.num_doc ?? ''} ${documento(c)}`,
            render: (c: CuentaCobrar) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Handshake className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p
                            className={cn(
                                'font-medium text-warm-900',
                                c.estado === 'anulada' && 'line-through opacity-60',
                            )}
                        >
                            {c.cliente?.nombre ?? '—'}
                        </p>
                        <p className="text-xs text-warm-500">{documento(c) || `Cuenta #${c.id}`}</p>
                    </div>
                </div>
            ),
        },
        ...(sucursales.length > 1
            ? [{ key: 'sucursal', label: 'Sucursal', render: (c: CuentaCobrar) => nombreSucursal(c.sucursal_id) }]
            : []),
        {
            key: 'fecha',
            label: 'Fecha',
            render: (c: CuentaCobrar) => <span className="whitespace-nowrap">{fecha(c.fecha)}</span>,
        },
        {
            key: 'vence_en',
            label: 'Vence',
            render: (c: CuentaCobrar) => (
                <span
                    className={cn(
                        'inline-flex items-center gap-1.5 whitespace-nowrap',
                        vencida(c) && 'font-semibold text-red-600',
                    )}
                >
                    {fecha(c.vence_en)}
                    {porVencer(c) && <Badge variant="amber">Pronto</Badge>}
                </span>
            ),
        },
        { key: 'monto', label: 'Total', align: 'right', render: (c: CuentaCobrar) => soles(c.monto) },
        { key: 'abonado', label: 'Abonado', align: 'right', render: (c: CuentaCobrar) => soles(c.abonado) },
        {
            key: 'saldo',
            label: 'Saldo',
            align: 'right',
            getSortValue: saldo,
            render: (c: CuentaCobrar) => <span className="font-semibold whitespace-nowrap">{soles(saldo(c))}</span>,
        },
        { key: 'estado', label: 'Estado', render: estado },
        {
            type: 'actions',
            width: '120px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: CuentaCobrar) => (
                <>
                    <button
                        aria-label="Ver abonos"
                        title="Ver abonos"
                        onClick={() => setViendo(c.id)}
                        className={claseAccion('ver')}
                    >
                        <Eye className="h-4 w-4" />
                    </button>
                    {pendiente(c) && puede('porcobrar.cobrar') && (
                        <button
                            aria-label="Registrar abono"
                            title="Registrar abono"
                            onClick={() => abrirAbono(c)}
                            className={claseAccion('confirmar')}
                        >
                            <HandCoins className="h-4 w-4" />
                        </button>
                    )}
                    {pendiente(c) && Number(c.abonado) === 0 && puede('porcobrar.anular') && (
                        <button
                            aria-label="Anular"
                            title="Anular"
                            onClick={() => abrirAnulacion({ tipo: 'cuenta', cuenta: c })}
                            className={claseAccion('anular')}
                        >
                            <Ban className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    return (
        <AppLayout title="Cuentas por cobrar">
            <Head title="Cuentas por cobrar" />
            <PageHeader
                title="Cuentas por cobrar"
                actions={
                    sucursales.length > 1 && (
                        <div className="w-52">
                            <Select
                                value={sucursal}
                                icon={null}
                                aria-label="Sucursal"
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => setSucursal(Number(e.target.value))}
                                options={[
                                    { value: 0, label: 'Todas las sucursales' },
                                    ...sucursales.map((s) => ({ value: s.id, label: s.nombre })),
                                ]}
                            />
                        </div>
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={filas} searchPlaceholder="Buscar por cliente o documento..." />
            </ConResumen>

            <Modal
                open={abonando !== null}
                onClose={() => setAbonando(null)}
                title="Registrar abono"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbonando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-abono" loading={abono.processing}>
                            Registrar abono
                        </Button>
                    </>
                }
            >
                <form id="form-abono" onSubmit={abonar} className="grid grid-cols-2 gap-3">
                    <p className="col-span-2 text-sm text-warm-600">
                        {abonando?.cliente?.nombre} · debe {abonando && soles(saldo(abonando))}
                    </p>
                    <Select
                        label="Método"
                        icon={null}
                        value={abono.data.metodo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => abono.setData('metodo', e.target.value)}
                        error={abono.errors.metodo}
                        options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                    />
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={abono.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => abono.setData('monto', e.target.value)}
                        error={abono.errors.monto}
                    />
                    {abono.data.metodo === 'efectivo' ? (
                        <p className={cn('col-span-2 text-sm', cajaAbierta ? 'text-warm-600' : 'text-red-600')}>
                            {cajaAbierta
                                ? `Entra a la caja de ${abonando ? nombreSucursal(abonando.sucursal_id) : ''}.`
                                : 'No hay caja abierta en esta sucursal.'}
                        </p>
                    ) : (
                        <>
                            <Select
                                label="Entra a la cuenta"
                                icon={null}
                                value={abono.data.cuenta_id}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    abono.setData('cuenta_id', e.target.value ? Number(e.target.value) : '')
                                }
                                error={abono.errors.cuenta_id}
                                options={[
                                    { value: '', label: 'Elige…' },
                                    ...cuentas.map((c) => ({ value: c.id, label: c.nombre })),
                                ]}
                            />
                            <Input
                                label="N° de operación"
                                maxLength={40}
                                value={abono.data.operacion}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    abono.setData('operacion', e.target.value)
                                }
                                error={abono.errors.operacion}
                            />
                        </>
                    )}
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            value={abono.data.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => abono.setData('nota', e.target.value)}
                            error={abono.errors.nota}
                        />
                    </div>
                </form>
            </Modal>

            <Modal
                open={detalle !== null}
                onClose={() => setViendo(null)}
                title={`Abonos · ${detalle?.cliente?.nombre ?? ''}`}
                size="lg"
                footer={
                    <Button variant="secondary" onClick={() => setViendo(null)}>
                        Cerrar
                    </Button>
                }
            >
                {detalle && (
                    <div className="space-y-3">
                        <div className="grid grid-cols-3 gap-2 rounded-xl bg-slate-50 p-3 text-sm">
                            <Dato etiqueta="Total" valor={soles(detalle.monto)} />
                            <Dato etiqueta="Abonado" valor={soles(detalle.abonado)} />
                            <Dato etiqueta="Saldo" valor={soles(saldo(detalle))} />
                        </div>
                        {(detalle.abonos ?? []).length === 0 ? (
                            <Alert variant="info">Aún no tiene abonos.</Alert>
                        ) : (
                            <ul className="divide-y divide-slate-100 rounded-xl border border-slate-200 text-sm">
                                {(detalle.abonos ?? []).map((a) => (
                                    <li key={a.id} className="flex items-center justify-between gap-3 px-3 py-2">
                                        <div className={cn('min-w-0', a.estado === 'anulado' && 'opacity-60')}>
                                            <p className="font-medium text-warm-900">
                                                <span className={cn(a.estado === 'anulado' && 'line-through')}>
                                                    {soles(a.monto)}
                                                </span>{' '}
                                                · {METODOS[a.metodo] ?? a.metodo}
                                                {a.caja_movimiento_id ? ' · caja' : ' · cuenta'}
                                            </p>
                                            <p className="truncate text-xs text-warm-500">
                                                {new Date(a.created_at).toLocaleString('es-PE', {
                                                    dateStyle: 'short',
                                                    timeStyle: 'short',
                                                })}
                                                {a.user && ` · ${a.user.name}`}
                                                {a.nota && ` · ${a.nota}`}
                                                {a.estado === 'anulado' && ` · anulado: ${a.motivo_anulacion ?? ''}`}
                                            </p>
                                        </div>
                                        {a.estado === 'vigente' && puede('porcobrar.anular') && (
                                            <button
                                                aria-label="Anular abono"
                                                title="Anular abono"
                                                onClick={() => abrirAnulacion({ tipo: 'abono', abono: a })}
                                                className={claseAccion('anular')}
                                            >
                                                <Ban className="h-4 w-4" />
                                            </button>
                                        )}
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                )}
            </Modal>

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title={anulando?.tipo === 'abono' ? 'Anular abono' : 'Anular cuenta por cobrar'}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-anular-cobro" loading={anulacion.processing}>
                            Anular
                        </Button>
                    </>
                }
            >
                <form id="form-anular-cobro" onSubmit={anular} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        {anulando?.tipo === 'abono'
                            ? `Abono de ${soles(anulando.abono.monto)}`
                            : anulando && `${anulando.cuenta.cliente?.nombre ?? ''} · ${soles(anulando.cuenta.monto)}`}
                    </p>
                    <Input
                        label="Motivo"
                        placeholder="Registrado por error…"
                        value={anulacion.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => anulacion.setData('motivo', e.target.value)}
                        error={anulacion.errors.motivo}
                        autoFocus
                    />
                </form>
            </Modal>
        </AppLayout>
    );
}

function Dato({ etiqueta, valor }: { etiqueta: string; valor: string }) {
    return (
        <div>
            <p className="text-xs text-warm-500">{etiqueta}</p>
            <p className="font-semibold text-warm-900">{valor}</p>
        </div>
    );
}

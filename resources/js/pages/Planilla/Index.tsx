import { Head, router, useForm } from '@inertiajs/react';
import { Ban, CalendarDays, HandCoins, Hourglass, Wallet } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { METODOS, soles } from '@/lib/compras';
import { PERIODOS } from '@/lib/personal';
import { usePermisos } from '@/lib/permisos';

type Tipo = 'adelanto' | 'sueldo';

interface Pago {
    id: number;
    empleado_id: number;
    tipo: Tipo;
    fecha: string;
    desde: string | null;
    hasta: string | null;
    monto: string;
    bonos: string;
    descuentos: string;
    adelantos: string;
    total: string;
    metodo: string;
    gasto_id: number | null;
    descontado_en: number | null;
    estado: 'registrado' | 'anulado';
    nota: string | null;
    empleado?: { nombre: string };
}

interface Empleado {
    id: number;
    nombre: string;
    sueldo: string;
    periodo_pago: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    pagos: Pago[];
    empleados: Empleado[];
    caja_abierta: boolean;
    metodos: string[];
    hoy: string;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const corta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}`;
const pendiente = (p: Pago) => p.tipo === 'adelanto' && p.estado === 'registrado' && p.descontado_en === null;

export default function PlanillaIndex({ sucursal, sucursales, pagos, empleados, caja_abierta, metodos, hoy }: Props) {
    const puede = usePermisos();
    const [tipo, setTipo] = useState<Tipo | null>(null);
    const [anulando, setAnulando] = useState<Pago | null>(null);
    const mes = `${hoy.slice(0, 7)}-01`;
    const vacio = {
        empleado_id: '' as number | '',
        monto: '',
        bonos: '',
        descuentos: '',
        desde: mes,
        hasta: hoy,
        metodo: 'efectivo',
        desde_caja: false,
        nota: '',
    };
    const form = useForm(vacio);
    const anulacion = useForm({ motivo: '' });
    const puedeCaja = caja_abierta && form.data.metodo === 'efectivo';

    const adelantosDe = (id: number | '') =>
        pagos.filter((p) => p.empleado_id === id && pendiente(p)).reduce((t, p) => t + Number(p.total), 0);
    const adelantos = tipo === 'sueldo' ? adelantosDe(form.data.empleado_id) : 0;
    const neto =
        Number(form.data.monto || 0) + Number(form.data.bonos || 0) - Number(form.data.descuentos || 0) - adelantos;

    function abrir(t: Tipo) {
        form.setData(vacio);
        form.clearErrors();
        setTipo(t);
    }

    function elegir(id: number) {
        const e = empleados.find((x) => x.id === Number(id));
        form.setData((d) => ({ ...d, empleado_id: e?.id ?? '', monto: tipo === 'sueldo' && e ? e.sueldo : d.monto }));
    }

    function pagar(ev: FormEvent) {
        ev.preventDefault();
        form.transform((d) => ({
            ...d,
            tipo,
            bonos: d.bonos || '0',
            descuentos: d.descuentos || '0',
            desde: tipo === 'sueldo' ? d.desde : null,
            hasta: tipo === 'sueldo' ? d.hasta : null,
            desde_caja: puedeCaja && d.desde_caja,
            nota: d.nota || null,
        }));
        form.post(`/sucursales/${sucursal.id}/planilla`, { preserveScroll: true, onSuccess: () => setTipo(null) });
    }

    function anular(ev: FormEvent) {
        ev.preventDefault();
        if (!anulando) return;
        anulacion.post(`/planilla/${anulando.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(null),
        });
    }

    const vigentes = pagos.filter((p) => p.estado === 'registrado');
    const delMes = vigentes.filter((p) => p.fecha.slice(0, 10) >= mes);
    const suma = (l: Pago[]) => l.reduce((t, p) => t + Number(p.total), 0);
    const total = pagos.length;
    const tarjeta = (
        label: string,
        icono: unknown,
        tono: string,
        filtro: (p: Pago) => boolean,
        valor: string | number,
    ) => {
        const n = pagos.filter(filtro).length;
        return { label, valor, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const porEmpleado = new Map<string, number>();
    delMes.forEach((p) => {
        const n = p.empleado?.nombre ?? '—';
        porEmpleado.set(n, (porEmpleado.get(n) ?? 0) + Number(p.total));
    });
    const cifras = {
        tarjetas: [
            { label: 'Pagos', valor: total, icono: Wallet, tono: 'modulo', todas: true },
            tarjeta(
                'Pagado este mes',
                CalendarDays,
                'ambar',
                (p) => p.estado === 'registrado' && p.fecha.slice(0, 10) >= mes,
                soles(suma(delMes)),
            ),
            tarjeta('Adelantos por descontar', Hourglass, 'neutro', pendiente, soles(suma(pagos.filter(pendiente)))),
            tarjeta(
                'Anulados',
                Ban,
                'rojo',
                (p) => p.estado === 'anulado',
                pagos.filter((p) => p.estado === 'anulado').length,
            ),
        ],
        reparto: {
            titulo: 'Pagado este mes por empleado',
            formato: soles,
            partes: [...porEmpleado]
                .sort((a, b) => b[1] - a[1])
                .map(([n, v], i) => ({ nombre: n, valor: v, color: COLORES[i % COLORES.length] })),
        },
    };

    const columnas = [
        {
            key: 'fecha',
            label: 'Fecha',
            render: (p: Pago) => <span className="whitespace-nowrap">{corta(p.fecha)}</span>,
        },
        {
            key: 'empleado',
            label: 'Empleado',
            getSearchValue: (p: Pago) => p.empleado?.nombre ?? '',
            render: (p: Pago) => (
                <span
                    className={cn(
                        'font-medium whitespace-nowrap text-warm-900',
                        p.estado === 'anulado' && 'line-through opacity-60',
                    )}
                >
                    {p.empleado?.nombre}
                </span>
            ),
        },
        {
            key: 'tipo',
            label: 'Concepto',
            render: (p: Pago) =>
                p.tipo === 'adelanto' ? (
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        Adelanto
                        {pendiente(p) && <Badge variant="amber">Por descontar</Badge>}
                    </span>
                ) : (
                    <span className="whitespace-nowrap">
                        Sueldo {p.desde && corta(p.desde)}–{p.hasta && corta(p.hasta)}
                    </span>
                ),
        },
        {
            key: 'detalle',
            label: 'Detalle',
            render: (p: Pago) =>
                p.tipo === 'sueldo' ? (
                    <span className="text-xs whitespace-nowrap text-warm-600">
                        {soles(p.monto)}
                        {Number(p.bonos) > 0 && ` + ${soles(p.bonos)}`}
                        {Number(p.descuentos) > 0 && ` − ${soles(p.descuentos)}`}
                        {Number(p.adelantos) > 0 && ` − adel. ${soles(p.adelantos)}`}
                    </span>
                ) : (
                    '—'
                ),
        },
        { key: 'metodo', label: 'Pagado con', render: (p: Pago) => METODOS[p.metodo] ?? p.metodo },
        {
            key: 'total',
            label: 'Total',
            align: 'right',
            getSortValue: (p: Pago) => Number(p.total),
            render: (p: Pago) => <span className="font-semibold whitespace-nowrap">{soles(p.total)}</span>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Pago) =>
                p.estado === 'registrado' &&
                puede('planilla.anular') && (
                    <button
                        aria-label="Anular"
                        title={p.descontado_en ? 'Ya se descontó en un sueldo' : 'Anular'}
                        disabled={p.descontado_en !== null}
                        onClick={() => {
                            anulacion.reset();
                            anulacion.clearErrors();
                            setAnulando(p);
                        }}
                        className={cn(
                            claseAccion('anular'),
                            p.descontado_en !== null && 'pointer-events-none opacity-40',
                        )}
                    >
                        <Ban className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    const campo = (k: 'monto' | 'bonos' | 'descuentos' | 'desde' | 'hasta' | 'nota') => ({
        value: form.data[k],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(k, e.target.value),
        error: form.errors[k],
    });
    const elegido = empleados.find((e) => e.id === form.data.empleado_id);

    return (
        <AppLayout title="Pagos al personal">
            <Head title="Pagos al personal" />
            <PageHeader
                title={`Pagos al personal · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/planilla`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('planilla.pagar') && (
                            <>
                                <Button variant="secondary" onClick={() => abrir('adelanto')}>
                                    Adelanto
                                </Button>
                                <Button onClick={() => abrir('sueldo')}>
                                    <HandCoins className="h-4 w-4" /> Pagar sueldo
                                </Button>
                            </>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={pagos} searchPlaceholder="Buscar por empleado..." />
            </ConResumen>

            <Modal
                open={tipo !== null}
                onClose={() => setTipo(null)}
                title={tipo === 'sueldo' ? 'Pagar sueldo' : 'Adelanto'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setTipo(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-pago" loading={form.processing}>
                            Registrar · {soles(Math.max(0, neto))}
                        </Button>
                    </>
                }
            >
                <form id="form-pago" onSubmit={pagar} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <SearchSelect
                            label="Empleado"
                            value={form.data.empleado_id}
                            onChange={elegir}
                            error={form.errors.empleado_id}
                            options={empleados.map((e) => ({
                                value: e.id,
                                label: e.nombre,
                                detalle: `${soles(e.sueldo)} ${PERIODOS[e.periodo_pago]?.toLowerCase() ?? ''}`,
                            }))}
                        />
                    </div>
                    {tipo === 'sueldo' && (
                        <>
                            <Input label="Desde" type="date" {...campo('desde')} />
                            <Input label="Hasta" type="date" {...campo('hasta')} />
                        </>
                    )}
                    <Input
                        label={tipo === 'sueldo' ? 'Sueldo del periodo' : 'Monto'}
                        type="number"
                        step="0.01"
                        min="0"
                        {...campo('monto')}
                    />
                    <Select
                        label="Pagado con"
                        icon={null}
                        value={form.data.metodo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('metodo', e.target.value)}
                        error={form.errors.metodo}
                        options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                    />
                    {tipo === 'sueldo' && (
                        <>
                            <Input
                                label="Bonos y horas extra"
                                type="number"
                                step="0.01"
                                min="0"
                                opcional
                                {...campo('bonos')}
                            />
                            <Input
                                label="Descuentos"
                                type="number"
                                step="0.01"
                                min="0"
                                opcional
                                {...campo('descuentos')}
                            />
                            {elegido && (
                                <div className="col-span-2 rounded-lg bg-slate-50 px-3 py-2 text-sm text-warm-700">
                                    Adelantos por descontar: <b>{soles(adelantos)}</b> · A pagar: <b>{soles(neto)}</b>
                                </div>
                            )}
                        </>
                    )}
                    <label
                        className={cn(
                            'col-span-2 flex items-center gap-2 text-sm text-gray-700',
                            !puedeCaja && 'opacity-50',
                        )}
                        title={caja_abierta ? '' : 'No hay caja abierta en esta sucursal'}
                    >
                        <input
                            type="checkbox"
                            disabled={!puedeCaja}
                            checked={puedeCaja && form.data.desde_caja}
                            onChange={(e) => form.setData('desde_caja', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Sale del efectivo de la caja
                    </label>
                    {form.errors.desde_caja && (
                        <div className="col-span-2">
                            <Alert variant="error">{form.errors.desde_caja}</Alert>
                        </div>
                    )}
                    <div className="col-span-2">
                        <Input label="Nota" opcional {...campo('nota')} />
                    </div>
                </form>
            </Modal>

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title="Anular pago"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-anular-pago" loading={anulacion.processing}>
                            Anular
                        </Button>
                    </>
                }
            >
                <form id="form-anular-pago" onSubmit={anular} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        {anulando?.empleado?.nombre} · {anulando && soles(anulando.total)}
                    </p>
                    <Input
                        label="Motivo"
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

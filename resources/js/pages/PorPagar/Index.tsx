import { Head, useForm } from '@inertiajs/react';
import { AlarmClock, CalendarClock, FileClock, HandCoins, Wallet } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import FuentePago, { fuente, type CuentaPago } from '@/components/FuentePago';
import PageHeader from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { DOCS_COMPRA, METODOS, soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Compra {
    id: number;
    sucursal_id: number;
    tipo_doc: string;
    numero: string | null;
    fecha: string;
    vence_en: string | null;
    total: string;
    pagado: string;
    proveedor?: { razon_social: string } | null;
}

interface Props {
    compras: Compra[];
    sucursales: { id: number; nombre: string }[];
    cuentas: CuentaPago[];
    cajas_abiertas: number[];
    metodos: string[];
    hoy: string;
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const fecha = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
const debe = (c: Compra) => Number(c.total) - Number(c.pagado);

function sumarDias(f: string, n: number) {
    const d = new Date(`${f}T12:00:00`);
    d.setDate(d.getDate() + n);
    return d.toISOString().slice(0, 10);
}

export default function PorPagarIndex({ compras, sucursales, cuentas, cajas_abiertas, metodos, hoy }: Props) {
    const puede = usePermisos();
    const [sucursal, setSucursal] = useState(0);
    const [pagando, setPagando] = useState<Compra | null>(null);
    const pago = useForm({
        metodo: 'transferencia',
        monto: '',
        desde_caja: false,
        cuenta_id: '' as number | '',
        operacion: '',
        nota: '',
    });
    const semana = sumarDias(hoy, 7);
    const vencida = (c: Compra) => Boolean(c.vence_en && c.vence_en.slice(0, 10) < hoy);
    const porVencer = (c: Compra) => Boolean(c.vence_en && !vencida(c) && c.vence_en.slice(0, 10) <= semana);

    const filas = sucursal ? compras.filter((c) => c.sucursal_id === sucursal) : compras;
    const nombreSucursal = (id: number) => sucursales.find((s) => s.id === id)?.nombre ?? '—';
    const cajaAbierta = pagando ? cajas_abiertas.includes(pagando.sucursal_id) : false;

    function abrir(c: Compra) {
        pago.setData({
            metodo: 'transferencia',
            monto: debe(c).toFixed(2),
            desde_caja: false,
            cuenta_id: '',
            operacion: '',
            nota: '',
        });
        pago.clearErrors();
        setPagando(c);
    }

    function pagar(e: FormEvent) {
        e.preventDefault();
        if (!pagando) return;
        pago.transform((x) => ({
            ...x,
            ...fuente(x.metodo, cajaAbierta, x.desde_caja, x.cuenta_id, x.operacion),
            nota: x.nota || null,
        }));
        pago.post(`/compras/${pagando.id}/pagos`, { preserveScroll: true, onSuccess: () => setPagando(null) });
    }

    const suma = (l: Compra[]) => l.reduce((t, c) => t + debe(c), 0);
    const total = filas.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (c: Compra) => boolean) => {
        const lista = filas.filter(filtro);
        return {
            label: `${label} (${lista.length})`,
            valor: soles(suma(lista)),
            icono,
            tono,
            filtro,
            parte: total ? lista.length / total : 0,
        };
    };
    const porProveedor = new Map<string, number>();
    filas.forEach((c) => {
        const n = c.proveedor?.razon_social ?? 'Sin proveedor';
        porProveedor.set(n, (porProveedor.get(n) ?? 0) + debe(c));
    });
    const cifras = {
        tarjetas: [
            { label: `Por pagar (${total})`, valor: soles(suma(filas)), icono: Wallet, tono: 'modulo', todas: true },
            tarjeta('Vencido', AlarmClock, 'rojo', vencida),
            tarjeta('Vence en 7 días', CalendarClock, 'ambar', porVencer),
            tarjeta('Al día', HandCoins, 'verde', (c) => !vencida(c) && !porVencer(c)),
        ],
        reparto: {
            titulo: 'Por proveedor',
            formato: soles,
            partes: [...porProveedor]
                .sort((a, b) => b[1] - a[1])
                .map(([n, v], i) => ({ nombre: n, valor: v, color: COLORES[i % COLORES.length] })),
        },
    };

    const columnas = [
        {
            key: 'proveedor',
            label: 'Proveedor',
            getSearchValue: (c: Compra) => c.proveedor?.razon_social ?? '',
            render: (c: Compra) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <FileClock className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{c.proveedor?.razon_social ?? 'Sin proveedor'}</p>
                        <p className="text-xs text-warm-500">
                            Compra #{c.id} · {DOCS_COMPRA[c.tipo_doc] ?? c.tipo_doc} {c.numero ?? ''}
                        </p>
                    </div>
                </div>
            ),
        },
        ...(sucursales.length > 1
            ? [{ key: 'sucursal', label: 'Sucursal', render: (c: Compra) => nombreSucursal(c.sucursal_id) }]
            : []),
        {
            key: 'fecha',
            label: 'Fecha',
            render: (c: Compra) => <span className="whitespace-nowrap">{fecha(c.fecha)}</span>,
        },
        {
            key: 'vence_en',
            label: 'Vence',
            getSortValue: (c: Compra) => c.vence_en ?? '9999',
            render: (c: Compra) =>
                !c.vence_en ? (
                    <span className="text-warm-400">Sin fecha</span>
                ) : (
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        {fecha(c.vence_en)}
                        {vencida(c) && <Badge variant="red">Vencida</Badge>}
                        {porVencer(c) && <Badge variant="amber">Pronto</Badge>}
                    </span>
                ),
        },
        { key: 'total', label: 'Total', align: 'right', render: (c: Compra) => soles(c.total) },
        { key: 'pagado', label: 'Pagado', align: 'right', render: (c: Compra) => soles(c.pagado) },
        {
            key: 'debe',
            label: 'Debe',
            align: 'right',
            getSortValue: debe,
            render: (c: Compra) => <span className="font-semibold whitespace-nowrap">{soles(debe(c))}</span>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Compra) =>
                puede('compra.pagar') && (
                    <button
                        aria-label="Pagar"
                        title="Pagar"
                        onClick={() => abrir(c)}
                        className={claseAccion('confirmar')}
                    >
                        <HandCoins className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    return (
        <AppLayout title="Cuentas por pagar">
            <Head title="Cuentas por pagar" />
            <PageHeader
                title="Cuentas por pagar"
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
                <DataTable columns={columnas} rows={filas} searchPlaceholder="Buscar por proveedor..." />
            </ConResumen>

            <Modal
                open={pagando !== null}
                onClose={() => setPagando(null)}
                title={`Pagar compra #${pagando?.id ?? ''}`}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setPagando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-pagar-compra" loading={pago.processing}>
                            Registrar pago
                        </Button>
                    </>
                }
            >
                <form id="form-pagar-compra" onSubmit={pagar} className="grid grid-cols-2 gap-3">
                    <p className="col-span-2 text-sm text-warm-600">
                        {pagando?.proveedor?.razon_social ?? 'Sin proveedor'} · debe {pagando && soles(debe(pagando))}
                    </p>
                    <Select
                        label="Pagar con"
                        icon={null}
                        value={pago.data.metodo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => pago.setData('metodo', e.target.value)}
                        options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                    />
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={pago.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => pago.setData('monto', e.target.value)}
                        error={pago.errors.monto}
                    />
                    <FuentePago
                        className="col-span-2"
                        metodo={pago.data.metodo}
                        cajaAbierta={cajaAbierta}
                        cuentas={cuentas}
                        desdeCaja={pago.data.desde_caja}
                        cuentaId={pago.data.cuenta_id}
                        operacion={pago.data.operacion}
                        onCaja={(v) => pago.setData('desde_caja', v)}
                        onCuenta={(v) => pago.setData('cuenta_id', v)}
                        onOperacion={(v) => pago.setData('operacion', v)}
                        errorOperacion={pago.errors.operacion}
                        error={pago.errors.desde_caja ?? pago.errors.cuenta_id}
                    />
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            value={pago.data.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => pago.setData('nota', e.target.value)}
                            error={pago.errors.nota}
                        />
                    </div>
                </form>
            </Modal>
        </AppLayout>
    );
}

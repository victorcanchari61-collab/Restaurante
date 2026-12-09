import { Head, router, useForm } from '@inertiajs/react';
import { Ban, CalendarDays, Receipt, Wallet } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { CATEGORIAS_GASTO, DOCS_COMPRA, METODOS, soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Gasto {
    id: number;
    categoria: string;
    concepto: string;
    monto: string;
    fecha: string;
    metodo: string;
    tipo_doc: string;
    numero: string | null;
    caja_movimiento_id: number | null;
    estado: 'registrado' | 'anulado';
    motivo_anulacion: string | null;
    proveedor?: { razon_social: string } | null;
    user?: { name: string } | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    gastos: Gasto[];
    proveedores: { id: number; razon_social: string }[];
    caja_abierta: boolean;
    categorias: string[];
    metodos: string[];
    hoy: string;
}

const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const fechaCorta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;

export default function GastosIndex({
    sucursal,
    sucursales,
    gastos,
    proveedores,
    caja_abierta,
    categorias,
    metodos,
    hoy,
}: Props) {
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const [anulando, setAnulando] = useState<Gasto | null>(null);
    const form = useForm({
        categoria: 'servicios',
        concepto: '',
        monto: '',
        fecha: hoy,
        metodo: 'efectivo',
        desde_caja: false,
        proveedor_id: '' as number | '',
        tipo_doc: 'ninguno',
        numero: '',
    });
    const anulacion = useForm({ motivo: '' });
    const puedeCaja = caja_abierta && form.data.metodo === 'efectivo';

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            fecha: d.fecha || null,
            desde_caja: puedeCaja && d.desde_caja,
            proveedor_id: d.proveedor_id || null,
            numero: d.numero || null,
        }));
        form.post(`/sucursales/${sucursal.id}/gastos`, {
            preserveScroll: true,
            onSuccess: () => {
                setAbierto(false);
                form.reset();
            },
        });
    }

    function anular(e: FormEvent) {
        e.preventDefault();
        if (!anulando) return;
        anulacion.post(`/gastos/${anulando.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(null),
        });
    }

    const mes = hoy.slice(0, 7);
    const vigentes = gastos.filter((g) => g.estado === 'registrado');
    const suma = (lista: Gasto[]) => lista.reduce((t, g) => t + Number(g.monto), 0);
    const delMes = vigentes.filter((g) => g.fecha.startsWith(mes));
    const total = gastos.length;
    const tarjeta = (
        label: string,
        icono: unknown,
        tono: string,
        filtro: (g: Gasto) => boolean,
        valor: string | number,
    ) => {
        const n = gastos.filter(filtro).length;
        return { label, valor, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const porCategoria = new Map<string, number>();
    delMes.forEach((g) => porCategoria.set(g.categoria, (porCategoria.get(g.categoria) ?? 0) + Number(g.monto)));
    const cifras = {
        tarjetas: [
            { label: 'Gastos', valor: total, icono: Receipt, tono: 'modulo', todas: true },
            tarjeta(
                'Este mes',
                CalendarDays,
                'ambar',
                (g) => g.estado === 'registrado' && g.fecha.startsWith(mes),
                soles(suma(delMes)),
            ),
            tarjeta(
                'Hoy',
                Wallet,
                'neutro',
                (g) => g.estado === 'registrado' && g.fecha === hoy,
                soles(suma(vigentes.filter((g) => g.fecha === hoy))),
            ),
            tarjeta(
                'Anulados',
                Ban,
                'rojo',
                (g) => g.estado === 'anulado',
                gastos.filter((g) => g.estado === 'anulado').length,
            ),
        ],
        reparto: {
            titulo: 'Gastos del mes por categoría',
            formato: soles,
            partes: [...porCategoria]
                .sort((a, b) => b[1] - a[1])
                .map(([c, v], i) => ({
                    nombre: CATEGORIAS_GASTO[c] ?? c,
                    valor: v,
                    color: colores[i % colores.length],
                })),
        },
    };

    const columnas = [
        {
            key: 'fecha',
            label: 'Fecha',
            render: (g: Gasto) => <span className="whitespace-nowrap">{fechaCorta(g.fecha)}</span>,
        },
        {
            key: 'concepto',
            label: 'Concepto',
            render: (g: Gasto) => (
                <div className="whitespace-nowrap">
                    <p className={cn('font-medium text-warm-900', g.estado === 'anulado' && 'line-through opacity-60')}>
                        {g.concepto}
                    </p>
                    {g.proveedor && <p className="text-xs text-warm-500">{g.proveedor.razon_social}</p>}
                </div>
            ),
        },
        {
            key: 'categoria',
            label: 'Categoría',
            getSearchValue: (g: Gasto) => CATEGORIAS_GASTO[g.categoria] ?? g.categoria,
            render: (g: Gasto) => (
                <span className="whitespace-nowrap">{CATEGORIAS_GASTO[g.categoria] ?? g.categoria}</span>
            ),
        },
        {
            key: 'metodo',
            label: 'Pagado con',
            render: (g: Gasto) => (
                <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                    {METODOS[g.metodo] ?? g.metodo}
                    {g.caja_movimiento_id && <Badge variant="gray">De la caja</Badge>}
                </span>
            ),
        },
        {
            key: 'comprobante',
            label: 'Comprobante',
            render: (g: Gasto) =>
                g.tipo_doc === 'ninguno'
                    ? '—'
                    : `${DOCS_COMPRA[g.tipo_doc] ?? g.tipo_doc}${g.numero ? ` ${g.numero}` : ''}`,
        },
        {
            key: 'monto',
            label: 'Monto',
            align: 'right',
            getSortValue: (g: Gasto) => Number(g.monto),
            render: (g: Gasto) => <span className="font-semibold whitespace-nowrap">{soles(g.monto)}</span>,
        },
        {
            key: 'estado',
            label: 'Estado',
            render: (g: Gasto) =>
                g.estado === 'anulado' ? (
                    <span title={g.motivo_anulacion ?? ''}>
                        <Badge variant="gray">Anulado</Badge>
                    </span>
                ) : (
                    <Badge variant="green">Registrado</Badge>
                ),
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (g: Gasto) =>
                g.estado === 'registrado' &&
                puede('gasto.anular') && (
                    <button
                        aria-label="Anular"
                        title="Anular"
                        onClick={() => {
                            anulacion.reset();
                            anulacion.clearErrors();
                            setAnulando(g);
                        }}
                        className={claseAccion('anular')}
                    >
                        <Ban className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    return (
        <AppLayout title="Gastos">
            <Head title="Gastos" />
            <PageHeader
                title={`Gastos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/gastos`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('gasto.create') && (
                            <CreateButton
                                onClick={() => {
                                    form.clearErrors();
                                    setAbierto(true);
                                }}
                            >
                                Nuevo gasto
                            </CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={gastos} searchPlaceholder="Buscar gastos..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title="Nuevo gasto"
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-gasto" loading={form.processing}>
                            Registrar gasto
                        </Button>
                    </>
                }
            >
                <form id="form-gasto" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Select
                        label="Categoría"
                        icon={null}
                        value={form.data.categoria}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('categoria', e.target.value)}
                        error={form.errors.categoria}
                        options={categorias.map((c) => ({ value: c, label: CATEGORIAS_GASTO[c] ?? c }))}
                    />
                    <Input
                        label="Fecha"
                        type="date"
                        max={hoy}
                        value={form.data.fecha}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('fecha', e.target.value)}
                        error={form.errors.fecha}
                    />
                    <div className="col-span-2">
                        <Input
                            label="Concepto"
                            placeholder="Recibo de luz de noviembre, pago a Juan (ayudante)…"
                            value={form.data.concepto}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('concepto', e.target.value)}
                            error={form.errors.concepto}
                            autoFocus
                        />
                    </div>
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={form.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('monto', e.target.value)}
                        error={form.errors.monto}
                    />
                    <Select
                        label="Pagado con"
                        icon={null}
                        value={form.data.metodo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('metodo', e.target.value)}
                        error={form.errors.metodo}
                        options={metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }))}
                    />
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
                        <SearchSelect
                            label="Proveedor"
                            value={form.data.proveedor_id}
                            onChange={(id: number) => form.setData('proveedor_id', id ? Number(id) : '')}
                            placeholder="Ninguno"
                            error={form.errors.proveedor_id}
                            options={proveedores.map((p) => ({ value: p.id, label: p.razon_social }))}
                        />
                    </div>
                    <Select
                        label="Comprobante"
                        icon={null}
                        value={form.data.tipo_doc}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo_doc', e.target.value)}
                        options={Object.entries(DOCS_COMPRA).map(([value, label]) => ({ value, label }))}
                    />
                    <Input
                        label="Número"
                        opcional
                        value={form.data.numero}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('numero', e.target.value)}
                        error={form.errors.numero}
                    />
                </form>
            </Modal>

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title="Anular gasto"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-anular-gasto" loading={anulacion.processing}>
                            Anular
                        </Button>
                    </>
                }
            >
                <form id="form-anular-gasto" onSubmit={anular} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        {anulando?.concepto} · {anulando && soles(anulando.monto)}
                    </p>
                    <Input
                        label="Motivo"
                        placeholder="Registrado dos veces…"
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

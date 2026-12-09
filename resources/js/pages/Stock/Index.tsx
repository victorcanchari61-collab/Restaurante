import { Head, router, useForm } from '@inertiajs/react';
import { ArrowDownToLine, ArrowUpFromLine, History, MessageSquare, Scale } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { CATEGORIAS_INSUMO, cantidadTexto, estadoStock } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';
import { cifrasDe } from '@/lib/resumenes';

interface Fila {
    id: number;
    nombre: string;
    categoria: string;
    unidad: string;
    perecible: boolean;
    costo: string;
    stock_minimo: string;
    activo: boolean;
    cantidad: string;
    valor: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    insumos: Fila[];
    hoy: string;
}

type TipoManual = 'entrada' | 'salida' | 'ajuste';

const MANUALES: { tipo: TipoManual; label: string; icono: typeof Scale; ayuda: string }[] = [
    { tipo: 'entrada', label: 'Entrada', icono: ArrowDownToLine, ayuda: 'Compra o llegada de mercadería.' },
    { tipo: 'salida', label: 'Salida', icono: ArrowUpFromLine, ayuda: 'Merma, consumo interno, limpieza…' },
    {
        tipo: 'ajuste',
        label: 'Ajuste',
        icono: Scale,
        ayuda: 'Escribe lo que contaste; el sistema corrige la diferencia.',
    },
];

export default function StockIndex({ sucursal, sucursales, insumos, hoy }: Props) {
    const puede = usePermisos();
    const [categoria, setCategoria] = useState('');
    const [moviendo, setMoviendo] = useState<Fila | null>(null);
    const form = useForm({
        insumo_id: 0,
        tipo: 'entrada' as TipoManual,
        cantidad: '',
        motivo: '',
        vence_en: '',
        codigo: '',
        costo: '',
    });
    const visibles = categoria ? insumos.filter((i) => i.categoria === categoria) : insumos;

    function abrir(fila: Fila, tipo: TipoManual) {
        setMoviendo(fila);
        form.clearErrors();
        form.setData({
            insumo_id: fila.id,
            tipo,
            cantidad: tipo === 'ajuste' ? String(Number(fila.cantidad)) : '',
            motivo: '',
            vence_en: '',
            codigo: '',
            costo: '',
        });
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            vence_en: d.tipo === 'entrada' && d.vence_en ? d.vence_en : null,
            codigo: d.tipo === 'entrada' && d.codigo ? d.codigo : null,
            costo: d.tipo === 'entrada' && d.costo ? d.costo : null,
        }));
        form.post(`/sucursales/${sucursal.id}/inventario-movimientos`, {
            preserveScroll: true,
            onSuccess: () => setMoviendo(null),
        });
    }

    const verKardex = (id: number) => router.get(`/sucursales/${sucursal.id}/kardex`, { insumo: id });

    const columnas = [
        {
            key: 'nombre',
            label: 'Insumo',
            render: (f: Fila) => <span className="font-medium text-warm-900">{f.nombre}</span>,
        },
        {
            key: 'categoria',
            label: 'Categoría',
            getSearchValue: (f: Fila) => CATEGORIAS_INSUMO[f.categoria] ?? f.categoria,
            render: (f: Fila) => <span className="whitespace-nowrap">{CATEGORIAS_INSUMO[f.categoria]}</span>,
        },
        {
            key: 'cantidad',
            label: 'Stock',
            align: 'right',
            render: (f: Fila) => {
                const estado = estadoStock(f);
                return (
                    <span
                        className={cn(
                            'whitespace-nowrap font-semibold',
                            estado === 'agotado' && 'text-red-600',
                            estado === 'bajo' && 'text-amber-600',
                        )}
                    >
                        {cantidadTexto(f.cantidad)} {f.unidad}
                    </span>
                );
            },
        },
        {
            key: 'stock_minimo',
            label: 'Mínimo',
            align: 'right',
            render: (f: Fila) => (Number(f.stock_minimo) > 0 ? `${cantidadTexto(f.stock_minimo)} ${f.unidad}` : '—'),
        },
        {
            key: 'valor',
            label: 'Valor',
            align: 'right',
            render: (f: Fila) => <span className="whitespace-nowrap">S/ {Number(f.valor).toFixed(2)}</span>,
        },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (f: Fila) => estadoStock(f),
            render: (f: Fila) => {
                const estado = estadoStock(f);
                if (estado === 'agotado') return <Badge variant="red">Agotado</Badge>;
                if (estado === 'bajo') return <Badge variant="amber">Bajo</Badge>;
                return <Badge variant="green">OK</Badge>;
            },
        },
        {
            type: 'actions',
            width: '170px',
            key: 'actions',
            label: 'Acciones',
            actions: (f: Fila) => (
                <>
                    {puede('stock.movimiento') && (
                        <>
                            <button
                                aria-label="Entrada"
                                title="Entrada"
                                onClick={() => abrir(f, 'entrada')}
                                className={claseAccion('confirmar')}
                            >
                                <ArrowDownToLine className="h-4 w-4" />
                            </button>
                            <button
                                aria-label="Salida"
                                title="Salida"
                                onClick={() => abrir(f, 'salida')}
                                className={claseAccion('anular')}
                            >
                                <ArrowUpFromLine className="h-4 w-4" />
                            </button>
                            <button
                                aria-label="Ajustar"
                                title="Ajustar al conteo"
                                onClick={() => abrir(f, 'ajuste')}
                                className={claseAccion('editar')}
                            >
                                <Scale className="h-4 w-4" />
                            </button>
                        </>
                    )}
                    <button
                        aria-label="Ver kardex"
                        title="Ver kardex"
                        onClick={() => verKardex(f.id)}
                        className={claseAccion('ver')}
                    >
                        <History className="h-4 w-4" />
                    </button>
                </>
            ),
        },
    ];

    const tipo = MANUALES.find((t) => t.tipo === form.data.tipo)!;

    return (
        <AppLayout title="Stock">
            <Head title="Stock" />
            <PageHeader
                title={`Stock · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        <div className="w-44">
                            <Select
                                value={categoria}
                                icon={null}
                                aria-label="Categoría"
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => setCategoria(e.target.value)}
                                options={[
                                    { value: '', label: 'Todas las categorías' },
                                    ...Object.entries(CATEGORIAS_INSUMO).map(([value, label]) => ({ value, label })),
                                ]}
                            />
                        </div>
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/stock`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifrasDe.stock(visibles)}>
                <DataTable columns={columnas} rows={visibles} searchPlaceholder="Buscar insumos..." />
            </ConResumen>

            <Modal
                open={moviendo !== null}
                onClose={() => setMoviendo(null)}
                title={moviendo?.nombre ?? ''}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setMoviendo(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-movimiento" loading={form.processing}>
                            Registrar
                        </Button>
                    </>
                }
            >
                <form id="form-movimiento" onSubmit={guardar} className="space-y-4">
                    <div className="grid grid-cols-3 gap-2">
                        {MANUALES.map((t) => (
                            <button
                                key={t.tipo}
                                type="button"
                                aria-pressed={form.data.tipo === t.tipo}
                                onClick={() =>
                                    form.setData((d) => ({
                                        ...d,
                                        tipo: t.tipo,
                                        cantidad:
                                            t.tipo === 'ajuste' && moviendo ? String(Number(moviendo.cantidad)) : '',
                                    }))
                                }
                                className={cn(
                                    'flex cursor-pointer items-center justify-center gap-2 rounded-xl border py-2.5 text-sm font-semibold transition',
                                    form.data.tipo === t.tipo
                                        ? 'border-primary-600 bg-primary-50 text-primary-700 ring-2 ring-primary-600/15'
                                        : 'border-slate-200 text-slate-600 hover:border-slate-300',
                                )}
                            >
                                <t.icono className="h-4 w-4" />
                                {t.label}
                            </button>
                        ))}
                    </div>
                    <p className="text-sm text-warm-500">
                        {tipo.ayuda} Hay{' '}
                        <strong>
                            {cantidadTexto(moviendo?.cantidad ?? 0)} {moviendo?.unidad}
                        </strong>
                        .
                    </p>
                    <Input
                        label={
                            form.data.tipo === 'ajuste'
                                ? `Cantidad contada (${moviendo?.unidad})`
                                : `Cantidad (${moviendo?.unidad})`
                        }
                        icon={tipo.icono}
                        type="number"
                        step="0.001"
                        min="0"
                        value={form.data.cantidad}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('cantidad', e.target.value)}
                        error={form.errors.cantidad}
                        autoFocus
                    />
                    <Input
                        label="Motivo"
                        icon={MessageSquare}
                        opcional={form.data.tipo !== 'salida'}
                        placeholder={
                            form.data.tipo === 'entrada'
                                ? 'Compra a proveedor, factura F001-123…'
                                : form.data.tipo === 'salida'
                                  ? 'Merma, uso en limpieza, vencido…'
                                  : 'Inventario del lunes…'
                        }
                        value={form.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('motivo', e.target.value)}
                        error={form.errors.motivo}
                    />
                    {form.data.tipo === 'entrada' && (
                        <div className="grid grid-cols-3 gap-3">
                            <Input
                                label="Vence"
                                type="date"
                                min={hoy}
                                opcional={!moviendo?.perecible}
                                value={form.data.vence_en}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    form.setData('vence_en', e.target.value)
                                }
                                error={form.errors.vence_en}
                            />
                            <Input
                                label="Lote"
                                opcional
                                placeholder="L-2412"
                                value={form.data.codigo}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('codigo', e.target.value)}
                                error={form.errors.codigo}
                            />
                            <Input
                                label={`Costo por ${moviendo?.unidad ?? 'und'}`}
                                type="number"
                                step="0.0001"
                                min="0"
                                opcional
                                placeholder={moviendo ? String(Number(moviendo.costo)) : ''}
                                value={form.data.costo}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('costo', e.target.value)}
                                error={form.errors.costo}
                            />
                        </div>
                    )}
                </form>
            </Modal>
        </AppLayout>
    );
}

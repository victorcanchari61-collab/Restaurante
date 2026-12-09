import { Head, Link, router, useForm, usePage } from '@inertiajs/react';
import { Ban, CircleCheck, ClipboardList, Eye, ListChecks, TrendingDown, TrendingUp, UserRound } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import AnularToma from '@/components/inventario/AnularToma';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';
import { alcanceToma, fechaCorta, type TomaInventario } from '@/lib/tomas';
import { CATEGORIAS_INSUMO } from '@/lib/inventario';
import type { SharedProps } from '@/types';

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    tomas: TomaInventario[];
    categorias: string[];
    hoy: string;
}

const enCurso = (t: TomaInventario) => t.estado === 'en_curso';
const cerrada = (t: TomaInventario) => t.estado === 'cerrada';
const neto = (t: TomaInventario) => Number(t.sobrante) - Number(t.faltante);

export default function TomasIndex({ sucursal, sucursales, tomas, categorias, hoy }: Props) {
    const puede = usePermisos();
    const { auth } = usePage<SharedProps>().props;
    const [abierto, setAbierto] = useState(false);
    const [anulando, setAnulando] = useState<TomaInventario | null>(null);
    const form = useForm({ categoria: '', fecha: hoy, responsable: '', nota: '' });
    const anulacion = useForm({ motivo: '' });
    const actual = tomas.find(enCurso) ?? null;
    const errores = form.errors as Record<string, string | undefined>;

    function abrirNueva() {
        form.setData({ categoria: '', fecha: hoy, responsable: auth.user?.name ?? '', nota: '' });
        form.clearErrors();
        setAbierto(true);
    }

    function crear(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            categoria: d.categoria || null,
            fecha: d.fecha || null,
            responsable: d.responsable || null,
            nota: d.nota || null,
        }));
        form.post(`/sucursales/${sucursal.id}/tomas-inventario`, { onSuccess: () => setAbierto(false) });
    }

    function abrirAnulacion(t: TomaInventario) {
        anulacion.reset();
        anulacion.clearErrors();
        setAnulando(t);
    }

    function anular(e: FormEvent) {
        e.preventDefault();
        if (!anulando) return;
        anulacion.post(`/tomas-inventario/${anulando.id}/anulacion`, {
            preserveScroll: true,
            onSuccess: () => setAnulando(null),
        });
    }

    const cerradas = tomas.filter(cerrada);
    const total = tomas.length;
    const grupo = (label: string, icono: unknown, tono: string, filtro: (t: TomaInventario) => boolean) => {
        const n = tomas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Tomas', valor: total, icono: ClipboardList, tono: 'modulo', todas: true },
            grupo('En curso', ListChecks, 'ambar', enCurso),
            grupo('Cerradas', CircleCheck, 'verde', cerrada),
            grupo('Anuladas', Ban, 'neutro', (t) => t.estado === 'anulada'),
            {
                label: 'Faltante ajustado',
                valor: soles(cerradas.reduce((s, t) => s + Number(t.faltante), 0)),
                icono: TrendingDown,
                tono: 'rojo',
            },
            {
                label: 'Sobrante ajustado',
                valor: soles(cerradas.reduce((s, t) => s + Number(t.sobrante), 0)),
                icono: TrendingUp,
                tono: 'verde',
            },
        ],
    };

    const estado = (t: TomaInventario) => {
        if (t.estado === 'anulada')
            return (
                <span title={t.motivo_anulacion ?? ''}>
                    <Badge variant="gray">Anulada</Badge>
                </span>
            );
        if (t.estado === 'cerrada') return <Badge variant="green">Cerrada</Badge>;
        return <Badge variant="amber">En curso</Badge>;
    };

    const columnas = [
        {
            key: 'id',
            label: 'Toma',
            getSearchValue: (t: TomaInventario) => `#${t.id} ${t.responsable} ${t.nota ?? ''}`,
            render: (t: TomaInventario) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <ClipboardList className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p
                            className={cn(
                                'font-medium text-warm-900',
                                t.estado === 'anulada' && 'line-through opacity-60',
                            )}
                        >
                            Toma #{t.id}
                        </p>
                        <p className="inline-flex items-center gap-1 text-xs text-warm-500">
                            <UserRound className="h-3 w-3" />
                            {t.responsable}
                        </p>
                    </div>
                </div>
            ),
        },
        {
            key: 'fecha',
            label: 'Fecha',
            render: (t: TomaInventario) => <span className="whitespace-nowrap">{fechaCorta(t.fecha)}</span>,
        },
        {
            key: 'categoria',
            label: 'Alcance',
            getSearchValue: alcanceToma,
            render: (t: TomaInventario) => <span className="whitespace-nowrap">{alcanceToma(t)}</span>,
        },
        {
            key: 'contadas',
            label: 'Contadas',
            align: 'right',
            getSortValue: (t: TomaInventario) => (t.total_lineas ? t.contadas / t.total_lineas : 0),
            render: (t: TomaInventario) => (
                <span className="whitespace-nowrap tabular-nums">
                    {t.contadas}/{t.total_lineas}
                </span>
            ),
        },
        {
            key: 'faltante',
            label: 'Faltante',
            align: 'right',
            render: (t: TomaInventario) => (
                <span className={cn('whitespace-nowrap', Number(t.faltante) > 0 && 'text-red-600')}>
                    {soles(t.faltante)}
                </span>
            ),
        },
        {
            key: 'sobrante',
            label: 'Sobrante',
            align: 'right',
            render: (t: TomaInventario) => (
                <span className={cn('whitespace-nowrap', Number(t.sobrante) > 0 && 'text-emerald-700')}>
                    {soles(t.sobrante)}
                </span>
            ),
        },
        {
            key: 'neto',
            label: 'Diferencia',
            align: 'right',
            getSortValue: neto,
            render: (t: TomaInventario) => (
                <span
                    className={cn(
                        'whitespace-nowrap font-semibold',
                        neto(t) < 0 && 'text-red-600',
                        neto(t) > 0 && 'text-emerald-700',
                    )}
                >
                    {soles(neto(t))}
                </span>
            ),
        },
        { key: 'estado', label: 'Estado', render: estado },
        {
            type: 'actions',
            width: '110px',
            key: 'actions',
            label: 'Acciones',
            actions: (t: TomaInventario) => (
                <>
                    <Link
                        href={`/tomas-inventario/${t.id}`}
                        aria-label={enCurso(t) ? 'Contar' : 'Ver'}
                        title={enCurso(t) ? 'Contar' : 'Ver'}
                        className={claseAccion(enCurso(t) ? 'editar' : 'ver')}
                    >
                        {enCurso(t) ? <ListChecks className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                    </Link>
                    {enCurso(t) && puede('toma.anular') && (
                        <button
                            aria-label="Anular"
                            title="Anular"
                            onClick={() => abrirAnulacion(t)}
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
        <AppLayout title="Tomas de inventario">
            <Head title="Tomas de inventario" />
            <PageHeader
                title={`Tomas de inventario · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/tomas-inventario`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {actual ? (
                            <Button onClick={() => router.visit(`/tomas-inventario/${actual.id}`)}>
                                <ListChecks className="h-4 w-4" /> Continuar toma #{actual.id}
                            </Button>
                        ) : (
                            puede('toma.create') && <CreateButton onClick={abrirNueva}>Nueva toma</CreateButton>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={tomas}
                    searchPlaceholder="Buscar tomas..."
                    onRowClick={(t: TomaInventario) => router.visit(`/tomas-inventario/${t.id}`)}
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title="Nueva toma de inventario"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-toma" loading={form.processing}>
                            Empezar toma
                        </Button>
                    </>
                }
            >
                <form id="form-toma" onSubmit={crear} className="grid grid-cols-2 gap-3">
                    {errores.toma && (
                        <div className="col-span-2">
                            <Alert variant="error">{errores.toma}</Alert>
                        </div>
                    )}
                    <Select
                        label="Alcance"
                        icon={null}
                        value={form.data.categoria}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('categoria', e.target.value)}
                        error={form.errors.categoria}
                        options={[
                            { value: '', label: 'Todos los insumos' },
                            ...categorias.map((c) => ({ value: c, label: CATEGORIAS_INSUMO[c] ?? c })),
                        ]}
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
                            label="Responsable"
                            icon={UserRound}
                            maxLength={100}
                            value={form.data.responsable}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('responsable', e.target.value)}
                            error={form.errors.responsable}
                        />
                    </div>
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            maxLength={255}
                            placeholder="Cierre de mes, almacén de secos…"
                            value={form.data.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                            error={form.errors.nota}
                        />
                    </div>
                </form>
            </Modal>

            <AnularToma
                toma={anulando}
                motivo={anulacion.data.motivo}
                error={anulacion.errors.motivo}
                procesando={anulacion.processing}
                onMotivo={(m) => anulacion.setData('motivo', m)}
                onSubmit={anular}
                onClose={() => setAnulando(null)}
            />
        </AppLayout>
    );
}

import { Head, router, useForm } from '@inertiajs/react';
import { ChefHat, ClipboardList, Package, PackageX, Repeat, TrendingDown } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import SucursalDePagina from '@/components/SucursalDePagina';
import {
    Alert,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    PestanasModal,
    Reparto,
    SearchSelect,
    Select,
    Tabs,
    TarjetaResumen,
} from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

interface Sucursal {
    id: number;
    nombre: string;
}

interface Insumo {
    id: number;
    nombre: string;
    unidad: string;
}

interface Lote {
    id: number;
    insumo_id: number;
    codigo: string | null;
    vence_en: string | null;
    cantidad: string;
}

interface Merma {
    id: number;
    insumo_id: number | null;
    producto_id: number | null;
    lote_id: number | null;
    descripcion: string;
    unidad: string;
    cantidad: string;
    motivo: string;
    nota: string | null;
    costo: string;
    created_at: string;
    user?: { name: string } | null;
    lote?: Lote | null;
    items?: { id: number; insumo_id: number; cantidad: string; costo: string; insumo?: Insumo | null }[] | null;
}

interface Filtros {
    desde: string;
    hasta: string;
    motivo: string;
    insumo: number;
}

interface Reporte {
    total: string;
    veces: number;
    por_motivo: { motivo: string; veces: number; costo: string }[];
    por_insumo: { insumo_id: number; nombre: string; unidad: string; cantidad: string; costo: string }[];
    por_sucursal: { sucursal_id: number; nombre: string; veces: number; costo: string }[];
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    filtros: Filtros;
    mermas: Merma[];
    reporte: Reporte;
    insumos: Insumo[];
    productos: { id: number; nombre: string }[];
    lotes: Lote[];
    motivos: string[];
}

const MOTIVOS: Record<string, { label: string; color: string }> = {
    vencido: { label: 'Vencido', color: '#e11d48' },
    mal_estado: { label: 'Mal estado', color: '#eda100' },
    preparacion_incorrecta: { label: 'Preparación incorrecta', color: '#eb6834' },
    devolucion_cliente: { label: 'Devolución del cliente', color: '#7c3aed' },
    accidente: { label: 'Accidente', color: '#2a78d6' },
    otro: { label: 'Otro', color: '#94a3b8' },
};

const soles = (v: string | number) => `S/ ${Number(v || 0).toFixed(2)}`;
const fechaHora = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
const fechaCorta = (s: string) => s.slice(8, 10) + '/' + s.slice(5, 7) + '/' + s.slice(0, 4);
const motivoDe = (m: string) => MOTIVOS[m]?.label ?? m;

export default function MermasIndex(props: Props) {
    const { sucursal, sucursales, filtros, mermas, reporte, insumos } = props;
    const puede = usePermisos();
    const [vista, setVista] = useState<'mermas' | 'reporte'>('mermas');
    const [f, setF] = useState(filtros);
    const [nueva, setNueva] = useState(false);
    const ruta = `/sucursales/${sucursal.id}/mermas`;

    const haceUnMes = () => {
        const d = new Date();
        d.setDate(d.getDate() - 29);
        return d.toLocaleDateString('en-CA', { timeZone: 'America/Lima' });
    };
    const hoy = () => new Date().toLocaleDateString('en-CA', { timeZone: 'America/Lima' });
    const filtrosPuestos =
        (f.desde !== haceUnMes() || f.hasta !== hoy() ? 1 : 0) + (f.motivo !== '' ? 1 : 0) + (f.insumo ? 1 : 0);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== '' && v !== 0));
        router.get(ruta, query, { preserveState: true, preserveScroll: true });
    }

    const top = [...reporte.por_motivo].sort((a, b) => Number(b.costo) - Number(a.costo))[0];

    const columnas = [
        {
            key: 'descripcion',
            label: 'Merma',
            getSearchValue: (m: Merma) => `${m.descripcion} ${m.nota ?? ''}`,
            render: (m: Merma) => {
                const Icono = m.producto_id ? ChefHat : Package;
                return (
                    <span className="inline-flex items-center gap-2 font-semibold whitespace-nowrap text-warm-900">
                        <Icono className="h-4 w-4 shrink-0 text-primary-600" />
                        {m.descripcion}
                    </span>
                );
            },
        },
        {
            key: 'created_at',
            label: 'Fecha',
            render: (m: Merma) => <span className="whitespace-nowrap">{fechaHora(m.created_at)}</span>,
        },
        {
            key: 'cantidad',
            label: 'Cantidad',
            align: 'right',
            getSortValue: (m: Merma) => Number(m.cantidad),
            render: (m: Merma) => (
                <span className="whitespace-nowrap">
                    {cantidadTexto(m.cantidad)} {m.producto_id ? 'porc.' : m.unidad}
                </span>
            ),
        },
        {
            key: 'motivo',
            label: 'Motivo',
            getSearchValue: (m: Merma) => motivoDe(m.motivo),
            render: (m: Merma) => (
                <span className="flex flex-col">
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        <span
                            className="h-2 w-2 shrink-0 rounded-full"
                            style={{ background: MOTIVOS[m.motivo]?.color ?? '#94a3b8' }}
                        />
                        {motivoDe(m.motivo)}
                    </span>
                    {m.nota && (
                        <span className="block max-w-56 truncate text-xs text-warm-500" title={m.nota}>
                            {m.nota}
                        </span>
                    )}
                </span>
            ),
        },
        {
            key: 'lote',
            label: 'Lote',
            render: (m: Merma) =>
                m.lote ? (
                    <span className="whitespace-nowrap">
                        {m.lote.codigo ?? `#${m.lote.id}`}
                        {m.lote.vence_en && (
                            <span className="block text-xs text-warm-500">vence {fechaCorta(m.lote.vence_en)}</span>
                        )}
                    </span>
                ) : (
                    <span className="text-warm-400">—</span>
                ),
        },
        {
            key: 'user',
            label: 'Registró',
            getSearchValue: (m: Merma) => m.user?.name ?? '',
            render: (m: Merma) => <span className="whitespace-nowrap">{m.user?.name ?? '—'}</span>,
        },
        {
            key: 'costo',
            label: 'Costo',
            align: 'right',
            getSortValue: (m: Merma) => Number(m.costo),
            render: (m: Merma) => <span className="font-semibold whitespace-nowrap">{soles(m.costo)}</span>,
        },
    ];

    return (
        <AppLayout title="Mermas">
            <Head title="Mermas" />
            <PageHeader
                title={`Mermas · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) =>
                                    router.get(`/sucursales/${id}/mermas`, { desde: f.desde, hasta: f.hasta })
                                }
                            />
                        )}
                        {puede('merma.create') && (
                            <CreateButton onClick={() => setNueva(true)}>Registrar merma</CreateButton>
                        )}
                    </div>
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'mermas', label: 'Mermas', icon: PackageX },
                        { key: 'reporte', label: 'Reporte', icon: ClipboardList },
                    ]}
                    value={vista}
                    onChange={setVista}
                />
            </div>

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen
                            label="Valor perdido"
                            valor={soles(reporte.total)}
                            icono={TrendingDown}
                            tono="rojo"
                        />
                        <TarjetaResumen label="Registros" valor={reporte.veces} icono={Repeat} tono="modulo" />
                        <TarjetaResumen
                            label="Motivo principal"
                            valor={top ? motivoDe(top.motivo) : '—'}
                            icono={PackageX}
                            tono="ambar"
                        />
                        <Reparto
                            titulo="Por motivo"
                            formato={soles}
                            partes={reporte.por_motivo.map((p) => ({
                                nombre: motivoDe(p.motivo),
                                valor: Number(p.costo),
                                color: MOTIVOS[p.motivo]?.color ?? '#94a3b8',
                            }))}
                        />
                    </>
                }
            >
                {vista === 'mermas' ? (
                    <DataTable
                        columns={columnas}
                        rows={mermas}
                        searchPlaceholder="Buscar por insumo, plato o nota..."
                        emptyMessage="No hay mermas en estas fechas"
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={() =>
                            buscar({ desde: haceUnMes(), hasta: hoy(), motivo: '', insumo: 0 })
                        }
                        filtrosExtra={
                            <>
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
                                <Select
                                    label="Motivo"
                                    value={f.motivo}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ motivo: e.target.value })}
                                    options={[
                                        { value: '', label: 'Todos' },
                                        ...Object.entries(MOTIVOS).map(([value, m]) => ({ value, label: m.label })),
                                    ]}
                                />
                                <SearchSelect
                                    label="Insumo"
                                    value={f.insumo || ''}
                                    onChange={(id: number) => buscar({ insumo: Number(id) || 0 })}
                                    placeholder="Todos"
                                    options={insumosFiltro(insumos, reporte).map((i) => ({
                                        value: i.id,
                                        label: i.nombre,
                                    }))}
                                />
                            </>
                        }
                    />
                ) : (
                    <ReporteMermas reporte={reporte} />
                )}
            </ConResumen>

            {nueva && <NuevaMerma {...props} ruta={ruta} onClose={() => setNueva(false)} />}
        </AppLayout>
    );
}

/** Los insumos para filtrar: los que tienen stock y los que ya tuvieron merma. */
function insumosFiltro(insumos: Insumo[], reporte: Reporte) {
    const vistos = new Map(insumos.map((i) => [i.id, i]));
    for (const p of reporte.por_insumo) {
        if (!vistos.has(p.insumo_id)) vistos.set(p.insumo_id, { id: p.insumo_id, nombre: p.nombre, unidad: p.unidad });
    }
    return [...vistos.values()].sort((a, b) => a.nombre.localeCompare(b.nombre));
}

function Tabla({ titulo, columnas, filas }: { titulo: string; columnas: string[]; filas: (string | number)[][] }) {
    return (
        <div className="overflow-hidden rounded-xl border border-slate-200 bg-white">
            <h3 className="border-b border-slate-100 px-4 py-2.5 text-sm font-semibold text-warm-900">{titulo}</h3>
            <table className="w-full text-sm">
                <thead>
                    <tr className="text-left text-xs text-warm-500">
                        {columnas.map((c, i) => (
                            <th key={c} className={cn('px-4 py-2 font-semibold', i > 0 && 'text-right')}>
                                {c}
                            </th>
                        ))}
                    </tr>
                </thead>
                <tbody>
                    {filas.length === 0 && (
                        <tr>
                            <td colSpan={columnas.length} className="px-4 py-6 text-center text-warm-400">
                                Sin mermas
                            </td>
                        </tr>
                    )}
                    {filas.map((f, n) => (
                        <tr key={n} className="border-t border-slate-100">
                            {f.map((v, i) => (
                                <td
                                    key={i}
                                    className={cn(
                                        'px-4 py-2 whitespace-nowrap',
                                        i === 0 ? 'font-medium text-warm-900' : 'text-right',
                                        i === f.length - 1 && 'font-semibold',
                                    )}
                                >
                                    {v}
                                </td>
                            ))}
                        </tr>
                    ))}
                </tbody>
            </table>
        </div>
    );
}

function ReporteMermas({ reporte }: { reporte: Reporte }) {
    return (
        <div className="grid gap-4 lg:grid-cols-2">
            <Tabla
                titulo="Por motivo"
                columnas={['Motivo', 'Veces', 'Costo']}
                filas={reporte.por_motivo.map((p) => [motivoDe(p.motivo), p.veces, soles(p.costo)])}
            />
            <Tabla
                titulo="Por sucursal"
                columnas={['Sucursal', 'Veces', 'Costo']}
                filas={reporte.por_sucursal.map((p) => [p.nombre, p.veces, soles(p.costo)])}
            />
            <div className="lg:col-span-2">
                <Tabla
                    titulo="Por insumo"
                    columnas={['Insumo', 'Cantidad', 'Costo']}
                    filas={reporte.por_insumo.map((p) => [
                        p.nombre,
                        `${cantidadTexto(p.cantidad)} ${p.unidad}`,
                        soles(p.costo),
                    ])}
                />
            </div>
        </div>
    );
}

function NuevaMerma({ insumos, productos, lotes, ruta, onClose }: Props & { ruta: string; onClose: () => void }) {
    const [de, setDe] = useState<'insumo' | 'plato'>('insumo');
    const form = useForm({
        insumo_id: '' as number | '',
        producto_id: '' as number | '',
        lote_id: '' as number | '',
        cantidad: '',
        motivo: 'vencido',
        nota: '',
    });
    const d = form.data;
    const errores = form.errors as Record<string, string>;
    const insumo = insumos.find((i) => i.id === d.insumo_id);
    const delInsumo = lotes.filter((l) => l.insumo_id === d.insumo_id);

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            insumo_id: de === 'insumo' ? x.insumo_id || null : null,
            producto_id: de === 'plato' ? x.producto_id || null : null,
            lote_id: de === 'insumo' ? x.lote_id || null : null,
            cantidad: x.cantidad || '0',
            motivo: x.motivo,
            nota: x.nota || null,
        }));
        form.post(ruta, { preserveScroll: true, onSuccess: onClose });
    }

    return (
        <Modal
            open
            onClose={onClose}
            title="Registrar merma"
            size="lg"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-merma" loading={form.processing}>
                        Registrar
                    </Button>
                </>
            }
        >
            <form id="form-merma" onSubmit={guardar} className="space-y-4">
                <PestanasModal
                    items={[
                        { key: 'insumo', label: 'Insumo', icon: Package },
                        { key: 'plato', label: 'Plato', icon: ChefHat },
                    ]}
                    value={de}
                    onChange={(v: 'insumo' | 'plato') => {
                        setDe(v);
                        form.clearErrors();
                    }}
                />
                {de === 'insumo' ? (
                    <div className="grid grid-cols-2 gap-3">
                        <SearchSelect
                            label="Insumo"
                            value={d.insumo_id}
                            onChange={(id: number) => form.setData({ ...d, insumo_id: Number(id) || '', lote_id: '' })}
                            placeholder="Busca un insumo…"
                            error={errores.insumo_id}
                            options={insumos.map((i) => ({ value: i.id, label: i.nombre, detalle: i.unidad }))}
                        />
                        <SearchSelect
                            label="Lote"
                            value={d.lote_id}
                            onChange={(id: number) => form.setData('lote_id', Number(id) || '')}
                            placeholder={delInsumo.length ? 'Los que vencen antes' : 'Sin lotes'}
                            disabled={delInsumo.length === 0}
                            error={errores.lote_id}
                            options={delInsumo.map((l) => ({
                                value: l.id,
                                label: l.codigo ?? `Lote #${l.id}`,
                                detalle: `${cantidadTexto(l.cantidad)}${l.vence_en ? ` · vence ${fechaCorta(l.vence_en)}` : ''}`,
                            }))}
                        />
                    </div>
                ) : (
                    <SearchSelect
                        label="Plato"
                        value={d.producto_id}
                        onChange={(id: number) => form.setData('producto_id', Number(id) || '')}
                        placeholder="Busca un plato con receta…"
                        error={errores.producto_id}
                        options={productos.map((p) => ({ value: p.id, label: p.nombre }))}
                    />
                )}
                <div className="grid grid-cols-2 gap-3">
                    <Input
                        label={de === 'plato' ? 'Porciones' : `Cantidad${insumo ? ` (${insumo.unidad})` : ''}`}
                        type="number"
                        step="0.001"
                        min="0"
                        icon={null}
                        value={d.cantidad}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('cantidad', e.target.value)}
                        error={errores.cantidad}
                    />
                    <Select
                        label="Motivo"
                        icon={null}
                        value={d.motivo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('motivo', e.target.value)}
                        error={errores.motivo}
                        options={Object.entries(MOTIVOS).map(([value, m]) => ({ value, label: m.label }))}
                    />
                </div>
                <Input
                    label="Nota"
                    opcional={d.motivo !== 'otro'}
                    maxLength={255}
                    placeholder="Se cayó la bandeja…"
                    value={d.nota}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                    error={errores.nota}
                />
                {errores.sucursal && <Alert variant="error">{errores.sucursal}</Alert>}
            </form>
        </Modal>
    );
}

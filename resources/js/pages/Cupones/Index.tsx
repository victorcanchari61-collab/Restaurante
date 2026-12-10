import { Head, router, useForm } from '@inertiajs/react';
import { Ban, Edit, Ticket, TicketCheck, TicketPercent, TicketX, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    FiltroSucursal,
    SucursalesCampo,
    SucursalesChips,
    filtrarPorSucursal,
    nombresSucursales,
    sucursalesIniciales,
    type SucursalCatalogo,
} from '@/components/SucursalesCatalogo';
import { Badge, Button, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Cupon {
    id: number;
    codigo: string;
    descripcion: string | null;
    tipo: 'porcentaje' | 'monto';
    valor: string;
    minimo: string;
    usos_max: number | null;
    usos: number;
    desde: string | null;
    hasta: string | null;
    activo: boolean;
    sucursales?: SucursalCatalogo[];
}

interface Props {
    cupones: Cupon[];
    tipos: string[];
    hoy: string;
    sucursales: SucursalCatalogo[];
    sucursal_activa: number;
    filtros: { sucursal: number };
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#e11d48', '#0891b2', '#94a3b8'];
const corta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
const valorDe = (c: Cupon) => (c.tipo === 'porcentaje' ? `${Number(c.valor)}%` : soles(c.valor));

export default function CuponesIndex({ cupones, hoy, sucursales, sucursal_activa, filtros }: Props) {
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const [editando, setEditando] = useState<Cupon | null>(null);
    const [eliminando, setEliminando] = useState<Cupon | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const vacia = {
        codigo: '',
        descripcion: '',
        tipo: 'porcentaje' as Cupon['tipo'],
        valor: '',
        minimo: '',
        usos_max: '',
        desde: '',
        hasta: '',
        activo: true,
        sucursales: [] as number[],
    };
    const form = useForm(vacia);
    const d = form.data;

    const vencido = (c: Cupon) => Boolean(c.hasta && c.hasta.slice(0, 10) < hoy);
    const agotado = (c: Cupon) => c.usos_max !== null && c.usos >= c.usos_max;
    const disponible = (c: Cupon) => c.activo && !vencido(c) && !agotado(c) && !(c.desde && c.desde.slice(0, 10) > hoy);

    function abrir(c: Cupon | null) {
        setEditando(c);
        form.clearErrors();
        form.setData(
            c
                ? {
                      codigo: c.codigo,
                      descripcion: c.descripcion ?? '',
                      tipo: c.tipo,
                      valor: String(Number(c.valor)),
                      minimo: Number(c.minimo) ? String(Number(c.minimo)) : '',
                      usos_max: c.usos_max ? String(c.usos_max) : '',
                      desde: c.desde?.slice(0, 10) ?? '',
                      hasta: c.hasta?.slice(0, 10) ?? '',
                      activo: c.activo,
                      sucursales: sucursalesIniciales(c, sucursal_activa),
                  }
                : { ...vacia, sucursales: sucursalesIniciales(null, sucursal_activa) },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            ...x,
            descripcion: x.descripcion || null,
            minimo: x.minimo || '0',
            usos_max: x.usos_max ? Number(x.usos_max) : null,
            desde: x.desde || null,
            hasta: x.hasta || null,
        }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/cupones/${editando.id}`, opciones);
        else form.post('/cupones', opciones);
    }

    const n = cupones.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (c: Cupon) => boolean) => {
        const k = cupones.filter(filtro).length;
        return { label, valor: String(k), icono, tono, filtro, parte: n ? k / n : 0 };
    };
    const usados = cupones.filter((c) => c.usos > 0).sort((a, b) => b.usos - a.usos);
    const cifras = {
        tarjetas: [
            { label: 'Cupones', valor: String(n), icono: Ticket, tono: 'modulo', todas: true },
            tarjeta('Disponibles', TicketCheck, 'verde', disponible),
            tarjeta('Agotados', TicketX, 'ambar', agotado),
            tarjeta('Vencidos o apagados', Ban, 'neutro', (c) => !c.activo || vencido(c)),
        ],
        reparto: {
            titulo: 'Usos por cupón',
            partes: usados.map((c, i) => ({ nombre: c.codigo, valor: c.usos, color: COLORES[i % COLORES.length] })),
        },
    };

    const columnas = [
        {
            key: 'codigo',
            label: 'Código',
            getSearchValue: (c: Cupon) => `${c.codigo} ${c.descripcion ?? ''}`,
            render: (c: Cupon) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <TicketPercent className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-mono font-semibold text-warm-900">{c.codigo}</p>
                        {c.descripcion && <p className="text-xs text-warm-500">{c.descripcion}</p>}
                    </div>
                </div>
            ),
        },
        {
            key: 'valor',
            label: 'Descuento',
            align: 'right',
            render: (c: Cupon) => <span className="font-semibold">{valorDe(c)}</span>,
        },
        {
            key: 'minimo',
            label: 'Cuenta mínima',
            align: 'right',
            render: (c: Cupon) => (Number(c.minimo) > 0 ? soles(c.minimo) : <span className="text-warm-400">—</span>),
        },
        {
            key: 'usos',
            label: 'Usos',
            align: 'right',
            render: (c: Cupon) => `${c.usos}${c.usos_max ? ` / ${c.usos_max}` : ''}`,
        },
        {
            key: 'vigencia',
            label: 'Vigencia',
            render: (c: Cupon) =>
                c.desde || c.hasta ? (
                    <span className="whitespace-nowrap">
                        {c.desde ? corta(c.desde) : '…'} al {c.hasta ? corta(c.hasta) : '…'}
                    </span>
                ) : (
                    <span className="text-warm-400">Siempre</span>
                ),
        },
        {
            key: 'sucursales',
            label: 'Sucursales',
            getSearchValue: (c: Cupon) => nombresSucursales(c.sucursales),
            render: (c: Cupon) => <SucursalesChips sucursales={c.sucursales} />,
        },
        {
            key: 'estado',
            label: 'Estado',
            render: (c: Cupon) =>
                !c.activo ? (
                    <Badge variant="gray">Apagado</Badge>
                ) : vencido(c) ? (
                    <Badge variant="red">Vencido</Badge>
                ) : agotado(c) ? (
                    <Badge variant="amber">Agotado</Badge>
                ) : disponible(c) ? (
                    <Badge variant="green">Disponible</Badge>
                ) : (
                    <Badge variant="blue">Programado</Badge>
                ),
        },
        {
            type: 'actions',
            width: '100px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Cupon) => (
                <>
                    {puede('cupon.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(c)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('cupon.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(c);
                            }}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    return (
        <AppLayout title="Cupones">
            <Head title="Cupones" />
            <PageHeader
                title="Cupones"
                actions={puede('cupon.create') && <CreateButton onClick={() => abrir(null)}>Nuevo cupón</CreateButton>}
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={cupones}
                    searchPlaceholder="Buscar cupón..."
                    filtrosExtraActivos={filtros.sucursal ? 1 : 0}
                    onRestablecerFiltrosExtra={() => filtrarPorSucursal('/cupones', 0)}
                    filtrosExtra={
                        sucursales.length > 1 ? (
                            <FiltroSucursal ruta="/cupones" sucursales={sucursales} valor={filtros.sucursal} />
                        ) : null
                    }
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar cupón' : 'Nuevo cupón'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-cupon" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-cupon" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Input
                        label="Código"
                        placeholder="BIENVENIDA"
                        autoFocus
                        value={d.codigo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                            form.setData('codigo', e.target.value.toUpperCase())
                        }
                        error={form.errors.codigo}
                    />
                    <Input
                        label="Descripción"
                        opcional
                        value={d.descripcion}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('descripcion', e.target.value)}
                        error={form.errors.descripcion}
                    />
                    <Select
                        label="Tipo"
                        icon={null}
                        value={d.tipo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            form.setData('tipo', e.target.value as Cupon['tipo'])
                        }
                        options={[
                            { value: 'porcentaje', label: 'Porcentaje (%)' },
                            { value: 'monto', label: 'Monto fijo (S/)' },
                        ]}
                    />
                    <Input
                        label={d.tipo === 'porcentaje' ? 'Descuento (%)' : 'Descuento (S/)'}
                        type="number"
                        step="0.01"
                        min="0"
                        value={d.valor}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('valor', e.target.value)}
                        error={form.errors.valor}
                    />
                    <Input
                        label="Cuenta mínima (S/)"
                        type="number"
                        step="0.01"
                        min="0"
                        opcional
                        value={d.minimo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('minimo', e.target.value)}
                        error={form.errors.minimo}
                    />
                    <Input
                        label="Cuántas veces se puede usar"
                        type="number"
                        min="1"
                        opcional
                        placeholder="Sin límite"
                        value={d.usos_max}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('usos_max', e.target.value)}
                        error={form.errors.usos_max}
                    />
                    <Input
                        label="Desde"
                        type="date"
                        opcional
                        value={d.desde}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('desde', e.target.value)}
                        error={form.errors.desde}
                    />
                    <Input
                        label="Hasta"
                        type="date"
                        opcional
                        value={d.hasta}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hasta', e.target.value)}
                        error={form.errors.hasta}
                    />
                    <div className="col-span-2">
                        <SucursalesCampo
                            sucursales={sucursales}
                            value={d.sucursales}
                            onChange={(ids) => form.setData('sucursales', ids)}
                            error={form.errors.sucursales}
                        />
                    </div>
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={d.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Cupón activo
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar cupón"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar el cupón {eliminando?.codigo}?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/cupones/${eliminando.id}`, {
                                    preserveScroll: true,
                                    onSuccess: () => setEliminando(null),
                                    onError: (e) => setErrorEliminar(e.cupon ?? 'No se pudo eliminar.'),
                                })
                            }
                        >
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

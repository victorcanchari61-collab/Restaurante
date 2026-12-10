import { Head, router, useForm } from '@inertiajs/react';
import { Ban, CalendarClock, Edit, Percent, Tag, Timer, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Alcance = 'todo' | 'categoria' | 'producto';

interface Promocion {
    id: number;
    sucursal_id: number | null;
    nombre: string;
    porcentaje: string;
    alcance: Alcance;
    categoria_id: number | null;
    producto_id: number | null;
    dias: string | null;
    hora_desde: string | null;
    hora_hasta: string | null;
    desde: string | null;
    hasta: string | null;
    activo: boolean;
}

interface Props {
    promociones: Promocion[];
    categorias: { id: number; nombre: string; sucursal_id: number }[];
    productos: { id: number; nombre: string; categoria_id: number; sucursal_id: number }[];
    sucursales: { id: number; nombre: string }[];
    hoy: string;
    hora: string;
    dia: number;
}

const DIAS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];
const ALCANCES: Record<Alcance, string> = {
    todo: 'Toda la carta',
    categoria: 'Una categoría',
    producto: 'Un producto',
};
const COLORES = ['#2a78d6', '#eb6834', '#1baf7a'];
const corta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}`;

function enHorario(desde: string | null, hasta: string | null, hora: string) {
    if (!desde && !hasta) return true;
    if (!desde) return hora < hasta!;
    if (!hasta) return hora >= desde;
    return desde <= hasta ? hora >= desde && hora < hasta : hora >= desde || hora < hasta;
}

export default function PromocionesIndex({ promociones, categorias, productos, sucursales, hoy, hora, dia }: Props) {
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const [editando, setEditando] = useState<Promocion | null>(null);
    const [eliminando, setEliminando] = useState<Promocion | null>(null);
    const vacia = {
        nombre: '',
        porcentaje: '',
        alcance: 'todo' as Alcance,
        categoria_id: '' as number | '',
        producto_id: '' as number | '',
        sucursal_id: '' as number | '',
        dias: [] as number[],
        hora_desde: '',
        hora_hasta: '',
        desde: '',
        hasta: '',
        activo: true,
    };
    const form = useForm(vacia);
    const d = form.data;
    // Una categoría o un producto es de la carta de una sola sucursal.
    const deCarta = d.alcance !== 'todo';
    const unica = sucursales.length === 1 ? sucursales[0].id : '';
    const sucursalCarta = d.sucursal_id || unica;

    const vencida = (p: Promocion) => Boolean(p.hasta && p.hasta.slice(0, 10) < hoy);
    const programada = (p: Promocion) => Boolean(p.desde && p.desde.slice(0, 10) > hoy);
    const ahora = (p: Promocion) =>
        p.activo &&
        !vencida(p) &&
        !programada(p) &&
        (!p.dias || p.dias.split(',').includes(String(dia))) &&
        enHorario(p.hora_desde, p.hora_hasta, hora);

    function abrir(p: Promocion | null) {
        setEditando(p);
        form.clearErrors();
        form.setData(
            p
                ? {
                      nombre: p.nombre,
                      porcentaje: String(Number(p.porcentaje)),
                      alcance: p.alcance,
                      categoria_id: p.categoria_id ?? '',
                      producto_id: p.producto_id ?? '',
                      sucursal_id: p.sucursal_id ?? '',
                      dias: p.dias ? p.dias.split(',').map(Number) : [],
                      hora_desde: p.hora_desde ?? '',
                      hora_hasta: p.hora_hasta ?? '',
                      desde: p.desde?.slice(0, 10) ?? '',
                      hasta: p.hasta?.slice(0, 10) ?? '',
                      activo: p.activo,
                  }
                : vacia,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((x) => ({
            ...x,
            categoria_id: x.alcance === 'categoria' ? x.categoria_id || null : null,
            producto_id: x.alcance === 'producto' ? x.producto_id || null : null,
            sucursal_id: x.sucursal_id || (x.alcance !== 'todo' && unica) || null,
            hora_desde: x.hora_desde || null,
            hora_hasta: x.hora_hasta || null,
            desde: x.desde || null,
            hasta: x.hasta || null,
        }));
        const opciones = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/promociones/${editando.id}`, opciones);
        else form.post('/promociones', opciones);
    }

    const aQue = (p: Promocion) =>
        p.alcance === 'categoria'
            ? `Categoría ${categorias.find((c) => c.id === p.categoria_id)?.nombre ?? ''}`
            : p.alcance === 'producto'
              ? (productos.find((x) => x.id === p.producto_id)?.nombre ?? 'Producto')
              : 'Toda la carta';
    const cuando = (p: Promocion) =>
        [
            p.dias
                ? p.dias
                      .split(',')
                      .map((n) => DIAS[Number(n) - 1])
                      .join(', ')
                : 'Todos los días',
            p.hora_desde || p.hora_hasta ? `${p.hora_desde ?? '00:00'}–${p.hora_hasta ?? '24:00'}` : null,
            p.desde || p.hasta ? `${p.desde ? corta(p.desde) : '…'} al ${p.hasta ? corta(p.hasta) : '…'}` : null,
        ]
            .filter(Boolean)
            .join(' · ');

    const n = promociones.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (p: Promocion) => boolean) => {
        const c = promociones.filter(filtro).length;
        return { label, valor: String(c), icono, tono, filtro, parte: n ? c / n : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Promociones', valor: String(n), icono: Tag, tono: 'modulo', todas: true },
            tarjeta('Vigentes ahora', Timer, 'verde', ahora),
            tarjeta('Programadas', CalendarClock, 'ambar', (p) => p.activo && programada(p)),
            tarjeta('Vencidas o apagadas', Ban, 'neutro', (p) => !p.activo || vencida(p)),
        ],
        reparto: {
            titulo: 'A qué se aplican',
            partes: (['todo', 'categoria', 'producto'] as Alcance[]).map((a, i) => ({
                nombre: ALCANCES[a],
                valor: promociones.filter((p) => p.alcance === a).length,
                color: COLORES[i],
            })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Promoción',
            render: (p: Promocion) => (
                <div className="whitespace-nowrap">
                    <p className="font-medium text-warm-900">{p.nombre}</p>
                    <p className="text-xs text-warm-500">{aQue(p)}</p>
                </div>
            ),
        },
        {
            key: 'porcentaje',
            label: 'Descuento',
            align: 'right',
            getSortValue: (p: Promocion) => Number(p.porcentaje),
            render: (p: Promocion) => <span className="font-semibold">{Number(p.porcentaje)}%</span>,
        },
        {
            key: 'cuando',
            label: 'Cuándo',
            getSearchValue: cuando,
            render: (p: Promocion) => <span className="text-sm">{cuando(p)}</span>,
        },
        ...(sucursales.length > 1
            ? [
                  {
                      key: 'sucursal',
                      label: 'Sucursal',
                      render: (p: Promocion) => sucursales.find((s) => s.id === p.sucursal_id)?.nombre ?? 'Todas',
                  },
              ]
            : []),
        {
            key: 'estado',
            label: 'Estado',
            render: (p: Promocion) =>
                !p.activo ? (
                    <Badge variant="gray">Apagada</Badge>
                ) : vencida(p) ? (
                    <Badge variant="red">Vencida</Badge>
                ) : programada(p) ? (
                    <Badge variant="amber">Programada</Badge>
                ) : ahora(p) ? (
                    <Badge variant="green">Vigente ahora</Badge>
                ) : (
                    <Badge variant="blue">Fuera de horario</Badge>
                ),
        },
        {
            type: 'actions',
            width: '100px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Promocion) => (
                <>
                    {puede('promocion.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(p)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('promocion.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => setEliminando(p)}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    const selectorSucursal = (
        <SearchSelect
            label="Sucursal"
            icon={null}
            placeholder={deCarta ? 'Elige…' : 'Todas'}
            value={d.sucursal_id}
            onChange={(id: number | '') =>
                id !== d.sucursal_id && form.setData({ ...d, sucursal_id: id, categoria_id: '', producto_id: '' })
            }
            error={form.errors.sucursal_id}
            options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
        />
    );

    return (
        <AppLayout title="Promociones">
            <Head title="Promociones" />
            <PageHeader
                title="Promociones"
                actions={
                    puede('promocion.create') && (
                        <CreateButton onClick={() => abrir(null)}>Nueva promoción</CreateButton>
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={promociones} searchPlaceholder="Buscar promoción..." />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar promoción' : 'Nueva promoción'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-promocion" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-promocion" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <Input
                        label="Nombre"
                        placeholder="Happy hour, Martes de pizza…"
                        autoFocus
                        value={d.nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                        error={form.errors.nombre}
                    />
                    <Input
                        label="Descuento (%)"
                        type="number"
                        min="1"
                        max="100"
                        icon={Percent}
                        value={d.porcentaje}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('porcentaje', e.target.value)}
                        error={form.errors.porcentaje}
                    />
                    <Select
                        label="Se aplica a"
                        icon={null}
                        value={d.alcance}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            form.setData('alcance', e.target.value as Alcance)
                        }
                        options={(Object.keys(ALCANCES) as Alcance[]).map((a) => ({ value: a, label: ALCANCES[a] }))}
                    />
                    {deCarta && sucursales.length > 1 && selectorSucursal}
                    {d.alcance === 'categoria' && (
                        <Select
                            label="Categoría"
                            icon={null}
                            value={d.categoria_id}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                form.setData('categoria_id', e.target.value ? Number(e.target.value) : '')
                            }
                            error={form.errors.categoria_id}
                            options={[
                                { value: '', label: 'Elige…' },
                                ...categorias
                                    .filter((c) => c.sucursal_id === sucursalCarta)
                                    .map((c) => ({ value: c.id, label: c.nombre })),
                            ]}
                        />
                    )}
                    {d.alcance === 'producto' && (
                        <SearchSelect
                            label="Producto"
                            value={d.producto_id}
                            placeholder="Busca el producto…"
                            onChange={(id: number) => form.setData('producto_id', id ? Number(id) : '')}
                            error={form.errors.producto_id}
                            options={productos
                                .filter((p) => p.sucursal_id === sucursalCarta)
                                .map((p) => ({ value: p.id, label: p.nombre }))}
                        />
                    )}
                    {(d.alcance === 'todo' || sucursales.length > 1) && <div />}

                    <div className="col-span-2">
                        <p className="mb-1.5 text-sm font-medium text-gray-700">Días (ninguno marcado = todos)</p>
                        <div className="flex flex-wrap gap-1.5">
                            {DIAS.map((nombre, i) => {
                                const n = i + 1;
                                const on = d.dias.includes(n);
                                return (
                                    <button
                                        key={nombre}
                                        type="button"
                                        onClick={() =>
                                            form.setData('dias', on ? d.dias.filter((x) => x !== n) : [...d.dias, n])
                                        }
                                        className={cn(
                                            'cursor-pointer rounded-lg border px-3 py-1.5 text-sm font-semibold transition',
                                            on
                                                ? 'border-primary-600 bg-primary-50 text-primary-700'
                                                : 'border-slate-200 bg-white text-slate-600',
                                        )}
                                    >
                                        {nombre}
                                    </button>
                                );
                            })}
                        </div>
                        {form.errors.dias && <p className="mt-1 text-sm text-red-600">{form.errors.dias}</p>}
                    </div>
                    <Input
                        label="Desde la hora"
                        type="time"
                        opcional
                        value={d.hora_desde}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hora_desde', e.target.value)}
                        error={form.errors.hora_desde}
                    />
                    <Input
                        label="Hasta la hora"
                        type="time"
                        opcional
                        value={d.hora_hasta}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hora_hasta', e.target.value)}
                        error={form.errors.hora_hasta}
                    />
                    <Input
                        label="Desde el día"
                        type="date"
                        opcional
                        value={d.desde}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('desde', e.target.value)}
                        error={form.errors.desde}
                    />
                    <Input
                        label="Hasta el día"
                        type="date"
                        opcional
                        value={d.hasta}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hasta', e.target.value)}
                        error={form.errors.hasta}
                    />
                    {!deCarta && sucursales.length > 1 && selectorSucursal}
                    <label className="mt-6 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={d.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Promoción activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar promoción"
                size="sm"
                mensaje={`¿Eliminar "${eliminando?.nombre}"? Las ventas ya cobradas conservan su descuento.`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/promociones/${eliminando.id}`, {
                                    preserveScroll: true,
                                    onSuccess: () => setEliminando(null),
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

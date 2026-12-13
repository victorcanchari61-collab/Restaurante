import { Head, router, useForm } from '@inertiajs/react';
import {
    Armchair,
    Ban,
    CalendarCheck,
    CalendarDays,
    Check,
    ChevronLeft,
    ChevronRight,
    Clock,
    DoorClosed,
    Edit,
    Plus,
    Tags,
    Trash2,
    UserX,
    Users,
    Wallet,
} from 'lucide-react';
import { useEffect, useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    Badge,
    Button,
    ConResumen,
    DataTable,
    Input,
    Modal,
    PestanasModal,
    SearchSelect,
    Select,
    Tabs,
} from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado = 'pendiente' | 'confirmada' | 'sentada' | 'cancelada' | 'no_vino';
type EstadoAdelanto = 'pendiente' | 'aplicado' | 'devuelto' | 'retenido';

interface Categoria {
    id: number;
    nombre: string;
    color: string | null;
    activo: boolean;
}

interface Reserva {
    id: number;
    mesa_id: number | null;
    area_id: number | null;
    categoria_id: number | null;
    nombre: string;
    telefono: string | null;
    personas: number;
    fecha: string;
    hora: string;
    hora_fin: string | null;
    estado: Estado;
    nota: string | null;
    adelanto: string;
    adelanto_metodo: string | null;
    adelanto_estado: EstadoAdelanto | null;
    mesa?: { numero: string } | null;
    area?: { nombre: string } | null;
    categoria?: Categoria | null;
}

interface Mesa {
    id: number;
    numero: string;
    capacidad: number;
    area?: { nombre: string };
}

interface Salon {
    id: number;
    nombre: string;
    capacidad: number | null;
    alquiler: string | null;
    consumo_minimo: string | null;
    padre?: { nombre: string } | null;
    mesas?: { id: number }[] | null;
    reservas: Reserva[];
}

interface ConCifras extends Categoria {
    reservas: number;
    personas: number;
}

interface Resumen {
    desde: string;
    hasta: string;
    categorias: ConCifras[];
    sin_categoria: { reservas: number; personas: number };
}

interface Medio {
    id: number;
    metodo: string;
    nombre: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    reservas: Reserva[];
    mesas: Mesa[];
    salones: Salon[];
    categorias: Resumen;
    medios: Medio[];
    caja_abierta: boolean;
    fecha: string;
    hoy: string;
    por_dia: Record<string, number>;
}

const ESTADOS: Record<Estado, { label: string; variant: 'gray' | 'green' | 'red' | 'amber' | 'blue' }> = {
    pendiente: { label: 'Pendiente', variant: 'amber' },
    confirmada: { label: 'Confirmada', variant: 'blue' },
    sentada: { label: 'Llegó', variant: 'green' },
    cancelada: { label: 'Cancelada', variant: 'gray' },
    no_vino: { label: 'No vino', variant: 'red' },
};
const ADELANTOS: Record<EstadoAdelanto, string> = {
    pendiente: 'por aplicar',
    aplicado: 'aplicado',
    devuelto: 'devuelto',
    retenido: 'retenido',
};
const METODOS = [
    { value: 'efectivo', label: 'Efectivo' },
    { value: 'yape', label: 'Yape' },
    { value: 'plin', label: 'Plin' },
    { value: 'tarjeta', label: 'Tarjeta' },
    { value: 'transferencia', label: 'Transferencia' },
];
const GRIS = '#94a3b8';
const activa = (r: Reserva) => r.estado === 'pendiente' || r.estado === 'confirmada';
const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado'];
const soles = (v: string | number | null) => `S/ ${Number(v || 0).toFixed(2)}`;
const conAdelanto = (r: Reserva) => Number(r.adelanto) > 0;

function mover(fecha: string, dias: number) {
    const d = new Date(`${fecha}T12:00:00`);
    d.setDate(d.getDate() + dias);
    return d.toISOString().slice(0, 10);
}

function nombreDia(fecha: string, hoy: string) {
    if (fecha === hoy) return 'Hoy';
    if (fecha === mover(hoy, 1)) return 'Mañana';
    const d = new Date(`${fecha}T12:00:00`);
    return `${DIAS[d.getDay()]} ${fecha.slice(8, 10)}/${fecha.slice(5, 7)}`;
}

const minutos = (h: string) => Number(h.slice(0, 2)) * 60 + Number(h.slice(3, 5));

/** Inicio y fin en minutos; una hora de fin menor que la de inicio es del día siguiente. */
function tramo(r: Reserva): [number, number] {
    const inicio = minutos(r.hora);
    if (!r.hora_fin) return [inicio, inicio + 120];
    const fin = minutos(r.hora_fin);
    return [inicio, fin <= inicio ? fin + 1440 : fin];
}

function lugar(r: Reserva) {
    if (r.area) return r.area.nombre;
    if (r.mesa) return `Mesa ${r.mesa.numero}`;
    return null;
}

function Punto({ color }: { color: string | null | undefined }) {
    return (
        <span className="inline-block h-2.5 w-2.5 shrink-0 rounded-full" style={{ backgroundColor: color || GRIS }} />
    );
}

export default function ReservasIndex({
    sucursal,
    sucursales,
    reservas,
    mesas,
    salones,
    categorias,
    medios,
    caja_abierta,
    fecha,
    hoy,
    por_dia,
}: Props) {
    const puede = usePermisos();
    const [vista, setVista] = useState('reservas');
    const [editando, setEditando] = useState<Reserva | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Reserva | null>(null);
    const [cerrando, setCerrando] = useState<{ reserva: Reserva; estado: Estado } | null>(null);
    const [categoriaFiltro, setCategoriaFiltro] = useState<number | ''>('');
    // undefined: cerrado; null: nueva categoría.
    const [categoria, setCategoria] = useState<Categoria | null | undefined>(undefined);
    const vacio = {
        tipo: 'mesa' as 'mesa' | 'salon',
        mesa_id: '' as number | '',
        area_id: '' as number | '',
        categoria_id: '' as number | '',
        nombre: '',
        telefono: '',
        personas: '2',
        fecha,
        hora: '20:00',
        hora_fin: '',
        nota: '',
        adelanto: '',
        adelanto_metodo: 'efectivo',
        adelanto_medio_cobro_id: '' as number | '',
        adelanto_operacion: '',
    };
    const form = useForm(vacio);
    const base = `/sucursales/${sucursal.id}/reservas`;
    const dia = fecha.slice(0, 10);
    const lista = categorias.categorias;

    function ir(params: Record<string, string>) {
        router.get(
            base,
            { fecha: dia, desde: categorias.desde.slice(0, 10), hasta: categorias.hasta.slice(0, 10), ...params },
            { preserveState: true, preserveScroll: true },
        );
    }

    function abrir(r: Reserva | null, salon?: Salon) {
        setEditando(r);
        form.clearErrors();
        form.setData(
            r
                ? {
                      ...vacio,
                      tipo: r.area_id ? 'salon' : 'mesa',
                      mesa_id: r.mesa_id ?? '',
                      area_id: r.area_id ?? '',
                      categoria_id: r.categoria_id ?? '',
                      nombre: r.nombre,
                      telefono: r.telefono ?? '',
                      personas: String(r.personas),
                      fecha: r.fecha.slice(0, 10),
                      hora: r.hora,
                      hora_fin: r.hora_fin ?? '',
                      nota: r.nota ?? '',
                  }
                : { ...vacio, fecha: dia, tipo: salon ? 'salon' : 'mesa', area_id: salon?.id ?? '' },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform(({ tipo, ...d }) => ({
            ...d,
            mesa_id: tipo === 'mesa' ? d.mesa_id || null : null,
            area_id: tipo === 'salon' ? d.area_id || null : null,
            categoria_id: d.categoria_id || null,
            personas: Number(d.personas),
            telefono: d.telefono || null,
            hora_fin: d.hora_fin || null,
            nota: d.nota || null,
            adelanto: d.adelanto || '0',
            adelanto_metodo: Number(d.adelanto) > 0 ? d.adelanto_metodo : null,
            adelanto_medio_cobro_id: d.adelanto_medio_cobro_id || null,
            adelanto_operacion: d.adelanto_operacion || null,
        }));
        const cerrar = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/reservas/${editando.id}`, cerrar);
        else form.post(base, cerrar);
    }

    function cambiar(r: Reserva, estado: Estado, adelanto?: 'devolver' | 'retener') {
        const cierra = estado === 'cancelada' || estado === 'no_vino';
        if (cierra && r.adelanto_estado === 'pendiente' && !adelanto) {
            setCerrando({ reserva: r, estado });
            return;
        }
        router.put(
            `/reservas/${r.id}/estado`,
            { estado, adelanto: adelanto ?? '' },
            { preserveScroll: true, onSuccess: () => setCerrando(null) },
        );
    }

    const filas = categoriaFiltro ? reservas.filter((r) => r.categoria_id === categoriaFiltro) : reservas;
    const total = filas.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (r: Reserva) => boolean) => {
        const n = filas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const personas = filas.filter((r) => r.estado !== 'cancelada').reduce((t, r) => t + r.personas, 0);
    const cifras = {
        tarjetas: [
            {
                label: `Reservas · ${personas} personas`,
                valor: total,
                icono: CalendarDays,
                tono: 'modulo',
                todas: true,
            },
            tarjeta('Pendientes', Clock, 'ambar', (r) => r.estado === 'pendiente'),
            tarjeta('Confirmadas', CalendarCheck, 'neutro', (r) => r.estado === 'confirmada'),
            tarjeta('Llegaron', Armchair, 'verde', (r) => r.estado === 'sentada'),
            tarjeta('Canceladas / no vino', UserX, 'rojo', (r) => r.estado === 'cancelada' || r.estado === 'no_vino'),
        ],
        reparto: {
            titulo: 'Próximos 30 días',
            formato: String,
            partes: Object.entries(por_dia)
                .sort(([a], [b]) => a.localeCompare(b))
                .slice(0, 6)
                .map(([d, n], i) => ({
                    nombre: nombreDia(d, hoy),
                    valor: n,
                    color: ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'][i],
                })),
        },
    };

    const columnas = [
        {
            key: 'hora',
            label: 'Hora',
            render: (r: Reserva) => (
                <span className="font-semibold whitespace-nowrap">
                    {r.hora}
                    {r.hora_fin && <span className="font-normal text-warm-500">–{r.hora_fin}</span>}
                </span>
            ),
        },
        {
            key: 'nombre',
            label: 'Cliente',
            render: (r: Reserva) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <CalendarDays className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{r.nombre}</p>
                        {r.nota && <p className="max-w-xs truncate text-xs text-warm-500">{r.nota}</p>}
                    </div>
                </div>
            ),
        },
        { key: 'telefono', label: 'Teléfono', render: (r: Reserva) => r.telefono ?? '—' },
        { key: 'personas', label: 'Personas', align: 'right' },
        {
            key: 'lugar',
            label: 'Mesa / salón',
            getSearchValue: (r: Reserva) => lugar(r) ?? '',
            render: (r: Reserva) =>
                r.area ? (
                    <span className="inline-flex items-center gap-1.5 font-medium">
                        <DoorClosed className="h-4 w-4 text-primary-600" /> {r.area.nombre}
                    </span>
                ) : (
                    (lugar(r) ?? <span className="text-warm-400">Sin asignar</span>)
                ),
        },
        {
            key: 'categoria',
            label: 'Categoría',
            getSearchValue: (r: Reserva) => r.categoria?.nombre ?? '',
            render: (r: Reserva) =>
                r.categoria ? (
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        <Punto color={r.categoria.color} /> {r.categoria.nombre}
                    </span>
                ) : (
                    '—'
                ),
        },
        {
            key: 'adelanto',
            label: 'Adelanto',
            align: 'right',
            render: (r: Reserva) =>
                conAdelanto(r) ? (
                    <div className="whitespace-nowrap">
                        <p className="font-medium">{soles(r.adelanto)}</p>
                        {r.adelanto_estado && <p className="text-xs text-warm-500">{ADELANTOS[r.adelanto_estado]}</p>}
                    </div>
                ) : (
                    '—'
                ),
        },
        {
            key: 'estado',
            label: 'Estado',
            render: (r: Reserva) => <Badge variant={ESTADOS[r.estado].variant}>{ESTADOS[r.estado].label}</Badge>,
        },
        {
            type: 'actions',
            width: '200px',
            key: 'actions',
            label: 'Acciones',
            actions: (r: Reserva) => (
                <>
                    {activa(r) && puede('reserva.estado') && (
                        <>
                            {r.estado === 'pendiente' && (
                                <button
                                    title="Confirmar"
                                    aria-label="Confirmar"
                                    onClick={() => cambiar(r, 'confirmada')}
                                    className={claseAccion('enviar')}
                                >
                                    <Check className="h-4 w-4" />
                                </button>
                            )}
                            <button
                                title="Llegó"
                                aria-label="Llegó"
                                onClick={() => cambiar(r, 'sentada')}
                                className={claseAccion('confirmar')}
                            >
                                <Armchair className="h-4 w-4" />
                            </button>
                            <button
                                title="No vino"
                                aria-label="No vino"
                                onClick={() => cambiar(r, 'no_vino')}
                                className={claseAccion('baja')}
                            >
                                <UserX className="h-4 w-4" />
                            </button>
                            <button
                                title="Cancelar"
                                aria-label="Cancelar"
                                onClick={() => cambiar(r, 'cancelada')}
                                className={claseAccion('anular')}
                            >
                                <Ban className="h-4 w-4" />
                            </button>
                        </>
                    )}
                    {activa(r) && puede('reserva.edit') && (
                        <button
                            title="Editar"
                            aria-label="Editar"
                            onClick={() => abrir(r)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('reserva.delete') && !conAdelanto(r) && (
                        <button
                            title="Eliminar"
                            aria-label="Eliminar"
                            onClick={() => setEliminando(r)}
                            className={claseAccion('eliminar')}
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    )}
                </>
            ),
        },
    ];

    const capacidad = Number(form.data.personas) || 0;
    const salonElegido = salones.find((s) => s.id === form.data.area_id);
    const mediosDelMetodo = medios.filter((m) => m.metodo === form.data.adelanto_metodo);
    const digital = form.data.adelanto_metodo !== 'efectivo';
    const opcionesCategoria = lista
        .filter((c) => c.activo || c.id === form.data.categoria_id)
        .map((c) => ({ value: c.id, label: c.nombre }));

    return (
        <AppLayout title="Reservas">
            <Head title="Reservas" />
            <PageHeader
                title={`Reservas · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/reservas`, { fecha })}
                            />
                        )}
                        {vista === 'categorias'
                            ? puede('reservacategoria.create') && (
                                  <CreateButton onClick={() => setCategoria(null)}>Nueva categoría</CreateButton>
                              )
                            : puede('reserva.create') && (
                                  <CreateButton onClick={() => abrir(null)}>Nueva reserva</CreateButton>
                              )}
                    </div>
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'reservas', label: 'Reservas', icon: CalendarDays, badge: reservas.length },
                        { key: 'salones', label: 'Salones', icon: DoorClosed, badge: salones.length },
                        { key: 'categorias', label: 'Categorías', icon: Tags },
                    ]}
                    value={vista}
                    onChange={setVista}
                />
            </div>

            {vista === 'reservas' && (
                <ConResumen cifras={cifras}>
                    <DataTable
                        columns={columnas}
                        rows={filas}
                        searchPlaceholder="Buscar por nombre, teléfono, mesa o salón..."
                        filtrosExtraActivos={(dia === hoy ? 0 : 1) + (categoriaFiltro ? 1 : 0)}
                        onRestablecerFiltrosExtra={() => {
                            setCategoriaFiltro('');
                            if (dia !== hoy) ir({ fecha: hoy });
                        }}
                        filtrosExtra={
                            <div className="space-y-3">
                                <SelectorDia dia={dia} hoy={hoy} ir={(f) => ir({ fecha: f })} />
                                <SearchSelect
                                    label="Categoría"
                                    value={categoriaFiltro}
                                    onChange={(id: number) => setCategoriaFiltro(id ? Number(id) : '')}
                                    placeholder="Todas"
                                    options={lista.map((c) => ({ value: c.id, label: c.nombre }))}
                                />
                            </div>
                        }
                    />
                </ConResumen>
            )}

            {vista === 'salones' && (
                <Salones
                    salones={salones}
                    dia={dia}
                    hoy={hoy}
                    ir={(f) => ir({ fecha: f })}
                    onReservar={puede('reserva.create') ? (s) => abrir(null, s) : undefined}
                />
            )}

            {vista === 'categorias' && (
                <Categorias
                    resumen={categorias}
                    ir={(desde, hasta) => ir({ desde, hasta })}
                    editando={categoria}
                    onEditar={setCategoria}
                />
            )}

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar reserva' : 'Nueva reserva'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-reserva" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-reserva" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    {salones.length > 0 && (
                        <div className="col-span-2">
                            <PestanasModal
                                items={[
                                    { key: 'mesa', label: 'Mesa', icon: Armchair },
                                    { key: 'salon', label: 'Salón privado', icon: DoorClosed },
                                ]}
                                value={form.data.tipo}
                                onChange={(t: 'mesa' | 'salon') => form.setData('tipo', t)}
                            />
                        </div>
                    )}
                    <div className="col-span-2">
                        <Input
                            label="A nombre de"
                            autoFocus
                            value={form.data.nombre}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                            error={form.errors.nombre}
                        />
                    </div>
                    <Input
                        label="Teléfono"
                        type="tel"
                        opcional
                        value={form.data.telefono}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('telefono', e.target.value)}
                        error={form.errors.telefono}
                    />
                    <Input
                        label="Personas"
                        type="number"
                        min="1"
                        value={form.data.personas}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('personas', e.target.value)}
                        error={form.errors.personas}
                    />
                    <div className="col-span-2">
                        <Input
                            label="Fecha"
                            type="date"
                            min={hoy}
                            value={form.data.fecha}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('fecha', e.target.value)}
                            error={form.errors.fecha}
                        />
                    </div>
                    <Input
                        label="Desde"
                        type="time"
                        value={form.data.hora}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hora', e.target.value)}
                        error={form.errors.hora}
                    />
                    <Input
                        label="Hasta"
                        type="time"
                        opcional={form.data.tipo === 'mesa'}
                        value={form.data.hora_fin}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hora_fin', e.target.value)}
                        error={form.errors.hora_fin}
                    />
                    <div className="col-span-2">
                        {form.data.tipo === 'salon' ? (
                            <SearchSelect
                                label="Salón"
                                value={form.data.area_id}
                                onChange={(id: number) => form.setData('area_id', id ? Number(id) : '')}
                                placeholder="Elige el salón"
                                error={form.errors.area_id}
                                options={salones.map((s) => ({
                                    value: s.id,
                                    label: s.padre ? `${s.padre.nombre} › ${s.nombre}` : s.nombre,
                                    detalle: detalleSalon(s),
                                }))}
                            />
                        ) : (
                            <SearchSelect
                                label="Mesa"
                                value={form.data.mesa_id}
                                onChange={(id: number) => form.setData('mesa_id', id ? Number(id) : '')}
                                placeholder="Sin asignar"
                                error={form.errors.mesa_id}
                                options={mesas
                                    .filter((m) => m.capacidad >= capacidad || m.id === form.data.mesa_id)
                                    .map((m) => ({
                                        value: m.id,
                                        label: `Mesa ${m.numero}`,
                                        detalle: `${m.capacidad} personas${m.area ? ` · ${m.area.nombre}` : ''}`,
                                    }))}
                            />
                        )}
                        {form.data.tipo === 'salon' && salonElegido && (
                            <p className="mt-1.5 text-xs text-warm-500">{detalleSalon(salonElegido)}</p>
                        )}
                    </div>
                    <div className="col-span-2">
                        <SearchSelect
                            label="Categoría"
                            value={form.data.categoria_id}
                            onChange={(id: number) => form.setData('categoria_id', id ? Number(id) : '')}
                            placeholder="Sin categoría"
                            error={form.errors.categoria_id}
                            options={opcionesCategoria}
                        />
                    </div>
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            placeholder="Silla para bebé, decoración…"
                            value={form.data.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                            error={form.errors.nota}
                        />
                    </div>
                    {editando && conAdelanto(editando) ? (
                        <div className="col-span-2 flex items-center gap-2 rounded-lg bg-slate-50 px-3 py-2 text-sm">
                            <Wallet className="h-4 w-4 text-primary-600" />
                            Adelanto {soles(editando.adelanto)} · {editando.adelanto_metodo}
                            {editando.adelanto_estado && ` · ${ADELANTOS[editando.adelanto_estado]}`}
                        </div>
                    ) : (
                        <>
                            <Input
                                label="Adelanto"
                                type="number"
                                min="0"
                                step="0.10"
                                opcional
                                placeholder="0.00"
                                value={form.data.adelanto}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    form.setData('adelanto', e.target.value)
                                }
                                error={form.errors.adelanto}
                            />
                            {Number(form.data.adelanto) > 0 && (
                                <Select
                                    label="Pagó con"
                                    value={form.data.adelanto_metodo}
                                    options={METODOS}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) => {
                                        form.setData((d) => ({
                                            ...d,
                                            adelanto_metodo: e.target.value,
                                            adelanto_medio_cobro_id: '',
                                        }));
                                    }}
                                    error={
                                        form.errors.adelanto_metodo ??
                                        (!digital && !caja_abierta ? 'No hay caja abierta.' : undefined)
                                    }
                                />
                            )}
                            {Number(form.data.adelanto) > 0 && digital && mediosDelMetodo.length > 1 && (
                                <SearchSelect
                                    label="Entró a"
                                    value={form.data.adelanto_medio_cobro_id}
                                    onChange={(id: number) =>
                                        form.setData('adelanto_medio_cobro_id', id ? Number(id) : '')
                                    }
                                    placeholder="Elige el medio"
                                    error={form.errors.adelanto_medio_cobro_id}
                                    options={mediosDelMetodo.map((m) => ({ value: m.id, label: m.nombre }))}
                                />
                            )}
                            {Number(form.data.adelanto) > 0 && digital && (
                                <Input
                                    label="N° de operación"
                                    opcional
                                    value={form.data.adelanto_operacion}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        form.setData('adelanto_operacion', e.target.value)
                                    }
                                    error={form.errors.adelanto_operacion}
                                />
                            )}
                        </>
                    )}
                </form>
            </Modal>

            <Modal
                open={cerrando !== null}
                onClose={() => setCerrando(null)}
                title={cerrando?.estado === 'no_vino' ? 'No vino' : 'Cancelar reserva'}
                size="sm"
                mensaje={
                    cerrando &&
                    `${cerrando.reserva.nombre} dejó un adelanto de ${soles(cerrando.reserva.adelanto)} (${cerrando.reserva.adelanto_metodo}). ¿Se devuelve o se retiene?`
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setCerrando(null)}>
                            Volver
                        </Button>
                        <Button
                            variant="secondary"
                            onClick={() => cerrando && cambiar(cerrando.reserva, cerrando.estado, 'retener')}
                        >
                            Retener
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() => cerrando && cambiar(cerrando.reserva, cerrando.estado, 'devolver')}
                        >
                            Devolver
                        </Button>
                    </>
                }
            />

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar reserva"
                size="sm"
                mensaje={`¿Eliminar la reserva de "${eliminando?.nombre}"?`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/reservas/${eliminando.id}`, {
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

function detalleSalon(s: Salon) {
    const partes = [s.capacidad ? `${s.capacidad} personas` : null];
    if (Number(s.alquiler) > 0) partes.push(`alquiler ${soles(s.alquiler)}`);
    if (Number(s.consumo_minimo) > 0) partes.push(`consumo mín. ${soles(s.consumo_minimo)}`);
    if (!s.mesas?.length) partes.push('sin mesas');
    return partes.filter(Boolean).join(' · ');
}

function SelectorDia({ dia, hoy, ir }: { dia: string; hoy: string; ir: (fecha: string) => void }) {
    return (
        <div className="flex items-end gap-2">
            <Button variant="secondary" aria-label="Día anterior" onClick={() => ir(mover(dia, -1))}>
                <ChevronLeft className="h-4 w-4" />
            </Button>
            <div className="flex-1">
                <Input
                    label="Fecha"
                    type="date"
                    value={dia}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => e.target.value && ir(e.target.value)}
                />
            </div>
            <Button variant="secondary" aria-label="Día siguiente" onClick={() => ir(mover(dia, 1))}>
                <ChevronRight className="h-4 w-4" />
            </Button>
            <Button variant="secondary" disabled={dia === hoy} onClick={() => ir(hoy)}>
                Hoy
            </Button>
        </div>
    );
}

/** Cada salón privado en una franja horaria del día, con sus reservas (y las de sus mesas) encima. */
function Salones({
    salones,
    dia,
    hoy,
    ir,
    onReservar,
}: {
    salones: Salon[];
    dia: string;
    hoy: string;
    ir: (fecha: string) => void;
    onReservar?: (s: Salon) => void;
}) {
    const tramos = salones.flatMap((s) => s.reservas.map(tramo));
    const desde = Math.floor(Math.min(12 * 60, ...tramos.map(([a]) => a)) / 60) * 60;
    const hasta = Math.ceil(Math.max(24 * 60, ...tramos.map(([, b]) => b)) / 60) * 60;
    const largo = hasta - desde;
    const horas = Array.from({ length: largo / 60 + 1 }, (_, i) => desde + i * 60).filter((_, i) => i % 2 === 0);
    const pos = (m: number) => `${((m - desde) / largo) * 100}%`;

    return (
        <div className="space-y-3">
            <div className="flex flex-wrap items-center gap-3 rounded-xl border border-edge bg-white p-3 shadow-sm">
                <p className="font-semibold text-warm-900 capitalize">{nombreDia(dia, hoy)}</p>
                <div className="ml-auto w-full max-w-md">
                    <SelectorDia dia={dia} hoy={hoy} ir={ir} />
                </div>
            </div>
            {salones.length === 0 ? (
                <div className="rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center text-sm text-warm-500">
                    No hay salones privados. Márcalos en Áreas y mesas.
                </div>
            ) : (
                <div className="rounded-xl border border-edge bg-white p-3 shadow-sm">
                    <div className="relative mb-1 ml-48 h-5 text-[11px] text-warm-500">
                        {horas.map((m) => (
                            <span key={m} className="absolute -translate-x-1/2" style={{ left: pos(m) }}>
                                {String(Math.floor(m / 60) % 24).padStart(2, '0')}:00
                            </span>
                        ))}
                    </div>
                    <div className="divide-y divide-slate-100">
                        {salones.map((s) => (
                            <div key={s.id} className="flex items-center gap-3 py-2">
                                <div className="w-45 shrink-0">
                                    <p className="flex items-center gap-1.5 truncate font-medium text-warm-900">
                                        <DoorClosed className="h-4 w-4 shrink-0 text-primary-600" />
                                        {s.padre ? `${s.padre.nombre} › ${s.nombre}` : s.nombre}
                                    </p>
                                    <p className="flex items-center gap-2 text-xs text-warm-500">
                                        <span className="inline-flex items-center gap-1">
                                            <Users className="h-3 w-3" /> {s.capacidad ?? '—'}
                                        </span>
                                        {onReservar && (
                                            <button
                                                type="button"
                                                onClick={() => onReservar(s)}
                                                className="inline-flex cursor-pointer items-center gap-0.5 font-semibold text-primary-700 hover:underline"
                                            >
                                                <Plus className="h-3 w-3" /> Reservar
                                            </button>
                                        )}
                                    </p>
                                </div>
                                <div className="relative h-10 flex-1 rounded-lg bg-emerald-50 ring-1 ring-emerald-100">
                                    {horas.map((m) => (
                                        <span
                                            key={m}
                                            className="absolute inset-y-0 w-px bg-white"
                                            style={{ left: pos(m) }}
                                        />
                                    ))}
                                    {s.reservas.map((r) => {
                                        const [a, b] = tramo(r);
                                        return (
                                            <div
                                                key={r.id}
                                                title={`${r.hora}–${r.hora_fin ?? ''} · ${r.nombre} · ${r.personas} personas${r.mesa ? ` · mesa ${r.mesa.numero}` : ''}`}
                                                className="absolute inset-y-1 overflow-hidden rounded-md px-1.5 text-[11px] leading-8 font-semibold whitespace-nowrap text-white shadow-sm"
                                                style={{
                                                    left: pos(a),
                                                    width: `${((b - a) / largo) * 100}%`,
                                                    backgroundColor: r.categoria?.color || (r.mesa ? GRIS : '#2563eb'),
                                                    opacity: r.estado === 'pendiente' ? 0.75 : 1,
                                                }}
                                            >
                                                {r.mesa ? `Mesa ${r.mesa.numero} · ` : ''}
                                                {r.nombre}
                                            </div>
                                        );
                                    })}
                                </div>
                            </div>
                        ))}
                    </div>
                </div>
            )}
        </div>
    );
}

/** El catálogo de categorías de reserva, con cuántas reservas juntó cada una en el periodo. */
function Categorias({
    resumen,
    ir,
    editando,
    onEditar,
}: {
    resumen: Resumen;
    ir: (desde: string, hasta: string) => void;
    editando: Categoria | null | undefined;
    onEditar: (c: Categoria | null | undefined) => void;
}) {
    const puede = usePermisos();
    const abierto = editando !== undefined;
    const [eliminando, setEliminando] = useState<Categoria | null>(null);
    const form = useForm({ nombre: '', color: '#2563eb', activo: true });
    const desde = resumen.desde.slice(0, 10);
    const hasta = resumen.hasta.slice(0, 10);
    const total = resumen.categorias.reduce((t, c) => t + c.reservas, 0) + resumen.sin_categoria.reservas;
    const personas = resumen.categorias.reduce((t, c) => t + c.personas, 0) + resumen.sin_categoria.personas;

    useEffect(() => {
        if (editando === undefined) return;
        form.clearErrors();
        form.setData(
            editando
                ? { nombre: editando.nombre, color: editando.color ?? GRIS, activo: editando.activo }
                : { nombre: '', color: '#2563eb', activo: true },
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [editando]);

    const cerrarModal = () => onEditar(undefined);

    function guardar(e: FormEvent) {
        e.preventDefault();
        const cerrar = { preserveScroll: true, onSuccess: cerrarModal };
        if (editando) form.put(`/reserva-categorias/${editando.id}`, cerrar);
        else form.post('/reserva-categorias', cerrar);
    }

    const cifras = {
        tarjetas: [
            { label: 'Reservas del periodo', valor: total, icono: CalendarDays, tono: 'modulo', todas: true },
            { label: 'Personas', valor: personas, icono: Users, tono: 'neutro' },
        ],
        reparto: {
            titulo: 'Por categoría',
            formato: String,
            partes: [
                ...resumen.categorias.map((c) => ({ nombre: c.nombre, valor: c.reservas, color: c.color || GRIS })),
                { nombre: 'Sin categoría', valor: resumen.sin_categoria.reservas, color: '#cbd5e1' },
            ],
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Categoría',
            render: (c: ConCifras) => (
                <span className="inline-flex items-center gap-2 font-medium text-warm-900">
                    <Tags className="h-4 w-4 shrink-0 text-primary-600" />
                    <Punto color={c.color} />
                    {c.nombre}
                </span>
            ),
        },
        { key: 'reservas', label: 'Reservas', align: 'right' },
        { key: 'personas', label: 'Personas', align: 'right' },
        {
            key: 'activo',
            label: 'Estado',
            render: (c: ConCifras) => (
                <Badge variant={c.activo ? 'green' : 'gray'}>{c.activo ? 'Activa' : 'Inactiva'}</Badge>
            ),
        },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            actions: (c: ConCifras) => (
                <>
                    {puede('reservacategoria.edit') && (
                        <button
                            title="Editar"
                            aria-label="Editar"
                            onClick={() => onEditar(c)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('reservacategoria.delete') && (
                        <button
                            title="Eliminar"
                            aria-label="Eliminar"
                            onClick={() => setEliminando(c)}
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
        <>
            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={resumen.categorias}
                    searchPlaceholder="Buscar categoría..."
                    emptyMessage="No hay categorías"
                    filtrosExtraActivos={1}
                    filtrosExtra={
                        <div className="grid grid-cols-2 gap-2">
                            <Input
                                label="Desde"
                                type="date"
                                value={desde}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    e.target.value && ir(e.target.value, hasta)
                                }
                            />
                            <Input
                                label="Hasta"
                                type="date"
                                value={hasta}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    e.target.value && ir(desde, e.target.value)
                                }
                            />
                        </div>
                    }
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={cerrarModal}
                title={editando ? 'Editar categoría' : 'Nueva categoría'}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={cerrarModal}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-categoria" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-categoria" onSubmit={guardar} className="space-y-3">
                    <Input
                        label="Nombre"
                        autoFocus
                        placeholder="Cumpleaños, corporativo…"
                        value={form.data.nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                        error={form.errors.nombre}
                    />
                    <Input
                        label="Color"
                        type="color"
                        value={form.data.color}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('color', e.target.value)}
                        error={form.errors.color}
                    />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={form.data.activo}
                            onChange={(e) => form.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
                        />
                        Activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar categoría"
                size="sm"
                mensaje={`¿Eliminar "${eliminando?.nombre}"? Sus reservas quedan sin categoría.`}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/reserva-categorias/${eliminando.id}`, {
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
        </>
    );
}

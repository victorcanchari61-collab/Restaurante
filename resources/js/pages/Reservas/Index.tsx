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
    Edit,
    Trash2,
    UserX,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado = 'pendiente' | 'confirmada' | 'sentada' | 'cancelada' | 'no_vino';

interface Reserva {
    id: number;
    mesa_id: number | null;
    nombre: string;
    telefono: string | null;
    personas: number;
    fecha: string;
    hora: string;
    estado: Estado;
    nota: string | null;
    mesa?: { numero: string } | null;
}

interface Mesa {
    id: number;
    numero: string;
    capacidad: number;
    area?: { nombre: string };
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    reservas: Reserva[];
    mesas: Mesa[];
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
const activa = (r: Reserva) => r.estado === 'pendiente' || r.estado === 'confirmada';
const DIAS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado'];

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

export default function ReservasIndex({ sucursal, sucursales, reservas, mesas, fecha, hoy, por_dia }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Reserva | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [eliminando, setEliminando] = useState<Reserva | null>(null);
    const vacio = {
        mesa_id: '' as number | '',
        nombre: '',
        telefono: '',
        personas: '2',
        fecha,
        hora: '20:00',
        nota: '',
    };
    const form = useForm(vacio);
    const base = `/sucursales/${sucursal.id}/reservas`;

    function ir(f: string) {
        router.get(base, { fecha: f }, { preserveScroll: true });
    }

    function abrir(r: Reserva | null) {
        setEditando(r);
        form.clearErrors();
        form.setData(
            r
                ? {
                      mesa_id: r.mesa_id ?? '',
                      nombre: r.nombre,
                      telefono: r.telefono ?? '',
                      personas: String(r.personas),
                      fecha: r.fecha.slice(0, 10),
                      hora: r.hora,
                      nota: r.nota ?? '',
                  }
                : vacio,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            mesa_id: d.mesa_id || null,
            personas: Number(d.personas),
            telefono: d.telefono || null,
            nota: d.nota || null,
        }));
        const cerrar = { preserveScroll: true, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/reservas/${editando.id}`, cerrar);
        else form.post(base, cerrar);
    }

    function cambiar(r: Reserva, estado: Estado) {
        router.put(`/reservas/${r.id}/estado`, { estado }, { preserveScroll: true });
    }

    const total = reservas.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (r: Reserva) => boolean) => {
        const n = reservas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const personas = reservas.filter((r) => r.estado !== 'cancelada').reduce((t, r) => t + r.personas, 0);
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
        { key: 'hora', label: 'Hora', render: (r: Reserva) => <span className="font-semibold">{r.hora}</span> },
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
            key: 'mesa',
            label: 'Mesa',
            getSearchValue: (r: Reserva) => r.mesa?.numero ?? '',
            render: (r: Reserva) =>
                r.mesa ? `Mesa ${r.mesa.numero}` : <span className="text-warm-400">Sin asignar</span>,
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
                    {puede('reserva.delete') && (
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

    return (
        <AppLayout title="Reservas">
            <Head title="Reservas" />
            <PageHeader
                title={`Reservas · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/reservas`, { fecha })
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('reserva.create') && (
                            <CreateButton onClick={() => abrir(null)}>Nueva reserva</CreateButton>
                        )}
                    </div>
                }
            />

            <div className="mb-4 flex flex-wrap items-center gap-2">
                <Button variant="secondary" aria-label="Día anterior" onClick={() => ir(mover(fecha, -1))}>
                    <ChevronLeft className="h-4 w-4" />
                </Button>
                <div className="w-44">
                    <Input
                        type="date"
                        aria-label="Fecha"
                        value={fecha.slice(0, 10)}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => e.target.value && ir(e.target.value)}
                    />
                </div>
                <Button variant="secondary" aria-label="Día siguiente" onClick={() => ir(mover(fecha, 1))}>
                    <ChevronRight className="h-4 w-4" />
                </Button>
                <span className="text-sm font-semibold text-warm-800 capitalize">
                    {nombreDia(fecha.slice(0, 10), hoy)}
                </span>
                {fecha.slice(0, 10) !== hoy && (
                    <Button variant="secondary" onClick={() => ir(hoy)}>
                        Ir a hoy
                    </Button>
                )}
            </div>

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={reservas}
                    searchPlaceholder="Buscar por nombre, teléfono o mesa..."
                />
            </ConResumen>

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
                    <Input
                        label="Fecha"
                        type="date"
                        min={hoy}
                        value={form.data.fecha}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('fecha', e.target.value)}
                        error={form.errors.fecha}
                    />
                    <Input
                        label="Hora"
                        type="time"
                        value={form.data.hora}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('hora', e.target.value)}
                        error={form.errors.hora}
                    />
                    <div className="col-span-2">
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
                    </div>
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            placeholder="Cumpleaños, silla para bebé…"
                            value={form.data.nota}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nota', e.target.value)}
                            error={form.errors.nota}
                        />
                    </div>
                </form>
            </Modal>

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

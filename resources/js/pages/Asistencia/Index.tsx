import { Head, router, useForm } from '@inertiajs/react';
import { AlarmClock, ChevronLeft, ChevronRight, Clock, LogIn, LogOut, Pencil, UserX, Users } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { CARGOS, horas } from '@/lib/personal';
import { usePermisos } from '@/lib/permisos';

interface Empleado {
    id: number;
    nombre: string;
    cargo: string;
    activo: boolean;
}

interface Marca {
    id: number;
    empleado_id: number;
    entrada: string;
    salida: string | null;
}

interface Puntualidad {
    empleado_id: number;
    turno: { nombre: string; inicio: string; fin: string; tolerancia: number } | null;
    estado: 'puntual' | 'tardanza' | 'falta' | 'pendiente' | 'descanso' | 'sin_turno';
    minutos_tarde: number;
}

interface Fila extends Empleado {
    marca?: Marca;
    puntualidad?: Puntualidad;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    asistencias: Marca[];
    empleados: Empleado[];
    puntualidad: Puntualidad[];
    fecha: string;
    hoy: string;
}

function mover(fecha: string, dias: number) {
    const d = new Date(`${fecha}T12:00:00`);
    d.setDate(d.getDate() + dias);
    return d.toISOString().slice(0, 10);
}

const PUNTUALIDAD: Record<
    Puntualidad['estado'],
    { label: string; variant: 'green' | 'amber' | 'red' | 'gray' | 'blue' }
> = {
    puntual: { label: 'Puntual', variant: 'green' },
    tardanza: { label: 'Tardanza', variant: 'amber' },
    falta: { label: 'Falta', variant: 'red' },
    pendiente: { label: 'Por llegar', variant: 'blue' },
    descanso: { label: 'Descanso', variant: 'gray' },
    sin_turno: { label: 'Sin turno', variant: 'gray' },
};

export default function AsistenciaIndex({
    sucursal,
    sucursales,
    asistencias,
    empleados,
    puntualidad,
    fecha,
    hoy,
}: Props) {
    const puede = usePermisos();
    const [corrigiendo, setCorrigiendo] = useState<Fila | null>(null);
    const correccion = useForm({ entrada: '', salida: '' });
    const dia = fecha.slice(0, 10);
    const esHoy = dia === hoy;
    const base = `/sucursales/${sucursal.id}/asistencia`;

    const filas: Fila[] = empleados
        .map((e) => ({
            ...e,
            marca: asistencias.find((a) => a.empleado_id === e.id),
            puntualidad: puntualidad.find((p) => p.empleado_id === e.id),
        }))
        .filter((f) => f.activo || f.marca);

    function irA(dia?: string) {
        router.get(base, dia ? { fecha: dia } : {}, { preserveState: true, preserveScroll: true });
    }

    function marcar(f: Fila) {
        router.post(base, { empleado_id: f.id }, { preserveScroll: true });
    }

    function corregir(ev: FormEvent) {
        ev.preventDefault();
        if (!corrigiendo?.marca) return;
        correccion.transform((d) => ({ ...d, salida: d.salida || null }));
        correccion.put(`/asistencias/${corrigiendo.marca.id}`, {
            preserveScroll: true,
            onSuccess: () => setCorrigiendo(null),
        });
    }

    const total = filas.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (f: Fila) => boolean) => {
        const n = filas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Personal', valor: total, icono: Users, tono: 'modulo', todas: true },
            tarjeta('Marcaron entrada', LogIn, 'verde', (f) => Boolean(f.marca)),
            tarjeta(esHoy ? 'Trabajando ahora' : 'Sin salida', Clock, 'ambar', (f) =>
                Boolean(f.marca && !f.marca.salida),
            ),
            tarjeta('Ya salieron', LogOut, 'neutro', (f) => Boolean(f.marca?.salida)),
            tarjeta('Tardanzas', AlarmClock, 'ambar', (f) => f.puntualidad?.estado === 'tardanza'),
            tarjeta('Faltas', UserX, 'rojo', (f) => f.puntualidad?.estado === 'falta'),
            tarjeta('Sin marcar', UserX, 'neutro', (f) => !f.marca),
        ],
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Empleado',
            render: (f: Fila) => <span className="font-medium text-warm-900">{f.nombre}</span>,
        },
        {
            key: 'cargo',
            label: 'Cargo',
            getSearchValue: (f: Fila) => CARGOS[f.cargo] ?? f.cargo,
            render: (f: Fila) => CARGOS[f.cargo] ?? f.cargo,
        },
        {
            key: 'turno',
            label: 'Turno',
            getSearchValue: (f: Fila) => f.puntualidad?.turno?.nombre ?? '',
            render: (f: Fila) =>
                f.puntualidad?.turno ? (
                    <span className="whitespace-nowrap">
                        {f.puntualidad.turno.nombre}{' '}
                        <span className="text-xs text-warm-500">
                            {f.puntualidad.turno.inicio}–{f.puntualidad.turno.fin}
                        </span>
                    </span>
                ) : (
                    '—'
                ),
        },
        { key: 'entrada', label: 'Entrada', render: (f: Fila) => f.marca?.entrada ?? '—' },
        { key: 'salida', label: 'Salida', render: (f: Fila) => f.marca?.salida ?? '—' },
        {
            key: 'horas',
            label: 'Horas',
            render: (f: Fila) => (f.marca && horas(f.marca.entrada, f.marca.salida)) ?? '—',
        },
        {
            key: 'estado',
            label: 'Estado',
            render: (f: Fila) =>
                !f.marca ? (
                    <Badge variant="gray">Sin marcar</Badge>
                ) : f.marca.salida ? (
                    <Badge variant="blue">Salió</Badge>
                ) : (
                    <Badge variant="green">{esHoy ? 'Trabajando' : 'Sin salida'}</Badge>
                ),
        },
        {
            key: 'puntualidad',
            label: 'Puntualidad',
            getSearchValue: (f: Fila) => (f.puntualidad ? PUNTUALIDAD[f.puntualidad.estado].label : ''),
            render: (f: Fila) => {
                const p = f.puntualidad;
                if (!p) return '—';
                const { label, variant } = PUNTUALIDAD[p.estado];
                return (
                    <Badge variant={variant}>
                        {label}
                        {p.estado === 'tardanza' && ` · ${p.minutos_tarde} min`}
                    </Badge>
                );
            },
        },
        {
            type: 'actions',
            width: '96px',
            key: 'actions',
            label: 'Acciones',
            actions: (f: Fila) =>
                puede('asistencia.marcar') && (
                    <>
                        {esHoy && !f.marca?.salida && (
                            <button
                                title={f.marca ? 'Marcar salida' : 'Marcar entrada'}
                                aria-label={f.marca ? 'Marcar salida' : 'Marcar entrada'}
                                onClick={() => marcar(f)}
                                className={claseAccion('confirmar')}
                            >
                                {f.marca ? <LogOut className="h-4 w-4" /> : <LogIn className="h-4 w-4" />}
                            </button>
                        )}
                        {f.marca && (
                            <button
                                title="Corregir horas"
                                aria-label="Corregir horas"
                                onClick={() => {
                                    correccion.clearErrors();
                                    correccion.setData({ entrada: f.marca!.entrada, salida: f.marca!.salida ?? '' });
                                    setCorrigiendo(f);
                                }}
                                className={claseAccion('editar')}
                            >
                                <Pencil className="h-4 w-4" />
                            </button>
                        )}
                    </>
                ),
        },
    ];

    return (
        <AppLayout title="Asistencia">
            <Head title="Asistencia" />
            <PageHeader
                title={`Asistencia · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/asistencia`, { fecha: dia })}
                        />
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={filas}
                    searchPlaceholder="Buscar empleado..."
                    filtrosExtraActivos={esHoy ? 0 : 1}
                    onRestablecerFiltrosExtra={() => !esHoy && irA()}
                    filtrosExtra={
                        <div className="flex items-end gap-2">
                            <Button variant="secondary" aria-label="Día anterior" onClick={() => irA(mover(dia, -1))}>
                                <ChevronLeft className="h-4 w-4" />
                            </Button>
                            <div className="flex-1">
                                <Input
                                    label="Fecha"
                                    type="date"
                                    max={hoy}
                                    value={dia}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        e.target.value && irA(e.target.value)
                                    }
                                />
                            </div>
                            <Button
                                variant="secondary"
                                aria-label="Día siguiente"
                                disabled={esHoy}
                                onClick={() => irA(mover(dia, 1))}
                            >
                                <ChevronRight className="h-4 w-4" />
                            </Button>
                            <Button variant="secondary" disabled={esHoy} onClick={() => irA()}>
                                Hoy
                            </Button>
                        </div>
                    }
                />
            </ConResumen>

            <Modal
                open={corrigiendo !== null}
                onClose={() => setCorrigiendo(null)}
                title={`Corregir horas · ${corrigiendo?.nombre ?? ''}`}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setCorrigiendo(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-correccion" loading={correccion.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-correccion" onSubmit={corregir} className="grid grid-cols-2 gap-3">
                    <Input
                        label="Entrada"
                        type="time"
                        value={correccion.data.entrada}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => correccion.setData('entrada', e.target.value)}
                        error={correccion.errors.entrada}
                    />
                    <Input
                        label="Salida"
                        type="time"
                        opcional
                        value={correccion.data.salida}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => correccion.setData('salida', e.target.value)}
                        error={correccion.errors.salida}
                    />
                </form>
            </Modal>
        </AppLayout>
    );
}

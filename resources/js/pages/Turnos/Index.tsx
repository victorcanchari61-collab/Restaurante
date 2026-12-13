import { Head, router, useForm } from '@inertiajs/react';
import {
    AlertTriangle,
    CalendarCheck,
    CalendarRange,
    ChevronLeft,
    ChevronRight,
    Clock,
    Copy,
    Edit,
    Eraser,
    Moon,
    Plus,
    Save,
    Trash2,
    UserRound,
    Users,
    X,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, Select, Tabs } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { CARGOS } from '@/lib/personal';
import { usePermisos } from '@/lib/permisos';

interface Cobertura {
    cargo: string;
    dia: number;
    minimo: number;
}

interface Turno {
    id: number;
    nombre: string;
    inicio: string;
    fin: string;
    tolerancia: number;
    activo: boolean;
    coberturas?: Cobertura[];
}

interface Asignacion {
    empleado_id: number;
    fecha: string;
    turno_id: number | null;
}

interface Faltante {
    fecha: string;
    turno_id: number;
    turno: string;
    cargo: string;
    minimo: number;
    asignados: number;
}

interface Empleado {
    id: number;
    nombre: string;
    cargo: string;
    activo: boolean;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    semana: { desde: string; hasta: string; asignaciones: Asignacion[]; faltantes: Faltante[] };
    turnos: Turno[];
    empleados: Empleado[];
    cargos: string[];
    hoy: string;
}

/** Lo que tiene una celda: un turno, descanso o nada. */
type Valor = number | 'descanso' | null;
type Pincel = number | 'descanso' | 'vaciar';

const DIAS = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];
const DIAS_LARGOS = ['Todos los días', 'Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado', 'Domingo'];
const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#7c3aed', '#eda100', '#db2777', '#0891b2', '#64748b'];
const opciones = { preserveScroll: true };

function mover(fecha: string, dias: number) {
    const d = new Date(`${fecha}T12:00:00`);
    d.setDate(d.getDate() + dias);
    return d.toISOString().slice(0, 10);
}

const corta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}`;
const clave = (empleado: number, fecha: string) => `${empleado}|${fecha}`;
const plural = (n: number, cargo: string) => {
    const nombre = (CARGOS[cargo] ?? cargo).toLowerCase();
    return n === 1 ? nombre : `${nombre}${/[aeiou]$/.test(nombre) ? 's' : 'es'}`;
};

/** Lo que el turno necesita ese día (1 lunes … 7 domingo): lo del día manda sobre lo de todos los días. */
function requeridos(coberturas: Cobertura[], dia: number) {
    const r: Record<string, number> = {};
    coberturas.filter((c) => c.dia === 0).forEach((c) => (r[c.cargo] = c.minimo));
    coberturas.filter((c) => c.dia === dia).forEach((c) => (r[c.cargo] = c.minimo));
    return r;
}

const turnoVacio = { nombre: '', inicio: '07:00', fin: '15:00', tolerancia: '10', activo: true };

export default function TurnosIndex({ sucursal, sucursales, semana, turnos, empleados, cargos, hoy }: Props) {
    const puede = usePermisos();
    const [tab, setTab] = useState('horario');
    const activos = turnos.filter((t) => t.activo);
    const [pincel, setPincel] = useState<Pincel>(activos[0]?.id ?? 'descanso');
    const [pendientes, setPendientes] = useState<{ semana: string; celdas: Record<string, Valor> }>({
        semana: semana.desde,
        celdas: {},
    });
    const [guardando, setGuardando] = useState(false);
    const [editando, setEditando] = useState<Turno | null>(null);
    const [turnoAbierto, setTurnoAbierto] = useState(false);
    const [cubriendo, setCubriendo] = useState<Turno | null>(null);
    const [eliminando, setEliminando] = useState<Turno | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const [errorCopia, setErrorCopia] = useState<string | null>(null);
    const turnoForm = useForm(turnoVacio);
    const cobertura = useForm({ coberturas: [] as { cargo: string; dia: string; minimo: string }[] });

    const base = `/sucursales/${sucursal.id}`;
    const puedeAsignar = puede('turno.asignar');
    const dias = DIAS.map((_, i) => mover(semana.desde, i));
    const esEstaSemana = dias.includes(hoy);
    const cambios = pendientes.semana === semana.desde ? pendientes.celdas : {};
    const nCambios = Object.keys(cambios).length;

    const color = new Map(turnos.map((t, i) => [t.id, COLORES[i % COLORES.length]]));
    const porId = new Map(turnos.map((t) => [t.id, t]));
    const guardadas = new Map<string, Valor>(
        semana.asignaciones.map((a) => [clave(a.empleado_id, a.fecha), a.turno_id ?? 'descanso']),
    );
    const valor = (empleado: number, fecha: string): Valor => {
        const k = clave(empleado, fecha);
        return k in cambios ? cambios[k] : (guardadas.get(k) ?? null);
    };

    const filas = empleados.filter((e) => e.activo || dias.some((d) => guardadas.has(clave(e.id, d))));

    const faltantes: Faltante[] = dias.flatMap((fecha, i) =>
        activos.flatMap((t) => {
            const req = requeridos(t.coberturas ?? [], i + 1);
            return cargos
                .filter((cargo) => (req[cargo] ?? 0) > 0)
                .map((cargo) => ({
                    fecha,
                    turno_id: t.id,
                    turno: t.nombre,
                    cargo,
                    minimo: req[cargo],
                    asignados: filas.filter((e) => e.cargo === cargo && valor(e.id, fecha) === t.id).length,
                }))
                .filter((f) => f.asignados < f.minimo);
        }),
    );

    function irA(fecha?: string) {
        router.get(`${base}/turnos`, fecha ? { semana: fecha } : {}, { preserveState: true, preserveScroll: true });
    }

    function pintar(empleado: Empleado, fecha: string) {
        if (!puedeAsignar) return;
        const actual = valor(empleado.id, fecha);
        const nuevo: Valor = pincel === 'vaciar' || actual === pincel ? null : pincel;
        const k = clave(empleado.id, fecha);
        const celdas = { ...cambios };
        if (nuevo === (guardadas.get(k) ?? null)) delete celdas[k];
        else celdas[k] = nuevo;
        setPendientes({ semana: semana.desde, celdas });
    }

    function guardar() {
        const asignaciones = Object.entries(cambios).map(([k, v]) => {
            const [empleado, fecha] = k.split('|');
            return {
                empleado_id: Number(empleado),
                fecha,
                turno_id: typeof v === 'number' ? v : null,
                descanso: v === 'descanso',
            };
        });
        router.put(
            `${base}/turno-asignaciones`,
            { asignaciones },
            {
                ...opciones,
                onStart: () => setGuardando(true),
                onFinish: () => setGuardando(false),
                onSuccess: () => setPendientes({ semana: semana.desde, celdas: {} }),
            },
        );
    }

    function copiar() {
        setErrorCopia(null);
        router.post(
            `${base}/turno-copias`,
            { semana: semana.desde },
            { ...opciones, onError: (e) => setErrorCopia(e.semana ?? 'No se pudo copiar.') },
        );
    }

    function abrirTurno(t: Turno | null) {
        setEditando(t);
        turnoForm.clearErrors();
        turnoForm.setData(
            t
                ? { nombre: t.nombre, inicio: t.inicio, fin: t.fin, tolerancia: String(t.tolerancia), activo: t.activo }
                : turnoVacio,
        );
        setTurnoAbierto(true);
    }

    function guardarTurno(e: FormEvent) {
        e.preventDefault();
        turnoForm.transform((d) => ({ ...d, tolerancia: Number(d.tolerancia || 0) }));
        const cerrar = { ...opciones, onSuccess: () => setTurnoAbierto(false) };
        if (editando) turnoForm.put(`/turnos/${editando.id}`, cerrar);
        else turnoForm.post(`${base}/turnos`, cerrar);
    }

    function abrirCobertura(t: Turno) {
        cobertura.clearErrors();
        cobertura.setData({
            coberturas: (t.coberturas ?? []).map((c) => ({
                cargo: c.cargo,
                dia: String(c.dia),
                minimo: String(c.minimo),
            })),
        });
        setCubriendo(t);
    }

    const filasCobertura = cobertura.data.coberturas;
    const cambiarCobertura = (i: number, cambio: Partial<(typeof filasCobertura)[number]>) =>
        cobertura.setData(
            'coberturas',
            filasCobertura.map((c, j) => (j === i ? { ...c, ...cambio } : c)),
        );

    function guardarCobertura(e: FormEvent) {
        e.preventDefault();
        if (!cubriendo) return;
        cobertura.transform((d) => ({
            coberturas: d.coberturas.map((c) => ({
                cargo: c.cargo,
                dia: Number(c.dia),
                minimo: Number(c.minimo || 0),
            })),
        }));
        cobertura.put(`/turnos/${cubriendo.id}/coberturas`, { ...opciones, onSuccess: () => setCubriendo(null) });
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/turnos/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.turno ?? 'No se pudo eliminar.'),
        });
    }

    const asignadosDe = (e: Empleado) => dias.filter((d) => valor(e.id, d) !== null).length;
    const total = filas.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (e: Empleado) => boolean) => {
        const n = filas.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Personal', valor: total, icono: Users, tono: 'modulo', todas: true },
            tarjeta('Semana completa', CalendarCheck, 'verde', (e) => asignadosDe(e) === 7),
            tarjeta('Con días sin asignar', CalendarRange, 'ambar', (e) => asignadosDe(e) < 7),
            {
                label: 'Faltas de cobertura',
                valor: faltantes.length,
                icono: AlertTriangle,
                tono: faltantes.length ? 'rojo' : 'neutro',
            },
        ],
    };

    const etiqueta = (v: Valor) => {
        if (v === null) return null;
        if (v === 'descanso') return { texto: 'Descanso', color: '#94a3b8', descanso: true };
        const t = porId.get(v);
        return { texto: t?.nombre ?? '?', color: color.get(v) ?? '#64748b', detalle: t && `${t.inicio}–${t.fin}` };
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Empleado',
            getSearchValue: (e: Empleado) => `${e.nombre} ${CARGOS[e.cargo] ?? e.cargo}`,
            render: (e: Empleado) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <UserRound className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{e.nombre}</p>
                        <p className="text-xs text-warm-500">{CARGOS[e.cargo] ?? e.cargo}</p>
                    </div>
                </div>
            ),
        },
        ...dias.map((fecha, i) => ({
            key: fecha,
            label: `${DIAS[i]} ${corta(fecha)}${faltantes.some((f) => f.fecha === fecha) ? ' · falta gente' : ''}`,
            sortable: false,
            searchable: false,
            width: '120px',
            render: (e: Empleado) => {
                const k = clave(e.id, fecha);
                const et = etiqueta(valor(e.id, fecha));
                return (
                    <button
                        type="button"
                        disabled={!puedeAsignar}
                        onClick={() => pintar(e, fecha)}
                        title={et?.detalle ?? et?.texto ?? 'Sin asignar'}
                        className={cn(
                            'flex h-9 w-full min-w-24 items-center justify-center rounded-lg border px-2 text-xs font-semibold transition',
                            puedeAsignar && 'cursor-pointer hover:brightness-95',
                            k in cambios && 'ring-2 ring-amber-400',
                            fecha === hoy && !et && 'border-primary-300',
                            !et && 'border-dashed border-slate-200 text-slate-300',
                        )}
                        style={
                            et
                                ? { backgroundColor: `${et.color}1f`, borderColor: `${et.color}55`, color: et.color }
                                : {}
                        }
                    >
                        {et ? (
                            <span className="truncate">
                                {et.descanso && <Moon className="mr-1 inline h-3 w-3" />}
                                {et.texto}
                            </span>
                        ) : (
                            '—'
                        )}
                    </button>
                );
            },
        })),
    ];

    const columnasTurnos = [
        {
            key: 'nombre',
            label: 'Turno',
            render: (t: Turno) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Clock className="h-4 w-4 shrink-0" style={{ color: color.get(t.id) }} />
                    <span className="font-medium text-warm-900">{t.nombre}</span>
                </div>
            ),
        },
        {
            key: 'inicio',
            label: 'Horario',
            render: (t: Turno) => (
                <span className="whitespace-nowrap">
                    {t.inicio}–{t.fin}
                    {t.fin < t.inicio && <span className="ml-1 text-xs text-warm-500">(termina al día siguiente)</span>}
                </span>
            ),
        },
        { key: 'tolerancia', label: 'Tolerancia', align: 'right', render: (t: Turno) => `${t.tolerancia} min` },
        {
            key: 'coberturas',
            label: 'Cobertura mínima',
            getSearchValue: (t: Turno) => (t.coberturas ?? []).map((c) => CARGOS[c.cargo] ?? c.cargo).join(' '),
            render: (t: Turno) => {
                const lista = (t.coberturas ?? []).filter((c) => c.minimo > 0);
                if (!lista.length) return <span className="text-warm-400">—</span>;
                return (
                    <div className="flex flex-wrap gap-1">
                        {lista.map((c) => (
                            <Badge key={`${c.cargo}-${c.dia}`} variant="blue">
                                {c.minimo} {plural(c.minimo, c.cargo)}
                                {c.dia > 0 && ` (${DIAS[c.dia - 1]})`}
                            </Badge>
                        ))}
                    </div>
                );
            },
        },
        {
            key: 'activo',
            label: 'Estado',
            render: (t: Turno) =>
                t.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="gray">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '140px',
            key: 'actions',
            label: 'Acciones',
            actions: (t: Turno) => (
                <>
                    {puede('turno.edit') && (
                        <>
                            <button
                                aria-label="Cobertura mínima"
                                title="Cobertura mínima"
                                onClick={() => abrirCobertura(t)}
                                className={claseAccion('ver')}
                            >
                                <Users className="h-4 w-4" />
                            </button>
                            <button
                                aria-label="Editar"
                                title="Editar"
                                onClick={() => abrirTurno(t)}
                                className={claseAccion('editar')}
                            >
                                <Edit className="h-4 w-4" />
                            </button>
                        </>
                    )}
                    {puede('turno.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(t);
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

    const pinceles: { key: Pincel; label: string; color: string; icon?: typeof Moon }[] = [
        ...activos.map((t) => ({ key: t.id as Pincel, label: t.nombre, color: color.get(t.id) ?? '#64748b' })),
        { key: 'descanso', label: 'Descanso', color: '#94a3b8', icon: Moon },
        { key: 'vaciar', label: 'Vaciar', color: '#64748b', icon: Eraser },
    ];

    const agrupados = new Map<string, Faltante[]>();
    faltantes.forEach((f) => {
        const k = `${f.fecha}|${f.turno_id}`;
        agrupados.set(k, [...(agrupados.get(k) ?? []), f]);
    });

    return (
        <AppLayout title="Turnos y horario">
            <Head title="Turnos y horario" />
            <PageHeader
                title={`Turnos · ${sucursal.nombre} · ${corta(semana.desde)} – ${corta(semana.hasta)}`}
                actions={
                    sucursales.length > 1 && (
                        <SucursalDePagina
                            sucursales={sucursales}
                            actual={sucursal.id}
                            onCambiar={(id) => router.get(`/sucursales/${id}/turnos`, { semana: semana.desde })}
                        />
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'horario', label: 'Horario semanal', icon: CalendarRange },
                        { key: 'turnos', label: 'Turnos', icon: Clock, badge: turnos.length || undefined },
                    ]}
                    value={tab}
                    onChange={setTab}
                    extra={
                        tab === 'horario'
                            ? puedeAsignar && (
                                  <>
                                      {nCambios > 0 && (
                                          <Button
                                              variant="secondary"
                                              onClick={() => setPendientes({ semana: semana.desde, celdas: {} })}
                                          >
                                              <X className="h-4 w-4" />
                                              Descartar
                                          </Button>
                                      )}
                                      {nCambios === 0 && (
                                          <Button variant="secondary" onClick={copiar}>
                                              <Copy className="h-4 w-4" />
                                              Copiar semana anterior
                                          </Button>
                                      )}
                                      <Button onClick={guardar} disabled={nCambios === 0} loading={guardando}>
                                          <Save className="h-4 w-4" />
                                          Guardar{nCambios > 0 ? ` (${nCambios})` : ''}
                                      </Button>
                                  </>
                              )
                            : puede('turno.create') && (
                                  <CreateButton onClick={() => abrirTurno(null)}>Nuevo turno</CreateButton>
                              )
                    }
                />
            </div>

            {tab === 'horario' ? (
                <ConResumen key="horario" cifras={cifras}>
                    <div className="mb-3 flex flex-col gap-2">
                        {errorCopia && <Alert variant="error">{errorCopia}</Alert>}
                        {activos.length === 0 && (
                            <Alert variant="info">Primero crea los turnos de la sucursal en la pestaña Turnos.</Alert>
                        )}
                        {puedeAsignar && activos.length > 0 && (
                            <div className="flex flex-wrap items-center gap-1.5" role="radiogroup" aria-label="Pincel">
                                {pinceles.map((p) => {
                                    const Icon = p.icon;
                                    const on = pincel === p.key;
                                    return (
                                        <button
                                            key={p.key}
                                            type="button"
                                            role="radio"
                                            aria-checked={on}
                                            onClick={() => setPincel(p.key)}
                                            className={cn(
                                                'inline-flex cursor-pointer items-center gap-1.5 rounded-lg border px-3 py-1.5 text-sm font-semibold transition',
                                                on ? 'ring-2 ring-offset-1' : 'opacity-80 hover:opacity-100',
                                            )}
                                            style={{
                                                backgroundColor: `${p.color}1f`,
                                                borderColor: `${p.color}55`,
                                                color: p.color,
                                                ...(on ? { ['--tw-ring-color' as string]: p.color } : {}),
                                            }}
                                        >
                                            {Icon && <Icon className="h-3.5 w-3.5" />}
                                            {p.label}
                                        </button>
                                    );
                                })}
                            </div>
                        )}
                        {faltantes.length > 0 && (
                            <Alert variant="warning">
                                <p className="mb-1 flex items-center gap-1.5 font-semibold">
                                    <AlertTriangle className="h-4 w-4" />
                                    Falta gente en {agrupados.size === 1 ? '1 turno' : `${agrupados.size} turnos`}
                                </p>
                                <ul className="grid gap-x-6 gap-y-0.5 sm:grid-cols-2 lg:grid-cols-3">
                                    {[...agrupados.values()].map((lista) => (
                                        <li key={`${lista[0].fecha}-${lista[0].turno_id}`}>
                                            {DIAS[dias.indexOf(lista[0].fecha)]} {corta(lista[0].fecha)} ·{' '}
                                            {lista[0].turno}:{' '}
                                            {lista
                                                .map(
                                                    (f) =>
                                                        `${f.minimo - f.asignados} ${plural(f.minimo - f.asignados, f.cargo)} (${f.asignados}/${f.minimo})`,
                                                )
                                                .join(', ')}
                                        </li>
                                    ))}
                                </ul>
                            </Alert>
                        )}
                    </div>
                    <DataTable
                        columns={columnas}
                        rows={filas}
                        searchPlaceholder="Buscar empleado..."
                        emptyMessage="La sucursal no tiene empleados activos"
                        filtrosExtraActivos={esEstaSemana ? 0 : 1}
                        onRestablecerFiltrosExtra={() => !esEstaSemana && irA()}
                        filtrosExtra={
                            <div className="flex items-end gap-2">
                                <Button
                                    variant="secondary"
                                    aria-label="Semana anterior"
                                    onClick={() => irA(mover(semana.desde, -7))}
                                >
                                    <ChevronLeft className="h-4 w-4" />
                                </Button>
                                <div className="flex-1">
                                    <Input
                                        label="Semana del día"
                                        type="date"
                                        value={semana.desde}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            e.target.value && irA(e.target.value)
                                        }
                                    />
                                </div>
                                <Button
                                    variant="secondary"
                                    aria-label="Semana siguiente"
                                    onClick={() => irA(mover(semana.desde, 7))}
                                >
                                    <ChevronRight className="h-4 w-4" />
                                </Button>
                                <Button variant="secondary" disabled={esEstaSemana} onClick={() => irA()}>
                                    Esta semana
                                </Button>
                            </div>
                        }
                    />
                </ConResumen>
            ) : (
                <DataTable
                    columns={columnasTurnos}
                    rows={turnos}
                    searchPlaceholder="Buscar turno..."
                    emptyMessage="Aún no hay turnos"
                />
            )}

            <Modal
                open={turnoAbierto}
                onClose={() => setTurnoAbierto(false)}
                title={editando ? 'Editar turno' : 'Nuevo turno'}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setTurnoAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-turno" loading={turnoForm.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-turno" onSubmit={guardarTurno} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <Input
                            label="Nombre"
                            placeholder="Mañana, Tarde, Noche…"
                            autoFocus
                            value={turnoForm.data.nombre}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => turnoForm.setData('nombre', e.target.value)}
                            error={turnoForm.errors.nombre}
                        />
                    </div>
                    <Input
                        label="Inicio"
                        type="time"
                        value={turnoForm.data.inicio}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => turnoForm.setData('inicio', e.target.value)}
                        error={turnoForm.errors.inicio}
                    />
                    <Input
                        label="Fin"
                        type="time"
                        value={turnoForm.data.fin}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => turnoForm.setData('fin', e.target.value)}
                        error={turnoForm.errors.fin}
                    />
                    <Input
                        label="Tolerancia (min)"
                        type="number"
                        min="0"
                        max="120"
                        step="1"
                        value={turnoForm.data.tolerancia}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => turnoForm.setData('tolerancia', e.target.value)}
                        error={turnoForm.errors.tolerancia}
                    />
                    <label className="mt-6 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={turnoForm.data.activo}
                            onChange={(e) => turnoForm.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Turno activo
                    </label>
                </form>
            </Modal>

            <Modal
                open={cubriendo !== null}
                onClose={() => setCubriendo(null)}
                title={`Cobertura mínima · ${cubriendo?.nombre ?? ''}`}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setCubriendo(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-cobertura" loading={cobertura.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-cobertura" onSubmit={guardarCobertura} className="flex flex-col gap-3">
                    {filasCobertura.length === 0 && (
                        <p className="text-sm text-warm-500">Sin cobertura mínima: el horario no avisará faltas.</p>
                    )}
                    {filasCobertura.map((c, i) => {
                        const error = (campo: string) =>
                            (cobertura.errors as Record<string, string>)[`coberturas.${i}.${campo}`];
                        return (
                            <div key={i} className="grid grid-cols-[1fr_1fr_6rem_auto] items-end gap-2">
                                <Select
                                    label="Cargo"
                                    icon={null}
                                    value={c.cargo}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        cambiarCobertura(i, { cargo: e.target.value })
                                    }
                                    error={error('cargo')}
                                    options={cargos.map((k) => ({ value: k, label: CARGOS[k] ?? k }))}
                                />
                                <Select
                                    label="Día"
                                    icon={null}
                                    value={c.dia}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        cambiarCobertura(i, { dia: e.target.value })
                                    }
                                    error={error('dia')}
                                    options={DIAS_LARGOS.map((label, value) => ({ value: String(value), label }))}
                                />
                                <Input
                                    label="Mínimo"
                                    type="number"
                                    min="0"
                                    step="1"
                                    value={c.minimo}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                        cambiarCobertura(i, { minimo: e.target.value })
                                    }
                                    error={error('minimo')}
                                />
                                <button
                                    type="button"
                                    aria-label="Quitar"
                                    title="Quitar"
                                    onClick={() =>
                                        cobertura.setData(
                                            'coberturas',
                                            filasCobertura.filter((_, j) => j !== i),
                                        )
                                    }
                                    className={cn(claseAccion('eliminar'), 'mb-1')}
                                >
                                    <Trash2 className="h-4 w-4" />
                                </button>
                            </div>
                        );
                    })}
                    {cobertura.errors.coberturas && (
                        <p className="text-sm text-red-600">{cobertura.errors.coberturas}</p>
                    )}
                    <div>
                        <Button
                            type="button"
                            variant="secondary"
                            onClick={() =>
                                cobertura.setData('coberturas', [
                                    ...filasCobertura,
                                    { cargo: cargos[0] ?? 'mozo', dia: '0', minimo: '1' },
                                ])
                            }
                        >
                            <Plus className="h-4 w-4" />
                            Agregar cargo
                        </Button>
                    </div>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar turno"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar el turno "{eliminando?.nombre}"?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={eliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

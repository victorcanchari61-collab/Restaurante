import { Head, router, useForm } from '@inertiajs/react';
import {
    Ban,
    CalendarClock,
    CalendarDays,
    CalendarX,
    ClipboardCheck,
    Edit,
    Hammer,
    History,
    Receipt,
    ShieldCheck,
    Trash2,
    Wrench,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import type { CuentaPago } from '@/components/FuentePago';
import PagoEnPartes, { pagoParaEnviar, type Parte } from '@/components/PagoEnPartes';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select, Tabs } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { DOCS_COMPRA, soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

type Unidad = 'dias' | 'semanas' | 'meses';
type Tipo = 'preventivo' | 'correctivo';

interface Bien {
    id: number;
    codigo: string;
    nombre: string;
    estado: string;
}

interface Plan {
    id: number;
    activo_id: number;
    tarea: string;
    cada: number;
    unidad: Unidad;
    desde: string;
    ultimo_en: string | null;
    proxima_en: string;
    responsable_id: number | null;
    proveedor_id: number | null;
    costo_estimado: string | null;
    activo: boolean;
    bien?: Bien | null;
    responsable?: { name: string } | null;
    proveedor?: { razon_social: string } | null;
}

interface Registro {
    id: number;
    activo_id: number;
    plan_id: number | null;
    tipo: Tipo;
    fecha: string;
    descripcion: string;
    costo: string;
    tipo_doc: string;
    numero: string | null;
    gasto_id: number | null;
    bien?: Bien | null;
    user?: { name: string } | null;
    proveedor?: { razon_social: string } | null;
    gasto?: { estado: 'registrado' | 'anulado' } | null;
}

interface Filtros {
    desde: string;
    hasta: string;
    activo_id: number | string;
    tipo: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    planes: Plan[];
    mantenimientos: Registro[];
    filtros: Filtros;
    bienes: Bien[];
    usuarios: { id: number; name: string }[];
    proveedores: { id: number; razon_social: string }[];
    caja_abierta: boolean;
    cuentas: CuentaPago[];
    metodos: string[];
    hoy: string;
}

const UNIDADES: Record<Unidad, [string, string]> = {
    dias: ['día', 'días'],
    semanas: ['semana', 'semanas'],
    meses: ['mes', 'meses'],
};

const TIPOS: Record<Tipo, { label: string; variant: 'blue' | 'amber' }> = {
    preventivo: { label: 'Preventivo', variant: 'blue' },
    correctivo: { label: 'Correctivo', variant: 'amber' },
};

const ESTADOS_BIEN: Record<string, string> = { bueno: 'Bueno', regular: 'Regular', malogrado: 'Malogrado' };

const opciones = { preserveScroll: true };
const fechaCorta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
const frecuencia = (p: { cada: number; unidad: Unidad }) =>
    `Cada ${p.cada === 1 ? UNIDADES[p.unidad][0] : `${p.cada} ${UNIDADES[p.unidad][1]}`}`;
const nombreBien = (b?: Bien | null) => (b ? `${b.codigo} · ${b.nombre}` : '—');
const diasEntre = (desde: string, hasta: string) => Math.round((Date.parse(hasta) - Date.parse(desde)) / 86400000);
const iso = (ms: number) => new Date(ms).toISOString().slice(0, 10);

/** La fecha base más la frecuencia; al sumar meses, el 31 pasa al último día del mes. */
function sumar(base: string, cada: number, unidad: Unidad) {
    const [y, m, d] = base.split('-').map(Number);
    if (unidad === 'meses') {
        const total = m - 1 + cada;
        const anio = y + Math.floor(total / 12);
        const mes = total % 12;
        const ultimo = new Date(Date.UTC(anio, mes + 1, 0)).getUTCDate();
        return iso(Date.UTC(anio, mes, Math.min(d, ultimo)));
    }
    return iso(Date.UTC(y, m - 1, d + (unidad === 'semanas' ? 7 : 1) * cada));
}

const planVacio = {
    activo_id: '' as number | '',
    tarea: '',
    cada: '1',
    unidad: 'meses' as Unidad,
    desde: '',
    responsable_id: '' as number | '',
    proveedor_id: '' as number | '',
    costo_estimado: '',
    activo: true,
};

export default function MantenimientoIndex({
    sucursal,
    sucursales,
    planes,
    mantenimientos,
    filtros,
    bienes,
    usuarios,
    proveedores,
    caja_abierta,
    cuentas,
    metodos,
    hoy,
}: Props) {
    const puede = usePermisos();
    const [f, setF] = useState<Filtros>({ ...filtros, activo_id: filtros.activo_id || '' });
    const filtrosPuestos = [f.desde, f.hasta, f.activo_id, f.tipo].filter(Boolean).length;
    const [tab, setTab] = useState(filtrosPuestos > 0 ? 'historial' : 'proximos');
    const [editando, setEditando] = useState<Plan | null>(null);
    const [planAbierto, setPlanAbierto] = useState(false);
    const [registrando, setRegistrando] = useState(false);
    const [eliminando, setEliminando] = useState<Plan | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);

    const plan = useForm({ ...planVacio, desde: hoy });
    const registro = useForm({
        tipo: 'preventivo' as Tipo,
        plan_id: '' as number | '',
        activo_id: '' as number | '',
        fecha: hoy,
        descripcion: '',
        costo: '',
        proveedor_id: '' as number | '',
        tipo_doc: 'ninguno',
        numero: '',
        estado: '',
        gasto: false,
        metodo: 'efectivo',
        desde_caja: false,
        cuenta_id: '' as number | '',
        operacion: '',
        partes: [] as Parte[],
    });

    const vigentes = planes.filter((p) => p.activo);
    const faltan = (p: Plan) => diasEntre(hoy, p.proxima_en);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== ''));
        router.get(`/sucursales/${sucursal.id}/mantenimiento`, query, { preserveState: true, preserveScroll: true });
    }

    function abrirPlan(p: Plan | null) {
        setEditando(p);
        plan.clearErrors();
        plan.setData(
            p
                ? {
                      activo_id: p.activo_id,
                      tarea: p.tarea,
                      cada: String(p.cada),
                      unidad: p.unidad,
                      desde: p.desde,
                      responsable_id: p.responsable_id ?? '',
                      proveedor_id: p.proveedor_id ?? '',
                      costo_estimado: p.costo_estimado ? String(Number(p.costo_estimado)) : '',
                      activo: p.activo,
                  }
                : { ...planVacio, desde: hoy },
        );
        setPlanAbierto(true);
    }

    function guardarPlan(e: FormEvent) {
        e.preventDefault();
        plan.transform((d) => ({
            ...d,
            activo_id: d.activo_id || null,
            cada: Number(d.cada || 0),
            desde: d.desde || null,
            responsable_id: d.responsable_id || null,
            proveedor_id: d.proveedor_id || null,
            costo_estimado: d.costo_estimado || null,
        }));
        const cerrar = { ...opciones, onSuccess: () => setPlanAbierto(false) };
        if (editando) plan.put(`/planes-mantenimiento/${editando.id}`, cerrar);
        else plan.post(`/sucursales/${sucursal.id}/planes-mantenimiento`, cerrar);
    }

    function abrirRegistro(p: Plan | null) {
        registro.reset();
        registro.clearErrors();
        registro.setData((d) => ({
            ...d,
            fecha: hoy,
            tipo: p || vigentes.length > 0 ? 'preventivo' : 'correctivo',
            plan_id: p?.id ?? '',
            costo: p?.costo_estimado ? String(Number(p.costo_estimado)) : '',
            proveedor_id: p?.proveedor_id ?? '',
        }));
        setRegistrando(true);
    }

    function elegirPlan(id: number | '') {
        const p = planes.find((x) => x.id === id);
        registro.setData((d) => ({
            ...d,
            plan_id: id,
            costo: d.costo || (p?.costo_estimado ? String(Number(p.costo_estimado)) : ''),
            proveedor_id: d.proveedor_id || (p?.proveedor_id ?? ''),
        }));
    }

    function registrar(e: FormEvent) {
        e.preventDefault();
        registro.transform((d) => ({
            plan_id: d.tipo === 'preventivo' ? d.plan_id || null : null,
            activo_id: d.tipo === 'correctivo' ? d.activo_id || null : null,
            fecha: d.fecha || null,
            descripcion: d.descripcion,
            costo: d.costo || '0',
            proveedor_id: d.proveedor_id || null,
            tipo_doc: d.tipo_doc,
            numero: d.numero || null,
            estado: d.estado || null,
            gasto: d.gasto,
            ...(d.gasto ? pagoParaEnviar(d, caja_abierta) : {}),
        }));
        registro.post(`/sucursales/${sucursal.id}/mantenimientos`, {
            ...opciones,
            onSuccess: () => setRegistrando(false),
        });
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/planes-mantenimiento/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.plan ?? 'No se pudo eliminar.'),
        });
    }

    const cuando = (p: Plan) => {
        if (!p.activo) return <Badge variant="gray">Inactivo</Badge>;
        const n = faltan(p);
        if (n < 0) return <Badge variant="red">Vencido hace {-n === 1 ? '1 día' : `${-n} días`}</Badge>;
        if (n === 0) return <Badge variant="amber">Hoy</Badge>;
        if (n <= 7) return <Badge variant="blue">Esta semana</Badge>;
        return <span className="text-xs text-warm-500">en {n} días</span>;
    };

    const totalPlanes = planes.length;
    const tarjetaPlan = (label: string, icono: unknown, tono: string, filtro: (p: Plan) => boolean) => {
        const n = planes.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: totalPlanes ? n / totalPlanes : 0 };
    };
    const cifrasPlanes = {
        tarjetas: [
            { label: 'Planes', valor: totalPlanes, icono: CalendarClock, tono: 'modulo', todas: true },
            tarjetaPlan('Vencidos', CalendarX, 'rojo', (p) => p.activo && faltan(p) < 0),
            tarjetaPlan('Hoy', CalendarDays, 'ambar', (p) => p.activo && faltan(p) === 0),
            tarjetaPlan('Esta semana', CalendarClock, 'neutro', (p) => p.activo && faltan(p) > 0 && faltan(p) <= 7),
            tarjetaPlan('Inactivos', Ban, 'neutro', (p) => !p.activo),
        ],
    };

    const totalRegistros = mantenimientos.length;
    const costo = (lista: Registro[]) => lista.reduce((t, m) => t + Number(m.costo), 0);
    const tarjetaRegistro = (label: string, icono: unknown, tono: string, filtro: (m: Registro) => boolean) => {
        const lista = mantenimientos.filter(filtro);
        return {
            label,
            valor: lista.length,
            icono,
            tono,
            filtro,
            parte: totalRegistros ? lista.length / totalRegistros : 0,
        };
    };
    const cifrasHistorial = {
        tarjetas: [
            { label: 'Mantenimientos', valor: totalRegistros, icono: History, tono: 'modulo', todas: true },
            tarjetaRegistro('Preventivos', ShieldCheck, 'verde', (m) => m.tipo === 'preventivo'),
            tarjetaRegistro('Correctivos', Hammer, 'ambar', (m) => m.tipo === 'correctivo'),
            { label: 'Costo', valor: soles(costo(mantenimientos)), icono: Receipt, tono: 'neutro' },
        ],
        reparto: {
            titulo: 'Costo por tipo',
            formato: soles,
            partes: (['preventivo', 'correctivo'] as const).map((t, i) => ({
                nombre: TIPOS[t].label,
                valor: costo(mantenimientos.filter((m) => m.tipo === t)),
                color: ['#2a78d6', '#eda100'][i],
            })),
        },
    };

    const columnasPlanes = [
        {
            key: 'tarea',
            label: 'Tarea',
            getSearchValue: (p: Plan) => `${p.tarea} ${nombreBien(p.bien)}`,
            render: (p: Plan) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <Wrench className="h-4 w-4 shrink-0 text-primary-600" />
                    <div>
                        <p className="font-medium text-warm-900">{p.tarea}</p>
                        <p className="text-xs text-warm-500">{nombreBien(p.bien)}</p>
                    </div>
                </div>
            ),
        },
        {
            key: 'frecuencia',
            label: 'Frecuencia',
            getSortValue: (p: Plan) => p.cada * { dias: 1, semanas: 7, meses: 30 }[p.unidad],
            render: (p: Plan) => <span className="whitespace-nowrap">{frecuencia(p)}</span>,
        },
        {
            key: 'ultimo_en',
            label: 'Última vez',
            render: (p: Plan) => (
                <span className="whitespace-nowrap">{p.ultimo_en ? fechaCorta(p.ultimo_en) : '—'}</span>
            ),
        },
        {
            key: 'proxima_en',
            label: 'Próxima',
            render: (p: Plan) => (
                <span className="inline-flex items-center gap-2 whitespace-nowrap">
                    {fechaCorta(p.proxima_en)}
                    {cuando(p)}
                </span>
            ),
        },
        {
            key: 'responsable',
            label: 'Responsable',
            getSearchValue: (p: Plan) => p.responsable?.name ?? p.proveedor?.razon_social ?? '',
            render: (p: Plan) => (
                <span className="whitespace-nowrap">{p.responsable?.name ?? p.proveedor?.razon_social ?? '—'}</span>
            ),
        },
        {
            key: 'costo_estimado',
            label: 'Costo est.',
            align: 'right',
            getSortValue: (p: Plan) => Number(p.costo_estimado ?? 0),
            render: (p: Plan) => (
                <span className="whitespace-nowrap">{p.costo_estimado ? soles(p.costo_estimado) : '—'}</span>
            ),
        },
        {
            type: 'actions',
            width: '150px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Plan) => (
                <>
                    {p.activo && puede('mantenimiento.registrar') && (
                        <button
                            aria-label="Registrar mantenimiento"
                            title="Registrar mantenimiento"
                            onClick={() => abrirRegistro(p)}
                            className={claseAccion('confirmar')}
                        >
                            <ClipboardCheck className="h-4 w-4" />
                        </button>
                    )}
                    {puede('mantenimiento.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrirPlan(p)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('mantenimiento.delete') && (
                        <button
                            aria-label="Eliminar"
                            title="Eliminar"
                            onClick={() => {
                                setErrorEliminar(null);
                                setEliminando(p);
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

    const columnasHistorial = [
        {
            key: 'fecha',
            label: 'Fecha',
            render: (m: Registro) => <span className="whitespace-nowrap">{fechaCorta(m.fecha)}</span>,
        },
        {
            key: 'descripcion',
            label: 'Mantenimiento',
            getSearchValue: (m: Registro) => `${m.descripcion} ${nombreBien(m.bien)}`,
            render: (m: Registro) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    {m.tipo === 'preventivo' ? (
                        <ShieldCheck className="h-4 w-4 shrink-0 text-primary-600" />
                    ) : (
                        <Hammer className="h-4 w-4 shrink-0 text-primary-600" />
                    )}
                    <div>
                        <p className="font-medium text-warm-900">{m.descripcion}</p>
                        <p className="text-xs text-warm-500">{nombreBien(m.bien)}</p>
                    </div>
                </div>
            ),
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (m: Registro) => TIPOS[m.tipo].label,
            render: (m: Registro) => <Badge variant={TIPOS[m.tipo].variant}>{TIPOS[m.tipo].label}</Badge>,
        },
        {
            key: 'proveedor',
            label: 'Proveedor',
            getSearchValue: (m: Registro) => m.proveedor?.razon_social ?? '',
            render: (m: Registro) => <span className="whitespace-nowrap">{m.proveedor?.razon_social ?? '—'}</span>,
        },
        {
            key: 'comprobante',
            label: 'Comprobante',
            render: (m: Registro) =>
                m.tipo_doc === 'ninguno'
                    ? (m.numero ?? '—')
                    : `${DOCS_COMPRA[m.tipo_doc] ?? m.tipo_doc}${m.numero ? ` ${m.numero}` : ''}`,
        },
        {
            key: 'costo',
            label: 'Costo',
            align: 'right',
            getSortValue: (m: Registro) => Number(m.costo),
            render: (m: Registro) => (
                <span className="inline-flex items-center gap-1.5 font-semibold whitespace-nowrap">
                    {soles(m.costo)}
                    {m.gasto &&
                        (m.gasto.estado === 'anulado' ? (
                            <Badge variant="gray">Gasto anulado</Badge>
                        ) : (
                            <Badge variant="green">Gasto</Badge>
                        ))}
                </span>
            ),
        },
        {
            key: 'user',
            label: 'Registró',
            getSearchValue: (m: Registro) => m.user?.name ?? '',
            render: (m: Registro) => <span className="whitespace-nowrap">{m.user?.name ?? '—'}</span>,
        },
    ];

    const proximaVista =
        plan.data.cada && Number(plan.data.cada) > 0
            ? sumar(editando?.ultimo_en ?? (plan.data.desde || hoy), Number(plan.data.cada), plan.data.unidad)
            : null;
    const planElegido = planes.find((p) => p.id === registro.data.plan_id);
    const opcionesProveedor = proveedores.map((p) => ({ value: p.id, label: p.razon_social }));
    const opcionesBien = bienes.map((b) => ({ value: b.id, label: nombreBien(b) }));

    return (
        <AppLayout title="Mantenimiento">
            <Head title="Mantenimiento" />
            <PageHeader
                title={`Mantenimiento · ${sucursal.nombre}`}
                actions={
                    sucursales.length > 1 && (
                        <div className="w-48">
                            <Select
                                value={sucursal.id}
                                icon={null}
                                aria-label="Sucursal"
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    router.get(`/sucursales/${e.target.value}/mantenimiento`)
                                }
                                options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                            />
                        </div>
                    )
                }
            />

            <div className="mb-4">
                <Tabs
                    items={[
                        { key: 'proximos', label: 'Próximos', icon: CalendarClock },
                        { key: 'historial', label: 'Historial', icon: History },
                    ]}
                    value={tab}
                    onChange={setTab}
                    extra={
                        <>
                            {puede('mantenimiento.registrar') && bienes.length > 0 && (
                                <Button variant="secondary" onClick={() => abrirRegistro(null)}>
                                    <ClipboardCheck className="h-4 w-4" />
                                    Registrar mantenimiento
                                </Button>
                            )}
                            {tab === 'proximos' && puede('mantenimiento.create') && bienes.length > 0 && (
                                <CreateButton onClick={() => abrirPlan(null)}>Nuevo plan</CreateButton>
                            )}
                        </>
                    }
                />
            </div>

            {tab === 'proximos' ? (
                <ConResumen key="proximos" cifras={cifrasPlanes}>
                    <DataTable
                        columns={columnasPlanes}
                        rows={planes}
                        searchPlaceholder="Buscar por tarea o bien..."
                        emptyMessage={bienes.length === 0 ? 'Primero registra los bienes en Activos fijos' : undefined}
                    />
                </ConResumen>
            ) : (
                <ConResumen key="historial" cifras={cifrasHistorial}>
                    <DataTable
                        columns={columnasHistorial}
                        rows={mantenimientos}
                        searchPlaceholder="Buscar mantenimientos..."
                        filtrosExtraActivos={filtrosPuestos}
                        onRestablecerFiltrosExtra={() => buscar({ desde: '', hasta: '', activo_id: '', tipo: '' })}
                        filtrosExtra={
                            <>
                                <div className="grid grid-cols-2 gap-2">
                                    <Input
                                        label="Desde"
                                        type="date"
                                        value={f.desde}
                                        max={f.hasta || hoy}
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
                                    label="Bien"
                                    value={f.activo_id}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        buscar({ activo_id: e.target.value })
                                    }
                                    options={[{ value: '', label: 'Todos' }, ...opcionesBien]}
                                />
                                <Select
                                    label="Tipo"
                                    value={f.tipo}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ tipo: e.target.value })}
                                    options={[
                                        { value: '', label: 'Todos' },
                                        ...(['preventivo', 'correctivo'] as const).map((t) => ({
                                            value: t,
                                            label: TIPOS[t].label,
                                        })),
                                    ]}
                                />
                            </>
                        }
                    />
                </ConResumen>
            )}

            <Modal
                open={planAbierto}
                onClose={() => setPlanAbierto(false)}
                title={editando ? 'Editar plan' : 'Nuevo plan'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setPlanAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-plan" loading={plan.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-plan" onSubmit={guardarPlan} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        {editando ? (
                            <Input label="Bien" value={nombreBien(editando.bien)} disabled />
                        ) : (
                            <SearchSelect
                                label="Bien"
                                value={plan.data.activo_id}
                                onChange={(id: number) => plan.setData('activo_id', id ? Number(id) : '')}
                                placeholder="Elige el bien"
                                error={plan.errors.activo_id}
                                options={opcionesBien}
                            />
                        )}
                    </div>
                    <div className="col-span-2">
                        <Input
                            label="Tarea"
                            placeholder="Limpieza de campana, cambio de filtro…"
                            value={plan.data.tarea}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => plan.setData('tarea', e.target.value)}
                            error={plan.errors.tarea}
                            autoFocus
                        />
                    </div>
                    <Input
                        label="Cada"
                        type="number"
                        min="1"
                        step="1"
                        value={plan.data.cada}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => plan.setData('cada', e.target.value)}
                        error={plan.errors.cada}
                    />
                    <Select
                        label="Unidad"
                        icon={null}
                        value={plan.data.unidad}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            plan.setData('unidad', e.target.value as Unidad)
                        }
                        error={plan.errors.unidad}
                        options={(Object.keys(UNIDADES) as Unidad[]).map((u) => ({
                            value: u,
                            label: UNIDADES[u][1][0].toUpperCase() + UNIDADES[u][1].slice(1),
                        }))}
                    />
                    <Input
                        label="Desde"
                        type="date"
                        value={plan.data.desde}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => plan.setData('desde', e.target.value)}
                        error={plan.errors.desde}
                    />
                    <Input
                        label="Próxima"
                        value={proximaVista ? fechaCorta(proximaVista) : '—'}
                        disabled
                        aria-readonly
                    />
                    <SearchSelect
                        label="Responsable"
                        value={plan.data.responsable_id}
                        onChange={(id: number) => plan.setData('responsable_id', id ? Number(id) : '')}
                        placeholder="Nadie"
                        error={plan.errors.responsable_id}
                        options={usuarios.map((u) => ({ value: u.id, label: u.name }))}
                    />
                    <SearchSelect
                        label="Proveedor"
                        value={plan.data.proveedor_id}
                        onChange={(id: number) => plan.setData('proveedor_id', id ? Number(id) : '')}
                        placeholder="Ninguno"
                        error={plan.errors.proveedor_id}
                        options={opcionesProveedor}
                    />
                    <Input
                        label="Costo estimado"
                        type="number"
                        min="0"
                        step="0.01"
                        opcional
                        value={plan.data.costo_estimado}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => plan.setData('costo_estimado', e.target.value)}
                        error={plan.errors.costo_estimado}
                    />
                    {editando && (
                        <label className="mt-6 flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={plan.data.activo}
                                onChange={(e) => plan.setData('activo', e.target.checked)}
                                className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                            />
                            Plan activo
                        </label>
                    )}
                </form>
            </Modal>

            <Modal
                open={registrando}
                onClose={() => setRegistrando(false)}
                title="Registrar mantenimiento"
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setRegistrando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-registro" loading={registro.processing}>
                            Registrar
                        </Button>
                    </>
                }
            >
                <form id="form-registro" onSubmit={registrar} className="grid grid-cols-2 gap-3">
                    <Select
                        label="Tipo"
                        icon={null}
                        value={registro.data.tipo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            registro.setData('tipo', e.target.value as Tipo)
                        }
                        options={[
                            { value: 'preventivo', label: 'Preventivo (de un plan)' },
                            { value: 'correctivo', label: 'Correctivo (reparación)' },
                        ]}
                    />
                    <Input
                        label="Fecha"
                        type="date"
                        max={hoy}
                        value={registro.data.fecha}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => registro.setData('fecha', e.target.value)}
                        error={registro.errors.fecha}
                    />
                    <div className="col-span-2">
                        {registro.data.tipo === 'preventivo' ? (
                            <SearchSelect
                                label="Plan"
                                value={registro.data.plan_id}
                                onChange={(id: number) => elegirPlan(id ? Number(id) : '')}
                                placeholder="Elige el plan"
                                error={registro.errors.plan_id}
                                options={vigentes.map((p) => ({
                                    value: p.id,
                                    label: `${p.tarea} · ${nombreBien(p.bien)}`,
                                }))}
                            />
                        ) : (
                            <SearchSelect
                                label="Bien"
                                value={registro.data.activo_id}
                                onChange={(id: number) => registro.setData('activo_id', id ? Number(id) : '')}
                                placeholder="Elige el bien"
                                error={registro.errors.activo_id}
                                options={opcionesBien}
                            />
                        )}
                    </div>
                    <div className="col-span-2">
                        <Input
                            label="Descripción"
                            opcional={registro.data.tipo === 'preventivo'}
                            placeholder={
                                registro.data.tipo === 'preventivo'
                                    ? (planElegido?.tarea ?? '')
                                    : 'Cambio de resistencia, soldadura de la puerta…'
                            }
                            value={registro.data.descripcion}
                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                registro.setData('descripcion', e.target.value)
                            }
                            error={registro.errors.descripcion}
                        />
                    </div>
                    <Input
                        label="Costo"
                        type="number"
                        min="0"
                        step="0.01"
                        value={registro.data.costo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => registro.setData('costo', e.target.value)}
                        error={registro.errors.costo}
                    />
                    <Select
                        label="Estado del bien"
                        icon={null}
                        value={registro.data.estado}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => registro.setData('estado', e.target.value)}
                        error={registro.errors.estado}
                        options={[
                            { value: '', label: 'Sin cambio' },
                            ...Object.entries(ESTADOS_BIEN).map(([value, label]) => ({ value, label })),
                        ]}
                    />
                    <div className="col-span-2">
                        <SearchSelect
                            label="Proveedor"
                            value={registro.data.proveedor_id}
                            onChange={(id: number) => registro.setData('proveedor_id', id ? Number(id) : '')}
                            placeholder="Ninguno"
                            error={registro.errors.proveedor_id}
                            options={opcionesProveedor}
                        />
                    </div>
                    <Select
                        label="Comprobante"
                        icon={null}
                        value={registro.data.tipo_doc}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => registro.setData('tipo_doc', e.target.value)}
                        options={Object.entries(DOCS_COMPRA).map(([value, label]) => ({ value, label }))}
                    />
                    <Input
                        label="Número"
                        opcional
                        value={registro.data.numero}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => registro.setData('numero', e.target.value)}
                        error={registro.errors.numero}
                    />
                    <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={registro.data.gasto}
                            onChange={(e) => registro.setData('gasto', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Registrar el costo como gasto
                    </label>
                    {registro.data.gasto && (
                        <PagoEnPartes
                            datos={registro.data}
                            onCambiar={(c) => registro.setData((d) => ({ ...d, ...c }))}
                            total={Number(registro.data.costo || 0)}
                            metodos={metodos}
                            cajaAbierta={caja_abierta}
                            cuentas={cuentas}
                            errores={registro.errors as Record<string, string>}
                        />
                    )}
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar plan"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.tarea}"? Solo para un plan creado por error.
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

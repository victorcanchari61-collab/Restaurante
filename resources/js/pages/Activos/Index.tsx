import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowRightLeft,
    Ban,
    Boxes,
    CircleAlert,
    CircleCheck,
    Edit,
    History,
    Trash2,
    Banknote,
    Wrench,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado = 'bueno' | 'regular' | 'malogrado' | 'baja';

interface Movimiento {
    id: number;
    tipo: 'alta' | 'cambio' | 'traslado' | 'baja' | 'mantenimiento';
    detalle: string;
    created_at: string;
    user?: { name: string } | null;
}

interface Activo {
    id: number;
    sucursal_id: number;
    area_id: number | null;
    codigo: string;
    nombre: string;
    categoria: string;
    marca: string | null;
    modelo: string | null;
    serie: string | null;
    cantidad: number;
    estado: Estado;
    costo: string | null;
    comprado_en: string | null;
    responsable_id: number | null;
    nota: string | null;
    motivo_baja: string | null;
    area?: { nombre: string } | null;
    responsable?: { name: string } | null;
    movimientos?: Movimiento[] | null;
    planes?: Plan[] | null;
}

interface Plan {
    id: number;
    tarea: string;
    cada: number;
    unidad: 'dias' | 'semanas' | 'meses';
    proxima_en: string;
    activo: boolean;
}

interface Area {
    id: number;
    sucursal_id: number;
    nombre: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    activos: Activo[];
    areas: Area[];
    usuarios: { id: number; name: string }[];
    categorias: string[];
}

const CATEGORIAS: Record<string, string> = {
    mobiliario: 'Mobiliario',
    cocina: 'Equipos de cocina',
    menaje: 'Menaje y utensilios',
    electronica: 'Electrónica',
    decoracion: 'Decoración',
    otro: 'Otros',
};

const ESTADOS: Record<Estado, { label: string; variant: 'green' | 'amber' | 'red' | 'gray' }> = {
    bueno: { label: 'Bueno', variant: 'green' },
    regular: { label: 'Regular', variant: 'amber' },
    malogrado: { label: 'Malogrado', variant: 'red' },
    baja: { label: 'De baja', variant: 'gray' },
};

const MOVIMIENTOS: Record<Movimiento['tipo'], string> = {
    alta: 'Alta',
    cambio: 'Cambio',
    traslado: 'Traslado',
    baja: 'Baja',
    mantenimiento: 'Mantenimiento',
};

const UNIDADES: Record<Plan['unidad'], [string, string]> = {
    dias: ['día', 'días'],
    semanas: ['semana', 'semanas'],
    meses: ['mes', 'meses'],
};
const frecuencia = (p: Plan) => `cada ${p.cada === 1 ? UNIDADES[p.unidad][0] : `${p.cada} ${UNIDADES[p.unidad][1]}`}`;
const fechaCorta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;

const vacio = {
    codigo: '',
    nombre: '',
    categoria: 'mobiliario',
    area_id: '',
    marca: '',
    modelo: '',
    serie: '',
    cantidad: '1',
    estado: 'bueno',
    costo: '',
    comprado_en: '',
    responsable_id: '',
    nota: '',
};

const opciones = { preserveScroll: true };
const soles = (v: number) => `S/ ${v.toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;
const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    });
const valor = (a: Activo) => (a.estado === 'baja' ? 0 : Number(a.costo ?? 0) * a.cantidad);

export default function ActivosIndex({ sucursal, sucursales, activos, areas, usuarios, categorias }: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Activo | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [trasladando, setTrasladando] = useState<Activo | null>(null);
    const [dandoDeBaja, setDandoDeBaja] = useState<Activo | null>(null);
    const [historial, setHistorial] = useState<Activo | null>(null);
    const [eliminando, setEliminando] = useState<Activo | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);

    const form = useForm(vacio);
    const traslado = useForm({ sucursal_id: String(sucursal.id), area_id: '', motivo: '' });
    const baja = useForm({ motivo: '' });

    const areasDeAqui = areas.filter((a) => a.sucursal_id === sucursal.id);
    const vigentes = activos.filter((a) => a.estado !== 'baja');

    function abrir(activo: Activo | null) {
        setEditando(activo);
        form.clearErrors();
        form.setData(
            activo
                ? {
                      codigo: activo.codigo,
                      nombre: activo.nombre,
                      categoria: activo.categoria,
                      area_id: activo.area_id ? String(activo.area_id) : '',
                      marca: activo.marca ?? '',
                      modelo: activo.modelo ?? '',
                      serie: activo.serie ?? '',
                      cantidad: String(activo.cantidad),
                      estado: activo.estado,
                      costo: activo.costo ? String(Number(activo.costo)) : '',
                      comprado_en: activo.comprado_en ?? '',
                      responsable_id: activo.responsable_id ? String(activo.responsable_id) : '',
                      nota: activo.nota ?? '',
                  }
                : vacio,
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            codigo: d.codigo || null,
            area_id: d.area_id ? Number(d.area_id) : null,
            responsable_id: d.responsable_id ? Number(d.responsable_id) : null,
            cantidad: Number(d.cantidad || 0),
            costo: d.costo || null,
            comprado_en: d.comprado_en || null,
            marca: d.marca || null,
            modelo: d.modelo || null,
            serie: d.serie || null,
            nota: d.nota || null,
        }));
        const cerrar = { ...opciones, onSuccess: () => setAbierto(false) };
        if (editando) form.put(`/activos/${editando.id}`, cerrar);
        else form.post(`/sucursales/${sucursal.id}/activos`, cerrar);
    }

    function trasladar(e: FormEvent) {
        e.preventDefault();
        if (!trasladando) return;
        traslado.transform((d) => ({
            sucursal_id: Number(d.sucursal_id),
            area_id: d.area_id ? Number(d.area_id) : null,
            motivo: d.motivo || null,
        }));
        traslado.post(`/activos/${trasladando.id}/traslado`, { ...opciones, onSuccess: () => setTrasladando(null) });
    }

    function darDeBaja(e: FormEvent) {
        e.preventDefault();
        if (!dandoDeBaja) return;
        baja.post(`/activos/${dandoDeBaja.id}/baja`, { ...opciones, onSuccess: () => setDandoDeBaja(null) });
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/activos/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (errores) => setErrorEliminar(errores.activo ?? 'No se pudo eliminar.'),
        });
    }

    const cuantos = (filtro: (a: Activo) => boolean) => activos.filter(filtro).reduce((t, a) => t + a.cantidad, 0);
    const total = cuantos(() => true);
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (a: Activo) => boolean) => {
        const n = cuantos(filtro);
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const porCategoria = new Map<string, number>();
    vigentes.forEach((a) => porCategoria.set(a.categoria, (porCategoria.get(a.categoria) ?? 0) + a.cantidad));
    const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
    const cifras = {
        tarjetas: [
            { label: 'Bienes', valor: total, icono: Boxes, tono: 'modulo', todas: true },
            tarjeta('Buenos', CircleCheck, 'verde', (a) => a.estado === 'bueno'),
            tarjeta('Regulares', CircleAlert, 'ambar', (a) => a.estado === 'regular'),
            tarjeta('Malogrados', Wrench, 'rojo', (a) => a.estado === 'malogrado'),
            tarjeta('De baja', Ban, 'neutro', (a) => a.estado === 'baja'),
            {
                label: 'Valor',
                valor: soles(vigentes.reduce((t, a) => t + valor(a), 0)),
                icono: Banknote,
                tono: 'neutro',
            },
        ],
        reparto: {
            titulo: 'Por categoría',
            formato: String,
            partes: [...porCategoria].map(([c, n], i) => ({
                nombre: CATEGORIAS[c] ?? c,
                valor: n,
                color: colores[i % colores.length],
            })),
        },
    };

    const columnas = [
        {
            key: 'codigo',
            label: 'Código',
            render: (a: Activo) => (
                <span className="font-mono text-xs font-semibold whitespace-nowrap">{a.codigo}</span>
            ),
        },
        {
            key: 'nombre',
            label: 'Bien',
            getSearchValue: (a: Activo) => [a.nombre, a.marca, a.modelo, a.serie].filter(Boolean).join(' '),
            render: (a: Activo) => <span className="font-medium whitespace-nowrap text-warm-900">{a.nombre}</span>,
        },
        {
            key: 'marca',
            label: 'Marca / modelo',
            render: (a: Activo) => (
                <span className="whitespace-nowrap">{[a.marca, a.modelo].filter(Boolean).join(' ') || '—'}</span>
            ),
        },
        {
            key: 'categoria',
            label: 'Categoría',
            getSearchValue: (a: Activo) => CATEGORIAS[a.categoria] ?? a.categoria,
            render: (a: Activo) => <span className="whitespace-nowrap">{CATEGORIAS[a.categoria] ?? a.categoria}</span>,
        },
        {
            key: 'area',
            label: 'Área',
            getSearchValue: (a: Activo) => a.area?.nombre ?? '',
            render: (a: Activo) => <span className="whitespace-nowrap">{a.area?.nombre ?? '—'}</span>,
        },
        { key: 'cantidad', label: 'Cant.', align: 'right', render: (a: Activo) => a.cantidad },
        {
            key: 'estado',
            label: 'Estado',
            getSearchValue: (a: Activo) => ESTADOS[a.estado].label,
            render: (a: Activo) => <Badge variant={ESTADOS[a.estado].variant}>{ESTADOS[a.estado].label}</Badge>,
        },
        {
            key: 'responsable',
            label: 'Responsable',
            getSearchValue: (a: Activo) => a.responsable?.name ?? '',
            render: (a: Activo) => <span className="whitespace-nowrap">{a.responsable?.name ?? '—'}</span>,
        },
        {
            key: 'costo',
            label: 'Valor',
            align: 'right',
            getSortValue: (a: Activo) => valor(a),
            render: (a: Activo) => <span className="whitespace-nowrap">{a.costo ? soles(valor(a)) : '—'}</span>,
        },
        {
            type: 'actions',
            width: '210px',
            key: 'actions',
            label: 'Acciones',
            actions: (a: Activo) => {
                const vigente = a.estado !== 'baja';
                return (
                    <>
                        <button
                            aria-label="Hoja de vida"
                            title="Hoja de vida"
                            onClick={() => setHistorial(a)}
                            className={claseAccion('ver')}
                        >
                            <History className="h-4 w-4" />
                        </button>
                        {vigente && puede('activo.edit') && (
                            <button
                                aria-label="Editar"
                                title="Editar"
                                onClick={() => abrir(a)}
                                className={claseAccion('editar')}
                            >
                                <Edit className="h-4 w-4" />
                            </button>
                        )}
                        {vigente && puede('activo.trasladar') && (
                            <button
                                aria-label="Trasladar"
                                title="Trasladar"
                                onClick={() => {
                                    traslado.clearErrors();
                                    traslado.setData({ sucursal_id: String(a.sucursal_id), area_id: '', motivo: '' });
                                    setTrasladando(a);
                                }}
                                className={claseAccion('enviar')}
                            >
                                <ArrowRightLeft className="h-4 w-4" />
                            </button>
                        )}
                        {vigente && puede('activo.baja') && (
                            <button
                                aria-label="Dar de baja"
                                title="Dar de baja"
                                onClick={() => {
                                    baja.reset();
                                    baja.clearErrors();
                                    setDandoDeBaja(a);
                                }}
                                className={claseAccion('anular')}
                            >
                                <Ban className="h-4 w-4" />
                            </button>
                        )}
                        {puede('activo.delete') && (
                            <button
                                aria-label="Eliminar"
                                title="Eliminar (registrado por error)"
                                onClick={() => {
                                    setErrorEliminar(null);
                                    setEliminando(a);
                                }}
                                className={claseAccion('eliminar')}
                            >
                                <Trash2 className="h-4 w-4" />
                            </button>
                        )}
                    </>
                );
            },
        },
    ];

    const areasDestino = areas.filter((a) => String(a.sucursal_id) === traslado.data.sucursal_id);
    const campo = (k: keyof typeof vacio) => ({
        value: form.data[k],
        onChange: (e: ChangeEvent<HTMLInputElement>) => form.setData(k, e.target.value),
        error: form.errors[k],
    });

    return (
        <AppLayout title="Activos fijos">
            <Head title="Activos fijos" />
            <PageHeader
                title={`Activos fijos · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/activos`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                />
                            </div>
                        )}
                        {puede('activo.create') && <CreateButton onClick={() => abrir(null)}>Nuevo bien</CreateButton>}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={activos}
                    searchPlaceholder="Buscar por código, nombre, marca o serie..."
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? `Editar ${editando.codigo}` : 'Nuevo bien'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-activo" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-activo" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <div className="col-span-2">
                        <Input
                            label="Nombre"
                            placeholder="Televisor 55'', Mesa de 4, Licuadora…"
                            {...campo('nombre')}
                            autoFocus
                        />
                    </div>
                    <Select
                        label="Categoría"
                        icon={null}
                        value={form.data.categoria}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('categoria', e.target.value)}
                        error={form.errors.categoria}
                        options={categorias.map((c) => ({ value: c, label: CATEGORIAS[c] ?? c }))}
                    />
                    <Input label="Código" opcional placeholder="Se genera solo (AF-00001)" {...campo('codigo')} />
                    <Select
                        label="Área"
                        icon={null}
                        opcional
                        value={form.data.area_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('area_id', e.target.value)}
                        error={form.errors.area_id}
                        options={[
                            { value: '', label: 'Sin área' },
                            ...areasDeAqui.map((a) => ({ value: a.id, label: a.nombre })),
                        ]}
                    />
                    <SearchSelect
                        label="Responsable"
                        value={form.data.responsable_id ? Number(form.data.responsable_id) : ''}
                        onChange={(id: number) => form.setData('responsable_id', id ? String(id) : '')}
                        placeholder="Nadie"
                        error={form.errors.responsable_id}
                        options={usuarios.map((u) => ({ value: u.id, label: u.name }))}
                    />
                    <Input label="Marca" opcional {...campo('marca')} />
                    <Input label="Modelo" opcional {...campo('modelo')} />
                    <Input label="N.° de serie" opcional {...campo('serie')} />
                    <Input label="Cantidad" type="number" min="1" step="1" {...campo('cantidad')} />
                    <Select
                        label="Estado"
                        icon={null}
                        value={form.data.estado}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('estado', e.target.value)}
                        error={form.errors.estado}
                        options={(['bueno', 'regular', 'malogrado'] as const).map((e) => ({
                            value: e,
                            label: ESTADOS[e].label,
                        }))}
                    />
                    <Input label="Costo unitario" type="number" min="0" step="0.01" opcional {...campo('costo')} />
                    <Input label="Fecha de compra" type="date" opcional {...campo('comprado_en')} />
                    <div className="col-span-2">
                        <Input
                            label="Nota"
                            opcional
                            placeholder="Garantía hasta…, viene con control…"
                            {...campo('nota')}
                        />
                    </div>
                </form>
            </Modal>

            <Modal
                open={trasladando !== null}
                onClose={() => setTrasladando(null)}
                title={`Trasladar ${trasladando?.codigo ?? ''}`}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setTrasladando(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-traslado" loading={traslado.processing}>
                            Trasladar
                        </Button>
                    </>
                }
            >
                <form id="form-traslado" onSubmit={trasladar} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        {trasladando?.nombre} está en <strong>{sucursal.nombre}</strong>
                        {trasladando?.area && (
                            <>
                                {' '}
                                · <strong>{trasladando.area.nombre}</strong>
                            </>
                        )}
                        .
                    </p>
                    <Select
                        label="Sucursal"
                        icon={null}
                        value={traslado.data.sucursal_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                            traslado.setData((d) => ({ ...d, sucursal_id: e.target.value, area_id: '' }))
                        }
                        error={traslado.errors.sucursal_id}
                        options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                    />
                    <Select
                        label="Área"
                        icon={null}
                        opcional
                        value={traslado.data.area_id}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => traslado.setData('area_id', e.target.value)}
                        error={traslado.errors.area_id}
                        options={[
                            { value: '', label: 'Sin área' },
                            ...areasDestino.map((a) => ({ value: a.id, label: a.nombre })),
                        ]}
                    />
                    <Input
                        label="Motivo"
                        opcional
                        placeholder="Se necesita en la otra sede, reparación…"
                        value={traslado.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => traslado.setData('motivo', e.target.value)}
                        error={traslado.errors.motivo}
                    />
                </form>
            </Modal>

            <Modal
                open={dandoDeBaja !== null}
                onClose={() => setDandoDeBaja(null)}
                title={`Dar de baja ${dandoDeBaja?.codigo ?? ''}`}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setDandoDeBaja(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-baja-activo" loading={baja.processing}>
                            Dar de baja
                        </Button>
                    </>
                }
            >
                <form id="form-baja-activo" onSubmit={darDeBaja} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        {dandoDeBaja?.nombre} deja de contarse, pero su hoja de vida se conserva.
                    </p>
                    <Input
                        label="Motivo"
                        placeholder="Malogrado sin arreglo, robado, vendido…"
                        value={baja.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => baja.setData('motivo', e.target.value)}
                        error={baja.errors.motivo}
                        autoFocus
                    />
                </form>
            </Modal>

            <Modal
                open={historial !== null}
                onClose={() => setHistorial(null)}
                title={`${historial?.codigo ?? ''} · ${historial?.nombre ?? ''}`}
                size="md"
                footer={
                    <>
                        {historial && puede('mantenimiento.list') && (
                            <Button
                                variant="secondary"
                                onClick={() =>
                                    router.get(`/sucursales/${sucursal.id}/mantenimiento`, { activo_id: historial.id })
                                }
                            >
                                <Wrench className="h-4 w-4" />
                                Ver mantenimiento
                            </Button>
                        )}
                        <Button variant="secondary" onClick={() => setHistorial(null)}>
                            Cerrar
                        </Button>
                    </>
                }
            >
                {puede('mantenimiento.list') && (historial?.planes ?? []).some((p) => p.activo) && (
                    <div className="mb-4 rounded-lg border border-slate-200 p-3">
                        <p className="mb-2 text-xs font-semibold text-warm-500 uppercase">Mantenimiento programado</p>
                        <ul className="space-y-1 text-sm">
                            {(historial?.planes ?? [])
                                .filter((p) => p.activo)
                                .map((p) => (
                                    <li key={p.id} className="flex justify-between gap-3">
                                        <span className="text-warm-900">
                                            {p.tarea} <span className="text-warm-500">· {frecuencia(p)}</span>
                                        </span>
                                        <span className="whitespace-nowrap text-warm-600">
                                            Próxima {fechaCorta(p.proxima_en)}
                                        </span>
                                    </li>
                                ))}
                        </ul>
                    </div>
                )}
                <ol className="space-y-3">
                    {[...(historial?.movimientos ?? [])].reverse().map((m) => (
                        <li key={m.id} className="relative border-l-2 border-slate-200 pl-4">
                            <span className="absolute top-1 -left-[5px] h-2 w-2 rounded-full bg-primary-600" />
                            <p className="text-sm">
                                <strong className="text-warm-900">{MOVIMIENTOS[m.tipo]}</strong> · {m.detalle}
                            </p>
                            <p className="text-xs text-warm-500">
                                {fecha(m.created_at)} · {m.user?.name ?? '—'}
                            </p>
                        </li>
                    ))}
                </ol>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar bien"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.nombre}"? Solo para un registro hecho por error.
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

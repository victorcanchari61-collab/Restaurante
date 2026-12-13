import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowDown,
    ArrowUp,
    CircleCheck,
    CircleX,
    Edit,
    ListChecks,
    ListTodo,
    Plus,
    Settings2,
    Trash2,
} from 'lucide-react';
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
import { Badge, Button, ConResumen, DataTable, Input, Modal, PestanasModal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { FRECUENCIAS, TIPOS_CHECKLIST, TIPOS_ITEM, rango, type ItemChecklist } from '@/lib/checklists';
import { usePermisos } from '@/lib/permisos';

interface Checklist {
    id: number;
    nombre: string;
    tipo: string;
    frecuencia: string;
    activo: boolean;
    items?: ItemChecklist[];
    sucursales?: SucursalCatalogo[];
    registros_count?: number;
}

interface Props {
    checklists: Checklist[];
    tipos: string[];
    frecuencias: string[];
    sucursales: SucursalCatalogo[];
    sucursal_activa: number;
    filtros: { sucursal: number };
}

interface ItemForm {
    texto: string;
    tipo: string;
    minimo: string;
    maximo: string;
    unidad: string;
    requerido: boolean;
}

const itemVacio: ItemForm = { texto: '', tipo: 'si_no', minimo: '', maximo: '', unidad: '', requerido: true };
const vacio = {
    nombre: '',
    tipo: 'apertura',
    frecuencia: 'diario',
    activo: true,
    items: [{ ...itemVacio }] as ItemForm[],
    sucursales: [] as number[],
};
const opciones = { preserveScroll: true };
const colores = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed'];

export default function ChecklistsIndex({
    checklists,
    tipos,
    frecuencias,
    sucursales,
    sucursal_activa,
    filtros,
}: Props) {
    const puede = usePermisos();
    const [editando, setEditando] = useState<Checklist | null>(null);
    const [abierto, setAbierto] = useState(false);
    const [pestana, setPestana] = useState('datos');
    const [eliminando, setEliminando] = useState<Checklist | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const form = useForm(vacio);
    const errores = form.errors as Record<string, string>;

    function abrir(c: Checklist | null) {
        setEditando(c);
        setPestana('datos');
        form.clearErrors();
        form.setData(
            c
                ? {
                      nombre: c.nombre,
                      tipo: c.tipo,
                      frecuencia: c.frecuencia,
                      activo: c.activo,
                      items: (c.items ?? []).map((i) => ({
                          texto: i.texto,
                          tipo: i.tipo,
                          minimo: i.minimo === null ? '' : String(Number(i.minimo)),
                          maximo: i.maximo === null ? '' : String(Number(i.maximo)),
                          unidad: i.unidad ?? '',
                          requerido: i.requerido,
                      })),
                      sucursales: sucursalesIniciales(c, sucursal_activa),
                  }
                : { ...vacio, items: [{ ...itemVacio }], sucursales: sucursalesIniciales(null, sucursal_activa) },
        );
        setAbierto(true);
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            items: d.items.map((i) => ({
                texto: i.texto,
                tipo: i.tipo,
                requerido: i.requerido,
                minimo: i.tipo === 'numero' && i.minimo !== '' ? i.minimo : null,
                maximo: i.tipo === 'numero' && i.maximo !== '' ? i.maximo : null,
                unidad: i.tipo === 'numero' && i.unidad ? i.unidad : null,
            })),
        }));
        const cerrar = {
            ...opciones,
            onSuccess: () => setAbierto(false),
            onError: (e: Record<string, string>) => {
                const deItems = Object.keys(e).some((k) => k.startsWith('items'));
                const deDatos = Object.keys(e).some((k) => !k.startsWith('items'));
                if (deItems && !deDatos) setPestana('items');
                if (deDatos) setPestana('datos');
            },
        };
        if (editando) form.put(`/checklists/${editando.id}`, cerrar);
        else form.post('/checklists', cerrar);
    }

    function eliminar() {
        if (!eliminando) return;
        router.delete(`/checklists/${eliminando.id}`, {
            ...opciones,
            onSuccess: () => setEliminando(null),
            onError: (e) => setErrorEliminar(e.checklist ?? 'No se pudo eliminar.'),
        });
    }

    const items = form.data.items;
    const cambiarItem = (i: number, cambio: Partial<ItemForm>) =>
        form.setData(
            'items',
            items.map((it, j) => (j === i ? { ...it, ...cambio } : it)),
        );
    const moverItem = (i: number, paso: number) => {
        const lista = [...items];
        [lista[i], lista[i + paso]] = [lista[i + paso], lista[i]];
        form.setData('items', lista);
    };

    const total = checklists.length;
    const activos = checklists.filter((c) => c.activo).length;
    const porTipo = new Map<string, number>();
    checklists.forEach((c) => porTipo.set(c.tipo, (porTipo.get(c.tipo) ?? 0) + 1));
    const cifras = {
        tarjetas: [
            { label: 'Checklists', valor: total, icono: ListTodo, tono: 'modulo', todas: true },
            {
                label: 'Activos',
                valor: activos,
                icono: CircleCheck,
                tono: 'verde',
                filtro: (c: Checklist) => c.activo,
                parte: total ? activos / total : 0,
            },
            {
                label: 'Inactivos',
                valor: total - activos,
                icono: CircleX,
                tono: 'rojo',
                filtro: (c: Checklist) => !c.activo,
                parte: total ? (total - activos) / total : 0,
            },
        ],
        reparto: {
            titulo: 'Por tipo',
            formato: String,
            partes: [...porTipo].map(([t, n], i) => ({
                nombre: TIPOS_CHECKLIST[t] ?? t,
                valor: n,
                color: colores[i % colores.length],
            })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Checklist',
            render: (c: Checklist) => (
                <div className="inline-flex items-center gap-2 whitespace-nowrap">
                    <ListChecks className="h-4 w-4 shrink-0 text-primary-600" />
                    <span className="font-medium text-warm-900">{c.nombre}</span>
                </div>
            ),
        },
        {
            key: 'tipo',
            label: 'Tipo',
            getSearchValue: (c: Checklist) => TIPOS_CHECKLIST[c.tipo] ?? c.tipo,
            render: (c: Checklist) => TIPOS_CHECKLIST[c.tipo] ?? c.tipo,
        },
        {
            key: 'frecuencia',
            label: 'Frecuencia',
            getSearchValue: (c: Checklist) => FRECUENCIAS[c.frecuencia] ?? c.frecuencia,
            render: (c: Checklist) => FRECUENCIAS[c.frecuencia] ?? c.frecuencia,
        },
        {
            key: 'items',
            label: 'Ítems',
            align: 'right',
            getSortValue: (c: Checklist) => c.items?.length ?? 0,
            render: (c: Checklist) => c.items?.length ?? 0,
        },
        {
            key: 'sucursales',
            label: 'Sucursales',
            getSearchValue: (c: Checklist) => nombresSucursales(c.sucursales),
            render: (c: Checklist) => <SucursalesChips sucursales={c.sucursales} />,
        },
        {
            key: 'registros_count',
            label: 'Llenados',
            align: 'right',
            render: (c: Checklist) => c.registros_count ?? 0,
        },
        {
            key: 'activo',
            label: 'Estado',
            render: (c: Checklist) =>
                c.activo ? <Badge variant="green">Activo</Badge> : <Badge variant="red">Inactivo</Badge>,
        },
        {
            type: 'actions',
            width: '104px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Checklist) => (
                <>
                    {puede('checklist.edit') && (
                        <button
                            aria-label="Editar"
                            title="Editar"
                            onClick={() => abrir(c)}
                            className={claseAccion('editar')}
                        >
                            <Edit className="h-4 w-4" />
                        </button>
                    )}
                    {puede('checklist.delete') && (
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
        <AppLayout title="Plantillas de checklist">
            <Head title="Plantillas de checklist" />
            <PageHeader
                title="Plantillas de checklist"
                actions={
                    puede('checklist.create') && (
                        <CreateButton onClick={() => abrir(null)}>Nuevo checklist</CreateButton>
                    )
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={checklists}
                    searchPlaceholder="Buscar checklist..."
                    filtrosExtraActivos={filtros.sucursal ? 1 : 0}
                    onRestablecerFiltrosExtra={() => filtrarPorSucursal('/checklists', 0)}
                    filtrosExtra={
                        sucursales.length > 1 ? (
                            <FiltroSucursal ruta="/checklists" sucursales={sucursales} valor={filtros.sucursal} />
                        ) : null
                    }
                />
            </ConResumen>

            <Modal
                open={abierto}
                onClose={() => setAbierto(false)}
                title={editando ? 'Editar checklist' : 'Nuevo checklist'}
                size="2xl"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAbierto(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-checklist" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <PestanasModal
                    className="mb-4"
                    items={[
                        { key: 'datos', label: 'Datos', icon: Settings2 },
                        { key: 'items', label: 'Ítems', icon: ListChecks, badge: items.length || undefined },
                    ]}
                    value={pestana}
                    onChange={setPestana}
                />
                <form id="form-checklist" onSubmit={guardar}>
                    <div className={cn('grid grid-cols-2 gap-3', pestana !== 'datos' && 'hidden')}>
                        <div className="col-span-2">
                            <Input
                                label="Nombre"
                                placeholder="Apertura de cocina, Control de temperaturas…"
                                autoFocus
                                value={form.data.nombre}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('nombre', e.target.value)}
                                error={form.errors.nombre}
                            />
                        </div>
                        <Select
                            label="Tipo"
                            icon={null}
                            value={form.data.tipo}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('tipo', e.target.value)}
                            error={form.errors.tipo}
                            options={tipos.map((t) => ({ value: t, label: TIPOS_CHECKLIST[t] ?? t }))}
                        />
                        <Select
                            label="Frecuencia"
                            icon={null}
                            value={form.data.frecuencia}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) => form.setData('frecuencia', e.target.value)}
                            error={form.errors.frecuencia}
                            options={frecuencias.map((f) => ({ value: f, label: FRECUENCIAS[f] ?? f }))}
                        />
                        <div className="col-span-2">
                            <SucursalesCampo
                                sucursales={sucursales}
                                value={form.data.sucursales}
                                onChange={(ids) => form.setData('sucursales', ids)}
                                error={form.errors.sucursales}
                            />
                        </div>
                        <label className="col-span-2 flex items-center gap-2 text-sm text-gray-700">
                            <input
                                type="checkbox"
                                checked={form.data.activo}
                                onChange={(e) => form.setData('activo', e.target.checked)}
                                className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                            />
                            Checklist activo
                        </label>
                    </div>

                    <div className={cn('flex flex-col gap-3', pestana !== 'items' && 'hidden')}>
                        {items.map((it, i) => {
                            const textoRango = rango({
                                minimo: it.minimo || null,
                                maximo: it.maximo || null,
                                unidad: it.unidad || null,
                            });
                            return (
                                <div key={i} className="rounded-xl border border-slate-200 p-3">
                                    <div className="grid grid-cols-[1fr_10rem_auto] items-end gap-2">
                                        <Input
                                            label={`Ítem ${i + 1}`}
                                            placeholder="¿Cámara de frío entre 0 y 5 °C?"
                                            value={it.texto}
                                            onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                cambiarItem(i, { texto: e.target.value })
                                            }
                                            error={errores[`items.${i}.texto`]}
                                        />
                                        <Select
                                            label="Respuesta"
                                            icon={null}
                                            value={it.tipo}
                                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                                cambiarItem(i, { tipo: e.target.value })
                                            }
                                            error={errores[`items.${i}.tipo`]}
                                            options={Object.entries(TIPOS_ITEM).map(([value, label]) => ({
                                                value,
                                                label,
                                            }))}
                                        />
                                        <div className="mb-1 flex gap-1">
                                            <button
                                                type="button"
                                                aria-label="Subir"
                                                title="Subir"
                                                disabled={i === 0}
                                                onClick={() => moverItem(i, -1)}
                                                className={cn(claseAccion('ver'), i === 0 && 'opacity-40')}
                                            >
                                                <ArrowUp className="h-4 w-4" />
                                            </button>
                                            <button
                                                type="button"
                                                aria-label="Bajar"
                                                title="Bajar"
                                                disabled={i === items.length - 1}
                                                onClick={() => moverItem(i, 1)}
                                                className={cn(
                                                    claseAccion('ver'),
                                                    i === items.length - 1 && 'opacity-40',
                                                )}
                                            >
                                                <ArrowDown className="h-4 w-4" />
                                            </button>
                                            <button
                                                type="button"
                                                aria-label="Quitar"
                                                title="Quitar"
                                                onClick={() =>
                                                    form.setData(
                                                        'items',
                                                        items.filter((_, j) => j !== i),
                                                    )
                                                }
                                                className={claseAccion('eliminar')}
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </button>
                                        </div>
                                    </div>
                                    <div className="mt-2 flex flex-wrap items-end gap-3">
                                        {it.tipo === 'numero' && (
                                            <>
                                                <div className="w-28">
                                                    <Input
                                                        label="Mínimo"
                                                        type="number"
                                                        step="0.01"
                                                        opcional
                                                        value={it.minimo}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            cambiarItem(i, { minimo: e.target.value })
                                                        }
                                                        error={errores[`items.${i}.minimo`]}
                                                    />
                                                </div>
                                                <div className="w-28">
                                                    <Input
                                                        label="Máximo"
                                                        type="number"
                                                        step="0.01"
                                                        opcional
                                                        value={it.maximo}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            cambiarItem(i, { maximo: e.target.value })
                                                        }
                                                        error={errores[`items.${i}.maximo`]}
                                                    />
                                                </div>
                                                <div className="w-24">
                                                    <Input
                                                        label="Unidad"
                                                        placeholder="°C"
                                                        opcional
                                                        value={it.unidad}
                                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                                            cambiarItem(i, { unidad: e.target.value })
                                                        }
                                                        error={errores[`items.${i}.unidad`]}
                                                    />
                                                </div>
                                            </>
                                        )}
                                        <label className="mb-2 flex items-center gap-2 text-sm text-gray-700">
                                            <input
                                                type="checkbox"
                                                checked={it.requerido}
                                                onChange={(e) => cambiarItem(i, { requerido: e.target.checked })}
                                                className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                                            />
                                            Obligatorio
                                        </label>
                                        <span className="mb-2 text-xs text-warm-500">
                                            {it.tipo === 'si_no' && 'Cumple si responden Sí.'}
                                            {it.tipo === 'numero' &&
                                                (textoRango ? `Cumple con ${textoRango}.` : 'Sin rango: no se evalúa.')}
                                            {it.tipo === 'texto' && 'No se evalúa.'}
                                        </span>
                                    </div>
                                </div>
                            );
                        })}
                        {errores.items && <p className="text-sm text-red-600">{errores.items}</p>}
                        <div>
                            <Button
                                type="button"
                                variant="secondary"
                                onClick={() => form.setData('items', [...items, { ...itemVacio }])}
                            >
                                <Plus className="h-4 w-4" />
                                Agregar ítem
                            </Button>
                        </div>
                    </div>
                </form>
            </Modal>

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar checklist"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.nombre}"?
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

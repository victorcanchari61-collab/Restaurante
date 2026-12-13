import { Head, router, useForm } from '@inertiajs/react';
import { Lock, Move, Pencil, Plus, QrCode, Trash2, Users } from 'lucide-react';
import { useRef, useState, type ChangeEvent, type FormEvent, type PointerEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import {
    ALTO,
    ANCHO,
    LADO,
    FORMAS,
    LeyendaEstados,
    MesaEnPlano,
    UnionesEnPlano,
    anchoDe,
    estadosMesa,
    type Area,
    type EstadoMesa,
    type Mesa,
} from '@/components/Salon';
import { Button, Input, Modal, SearchSelect, Select } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado = EstadoMesa;

interface Sucursal {
    id: number;
    nombre: string;
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    areas: Area[];
}

const estados = estadosMesa;

const areaVacia = {
    nombre: '',
    orden: 0,
    activo: true,
    privado: false,
    capacidad: '',
    alquiler: '',
    consumo_minimo: '',
    padre_id: '' as number | '',
};
const mesaVacia = { numero: '', capacidad: 4, forma: 'cuadrada' };
const opciones = { preserveScroll: true, preserveState: true };

interface Arrastre {
    id: number;
    inicioX: number;
    inicioY: number;
    x: number;
    y: number;
    movida: boolean;
}

export default function Index({ sucursal, sucursales, areas }: Props) {
    const puede = usePermisos();
    const [areaId, setAreaId] = useState<number | null>(areas[0]?.id ?? null);
    const area = areas.find((a) => a.id === areaId) ?? areas[0] ?? null;
    const mesas = area?.mesas ?? [];

    const [editarPlano, setEditarPlano] = useState(false);
    const [arrastre, setArrastre] = useState<Arrastre | null>(null);
    const plano = useRef<HTMLDivElement>(null);

    const [areaModal, setAreaModal] = useState<{ abierto: boolean; area: Area | null }>({ abierto: false, area: null });
    const [mesaModal, setMesaModal] = useState<{ abierto: boolean; mesa: Mesa | null }>({ abierto: false, mesa: null });
    const [detalle, setDetalle] = useState<Mesa | null>(null);
    const [eliminar, setEliminar] = useState<{ tipo: 'area' | 'mesa'; id: number; nombre: string } | null>(null);

    const areaForm = useForm(areaVacia);
    const mesaForm = useForm(mesaVacia);

    function abrirArea(a: Area | null) {
        areaForm.clearErrors();
        areaForm.setData(
            a
                ? {
                      nombre: a.nombre,
                      orden: a.orden,
                      activo: a.activo,
                      privado: Boolean(a.privado),
                      capacidad: a.capacidad ? String(a.capacidad) : '',
                      alquiler: a.alquiler ?? '',
                      consumo_minimo: a.consumo_minimo ?? '',
                      padre_id: a.padre_id ?? '',
                  }
                : { ...areaVacia, orden: areas.length + 1 },
        );
        setAreaModal({ abierto: true, area: a });
    }

    function guardarArea(e: FormEvent) {
        e.preventDefault();
        const editando = areaModal.area;
        const cerrar = { ...opciones, onSuccess: () => setAreaModal({ abierto: false, area: null }) };
        areaForm.transform((d) => ({
            ...d,
            capacidad: d.privado && d.capacidad ? Number(d.capacidad) : null,
            alquiler: d.privado && d.alquiler ? d.alquiler : null,
            consumo_minimo: d.privado && d.consumo_minimo ? d.consumo_minimo : null,
            padre_id: d.padre_id || null,
        }));
        if (editando) {
            areaForm.put(`/areas/${editando.id}`, cerrar);
            return;
        }
        areaForm.post(`/sucursales/${sucursal.id}/areas`, {
            ...cerrar,
            onSuccess: (page) => {
                const nuevas = (page.props as unknown as Props).areas;
                setAreaId(Math.max(...nuevas.map((a) => a.id)));
                cerrar.onSuccess();
            },
        });
    }

    function abrirMesa(m: Mesa | null) {
        mesaForm.clearErrors();
        mesaForm.setData(
            m
                ? { numero: m.numero, capacidad: m.capacidad, forma: m.forma }
                : { ...mesaVacia, numero: String(mesas.length + 1) },
        );
        setDetalle(null);
        setMesaModal({ abierto: true, mesa: m });
    }

    function guardarMesa(e: FormEvent) {
        e.preventDefault();
        const cerrar = { ...opciones, onSuccess: () => setMesaModal({ abierto: false, mesa: null }) };
        if (mesaModal.mesa) mesaForm.put(`/mesas/${mesaModal.mesa.id}`, cerrar);
        else if (area) mesaForm.post(`/areas/${area.id}/mesas`, cerrar);
    }

    function cambiarEstado(m: Mesa, estado: Estado) {
        router.put(`/mesas/${m.id}/estado`, { estado }, { ...opciones, onSuccess: () => setDetalle(null) });
    }

    function confirmarEliminar() {
        if (!eliminar) return;
        const url = eliminar.tipo === 'area' ? `/areas/${eliminar.id}` : `/mesas/${eliminar.id}`;
        router.delete(url, {
            ...opciones,
            onSuccess: () => {
                if (eliminar.tipo === 'area') setAreaId(null);
                setDetalle(null);
            },
            onFinish: () => setEliminar(null),
        });
    }

    // Unidades del plano por píxel de pantalla: el plano se escala al ancho disponible.
    function escala() {
        return ANCHO / (plano.current?.getBoundingClientRect().width || ANCHO);
    }

    function empezar(e: PointerEvent<HTMLButtonElement>, m: Mesa) {
        if (!editarPlano) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        setArrastre({
            id: m.id,
            inicioX: e.clientX,
            inicioY: e.clientY,
            x: m.posicion_x,
            y: m.posicion_y,
            movida: false,
        });
    }

    function mover(e: PointerEvent<HTMLButtonElement>, m: Mesa) {
        if (!arrastre || arrastre.id !== m.id) return;
        const dx = (e.clientX - arrastre.inicioX) * escala();
        const dy = (e.clientY - arrastre.inicioY) * escala();
        setArrastre({
            ...arrastre,
            x: Math.round(Math.min(Math.max(m.posicion_x + dx, 0), ANCHO - anchoDe(m.forma))),
            y: Math.round(Math.min(Math.max(m.posicion_y + dy, 0), ALTO - LADO)),
            movida: arrastre.movida || Math.abs(dx) + Math.abs(dy) > 4,
        });
    }

    function soltar(m: Mesa) {
        if (!editarPlano) {
            setDetalle(m);
            return;
        }
        if (!arrastre || arrastre.id !== m.id) return;
        if (arrastre.movida) {
            router.put(
                `/mesas/${m.id}/posicion`,
                { posicion_x: arrastre.x, posicion_y: arrastre.y },
                {
                    ...opciones,
                    onFinish: () => setArrastre(null),
                },
            );
        } else {
            setArrastre(null);
            setDetalle(m);
        }
    }

    const asientos = mesas.reduce((total, m) => total + m.capacidad, 0);

    return (
        <AppLayout title="Mesas">
            <Head title="Mesas" />
            <PageHeader
                title={`Mesas · ${sucursal.nombre}`}
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/mesas`)}
                            />
                        )}
                        {puede('cartaqr.list') && (
                            <Button
                                variant="secondary"
                                onClick={() => router.visit(`/sucursales/${sucursal.id}/carta-qr`)}
                            >
                                <QrCode className="h-4 w-4" /> Códigos QR
                            </Button>
                        )}
                        {puede('area.create') && (
                            <Button variant="secondary" onClick={() => abrirArea(null)}>
                                <Plus className="h-4 w-4" /> Área
                            </Button>
                        )}
                        {area && puede('mesa.create') && (
                            <CreateButton onClick={() => abrirMesa(null)}>Nueva mesa</CreateButton>
                        )}
                    </div>
                }
            />

            {areas.length === 0 ? (
                <div className="rounded-xl border border-dashed border-slate-300 bg-white p-10 text-center">
                    <p className="font-medium text-warm-900">Esta sucursal aún no tiene áreas</p>
                    <p className="mt-1 text-sm text-warm-500">
                        Crea un área por cada piso o zona: Primer piso, Segundo piso, Terraza…
                    </p>
                    {puede('area.create') && (
                        <Button className="mt-4" onClick={() => abrirArea(null)}>
                            Crear la primera área
                        </Button>
                    )}
                </div>
            ) : (
                <>
                    <div className="mb-3 flex flex-wrap items-center gap-2">
                        {areas.map((a) => (
                            <button
                                key={a.id}
                                type="button"
                                onClick={() => {
                                    setAreaId(a.id);
                                    setArrastre(null);
                                }}
                                className={cn(
                                    'cursor-pointer rounded-full border px-4 py-1.5 text-sm font-medium transition',
                                    a.id === area?.id
                                        ? 'border-primary-600 bg-primary-600 text-white'
                                        : 'border-slate-200 bg-white text-slate-600 hover:border-slate-300',
                                    !a.activo && 'opacity-60',
                                )}
                            >
                                {a.privado && <Lock className="mr-1 inline h-3.5 w-3.5 align-[-2px]" />}
                                {a.padre ? `${a.padre.nombre} › ${a.nombre}` : a.nombre}
                                <span className="ml-1.5 opacity-75">{a.mesas?.length ?? 0}</span>
                            </button>
                        ))}
                        {area && (
                            <div className="ml-auto flex items-center gap-1">
                                {puede('area.edit') && (
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => abrirArea(area)}
                                        aria-label="Editar área"
                                    >
                                        <Pencil className="h-4 w-4" />
                                    </Button>
                                )}
                                {puede('area.delete') && (
                                    <Button
                                        variant="ghost"
                                        size="sm"
                                        onClick={() => setEliminar({ tipo: 'area', id: area.id, nombre: area.nombre })}
                                        aria-label="Eliminar área"
                                    >
                                        <Trash2 className="h-4 w-4 text-red-600" />
                                    </Button>
                                )}
                            </div>
                        )}
                    </div>

                    <div className="mb-3 flex flex-wrap items-center gap-x-5 gap-y-2 text-sm text-warm-700">
                        <LeyendaEstados mesas={mesas} />
                        <span className="flex items-center gap-1.5">
                            <Users className="h-4 w-4" /> {asientos} asientos
                        </span>
                        {puede('mesa.edit') && mesas.length > 0 && (
                            <Button
                                variant={editarPlano ? 'primary' : 'secondary'}
                                size="sm"
                                className="ml-auto"
                                onClick={() => setEditarPlano(!editarPlano)}
                            >
                                <Move className="h-4 w-4" /> {editarPlano ? 'Listo' : 'Mover mesas'}
                            </Button>
                        )}
                    </div>

                    <div
                        ref={plano}
                        className={cn(
                            'dot-pattern relative w-full touch-none overflow-hidden rounded-xl border bg-white shadow-sm select-none',
                            editarPlano ? 'border-primary-400 ring-2 ring-primary-100' : 'border-slate-200',
                        )}
                        style={{ aspectRatio: `${ANCHO} / ${ALTO}` }}
                    >
                        {mesas.length === 0 && (
                            <p className="absolute inset-0 flex items-center justify-center text-sm text-warm-500">
                                Sin mesas en esta área
                            </p>
                        )}
                        <UnionesEnPlano
                            mesas={mesas}
                            posicion={(m) =>
                                arrastre?.id === m.id
                                    ? { x: arrastre.x, y: arrastre.y }
                                    : { x: m.posicion_x, y: m.posicion_y }
                            }
                        />
                        {mesas.map((m) => {
                            const enArrastre = arrastre?.id === m.id;
                            const x = enArrastre ? arrastre.x : m.posicion_x;
                            const y = enArrastre ? arrastre.y : m.posicion_y;
                            return (
                                <MesaEnPlano
                                    key={m.id}
                                    mesa={m}
                                    x={x}
                                    y={y}
                                    onPointerDown={(e) => empezar(e, m)}
                                    onPointerMove={(e) => mover(e, m)}
                                    onPointerUp={() => soltar(m)}
                                    className={cn(
                                        editarPlano
                                            ? 'cursor-grab active:cursor-grabbing'
                                            : 'cursor-pointer hover:shadow-md',
                                        enArrastre && 'z-10 shadow-lg',
                                    )}
                                />
                            );
                        })}
                    </div>
                    {editarPlano && (
                        <p className="mt-2 text-xs text-warm-500">
                            Arrastra cada mesa a su lugar; se guarda al soltarla.
                        </p>
                    )}
                </>
            )}

            <Modal
                open={detalle !== null}
                onClose={() => setDetalle(null)}
                title={`Mesa ${detalle?.numero ?? ''}`}
                size="sm"
                footer={
                    detalle && (
                        <>
                            {puede('mesa.delete') && (
                                <Button
                                    variant="ghost"
                                    onClick={() => {
                                        setEliminar({ tipo: 'mesa', id: detalle.id, nombre: `Mesa ${detalle.numero}` });
                                        setDetalle(null);
                                    }}
                                >
                                    <Trash2 className="h-4 w-4 text-red-600" />
                                </Button>
                            )}
                            {puede('mesa.edit') && (
                                <Button variant="secondary" onClick={() => abrirMesa(detalle)}>
                                    Editar
                                </Button>
                            )}
                        </>
                    )
                }
            >
                {detalle && (
                    <div className="space-y-4">
                        <p className="text-sm text-warm-700">
                            {detalle.capacidad} personas · {FORMAS[detalle.forma]}
                        </p>
                        {puede('mesa.estado') && (
                            <div className="grid grid-cols-3 gap-2">
                                {(Object.keys(estados) as Estado[]).map((estado) => (
                                    <button
                                        key={estado}
                                        type="button"
                                        onClick={() => cambiarEstado(detalle, estado)}
                                        className={cn(
                                            'cursor-pointer rounded-lg border-2 px-2 py-2.5 text-sm font-medium transition',
                                            detalle.estado === estado
                                                ? estados[estado].mesa
                                                : 'border-slate-200 text-slate-600 hover:border-slate-300',
                                        )}
                                    >
                                        {estados[estado].label}
                                    </button>
                                ))}
                            </div>
                        )}
                    </div>
                )}
            </Modal>

            <Modal
                open={areaModal.abierto}
                onClose={() => setAreaModal({ abierto: false, area: null })}
                title={areaModal.area ? 'Editar área' : 'Nueva área'}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAreaModal({ abierto: false, area: null })}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-area" loading={areaForm.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-area" onSubmit={guardarArea} className="space-y-3">
                    <Input
                        label="Nombre"
                        placeholder="Primer piso, Terraza, VIP…"
                        value={areaForm.data.nombre}
                        onChange={(e) => areaForm.setData('nombre', e.target.value)}
                        error={areaForm.errors.nombre}
                        autoFocus
                    />
                    <Input
                        label="Orden"
                        type="number"
                        min={0}
                        value={areaForm.data.orden}
                        onChange={(e) => areaForm.setData('orden', Number(e.target.value))}
                        error={areaForm.errors.orden}
                    />
                    <SearchSelect
                        label="Dentro de"
                        value={areaForm.data.padre_id}
                        onChange={(id: number) => areaForm.setData('padre_id', id ? Number(id) : '')}
                        placeholder="Ninguna"
                        error={areaForm.errors.padre_id}
                        options={areas
                            .filter((a) => !a.padre_id && a.id !== areaModal.area?.id)
                            .map((a) => ({ value: a.id, label: a.nombre }))}
                    />
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={areaForm.data.activo}
                            onChange={(e) => areaForm.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
                        />
                        Área activa
                    </label>
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={areaForm.data.privado}
                            onChange={(e) => areaForm.setData('privado', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
                        />
                        Salón privado (se reserva entero)
                    </label>
                    {areaForm.data.privado && (
                        <div className="grid grid-cols-3 gap-3">
                            <Input
                                label="Capacidad"
                                type="number"
                                min={1}
                                value={areaForm.data.capacidad}
                                onChange={(e) => areaForm.setData('capacidad', e.target.value)}
                                error={areaForm.errors.capacidad}
                            />
                            <Input
                                label="Alquiler"
                                type="number"
                                min={0}
                                step="0.01"
                                opcional
                                value={areaForm.data.alquiler}
                                onChange={(e) => areaForm.setData('alquiler', e.target.value)}
                                error={areaForm.errors.alquiler}
                            />
                            <Input
                                label="Consumo mín."
                                type="number"
                                min={0}
                                step="0.01"
                                opcional
                                value={areaForm.data.consumo_minimo}
                                onChange={(e) => areaForm.setData('consumo_minimo', e.target.value)}
                                error={areaForm.errors.consumo_minimo}
                            />
                        </div>
                    )}
                </form>
            </Modal>

            <Modal
                open={mesaModal.abierto}
                onClose={() => setMesaModal({ abierto: false, mesa: null })}
                title={mesaModal.mesa ? `Editar mesa ${mesaModal.mesa.numero}` : `Nueva mesa en ${area?.nombre ?? ''}`}
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setMesaModal({ abierto: false, mesa: null })}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-mesa" loading={mesaForm.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-mesa" onSubmit={guardarMesa} className="space-y-3">
                    <div className="grid grid-cols-2 gap-3">
                        <Input
                            label="Número"
                            value={mesaForm.data.numero}
                            onChange={(e) => mesaForm.setData('numero', e.target.value)}
                            error={mesaForm.errors.numero}
                            autoFocus
                        />
                        <Input
                            label="Capacidad"
                            type="number"
                            min={1}
                            value={mesaForm.data.capacidad}
                            onChange={(e) => mesaForm.setData('capacidad', Number(e.target.value))}
                            error={mesaForm.errors.capacidad}
                        />
                    </div>
                    <Select
                        label="Forma"
                        icon={null}
                        value={mesaForm.data.forma}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => mesaForm.setData('forma', e.target.value)}
                        error={mesaForm.errors.forma}
                        options={Object.entries(FORMAS).map(([value, label]) => ({ value, label }))}
                    />
                </form>
            </Modal>

            <Modal
                open={eliminar !== null}
                onClose={() => setEliminar(null)}
                title={eliminar?.tipo === 'area' ? 'Eliminar área' : 'Eliminar mesa'}
                size="sm"
                mensaje={
                    eliminar?.tipo === 'area'
                        ? `¿Eliminar "${eliminar.nombre}"? También se eliminarán todas sus mesas.`
                        : `¿Eliminar la ${eliminar?.nombre}?`
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminar(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={confirmarEliminar}>
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

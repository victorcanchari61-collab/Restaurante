import { Head, router, useForm } from '@inertiajs/react';
import { Move, Pencil, Plus, Trash2, Users } from 'lucide-react';
import { useRef, useState, type ChangeEvent, type FormEvent, type PointerEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Button, Input, Modal, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Estado = 'libre' | 'ocupada' | 'reservada';

interface Mesa {
    id: number;
    area_id: number;
    numero: string;
    capacidad: number;
    forma: 'cuadrada' | 'redonda';
    posicion_x: number;
    posicion_y: number;
    estado: Estado;
}

interface Area {
    id: number;
    nombre: string;
    orden: number;
    activo: boolean;
    mesas: Mesa[] | null;
}

interface Sucursal {
    id: number;
    nombre: string;
}

interface Props {
    sucursal: Sucursal;
    sucursales: Sucursal[];
    areas: Area[];
}

// Mismas medidas que el servidor (mesaposiciones.AnchoPlano / AltoPlano).
const ANCHO = 1000;
const ALTO = 600;
const LADO = 90;

const estados: Record<Estado, { label: string; mesa: string; punto: string }> = {
    libre: { label: 'Libre', mesa: 'bg-emerald-50 border-emerald-400 text-emerald-800', punto: 'bg-emerald-500' },
    ocupada: { label: 'Ocupada', mesa: 'bg-rose-50 border-rose-400 text-rose-800', punto: 'bg-rose-500' },
    reservada: { label: 'Reservada', mesa: 'bg-amber-50 border-amber-400 text-amber-800', punto: 'bg-amber-500' },
};

const areaVacia = { nombre: '', orden: 0, activo: true };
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
            a ? { nombre: a.nombre, orden: a.orden, activo: a.activo } : { ...areaVacia, orden: areas.length + 1 },
        );
        setAreaModal({ abierto: true, area: a });
    }

    function guardarArea(e: FormEvent) {
        e.preventDefault();
        const editando = areaModal.area;
        const cerrar = { ...opciones, onSuccess: () => setAreaModal({ abierto: false, area: null }) };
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
            x: Math.round(Math.min(Math.max(m.posicion_x + dx, 0), ANCHO - LADO)),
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

    const conteo = (estado: Estado) => mesas.filter((m) => m.estado === estado).length;
    const asientos = mesas.reduce((total, m) => total + m.capacidad, 0);

    return (
        <AppLayout title="Mesas">
            <Head title="Mesas" />
            <PageHeader
                title={`Mesas · ${sucursal.nombre}`}
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-48">
                                <Select
                                    value={sucursal.id}
                                    icon={null}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        router.get(`/sucursales/${e.target.value}/mesas`)
                                    }
                                    options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                                    aria-label="Sucursal"
                                />
                            </div>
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
                                {a.nombre}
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
                        {(Object.keys(estados) as Estado[]).map((estado) => (
                            <span key={estado} className="flex items-center gap-1.5">
                                <span className={cn('h-2.5 w-2.5 rounded-full', estados[estado].punto)} />
                                {estados[estado].label}: <strong>{conteo(estado)}</strong>
                            </span>
                        ))}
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
                        {mesas.map((m) => {
                            const enArrastre = arrastre?.id === m.id;
                            const x = enArrastre ? arrastre.x : m.posicion_x;
                            const y = enArrastre ? arrastre.y : m.posicion_y;
                            return (
                                <button
                                    key={m.id}
                                    type="button"
                                    onPointerDown={(e) => empezar(e, m)}
                                    onPointerMove={(e) => mover(e, m)}
                                    onPointerUp={() => soltar(m)}
                                    className={cn(
                                        'absolute flex flex-col items-center justify-center border-2 font-semibold shadow-sm transition-shadow',
                                        m.forma === 'redonda' ? 'rounded-full' : 'rounded-xl',
                                        estados[m.estado].mesa,
                                        editarPlano
                                            ? 'cursor-grab active:cursor-grabbing'
                                            : 'cursor-pointer hover:shadow-md',
                                        enArrastre && 'z-10 shadow-lg',
                                    )}
                                    style={{
                                        left: `${(x / ANCHO) * 100}%`,
                                        top: `${(y / ALTO) * 100}%`,
                                        width: `${(LADO / ANCHO) * 100}%`,
                                        height: `${(LADO / ALTO) * 100}%`,
                                    }}
                                >
                                    <span className="text-base leading-none sm:text-lg">{m.numero}</span>
                                    <span className="mt-1 flex items-center gap-0.5 text-[10px] font-medium opacity-75 sm:text-xs">
                                        <Users className="h-3 w-3" /> {m.capacidad}
                                    </span>
                                </button>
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
                            {detalle.capacidad} personas · {detalle.forma === 'redonda' ? 'Redonda' : 'Cuadrada'}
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
                size="sm"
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
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={areaForm.data.activo}
                            onChange={(e) => areaForm.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300"
                        />
                        Área activa
                    </label>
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
                        options={[
                            { value: 'cuadrada', label: 'Cuadrada' },
                            { value: 'redonda', label: 'Redonda' },
                        ]}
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

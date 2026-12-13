import { useForm } from '@inertiajs/react';
import { Banknote, Plus, SlidersHorizontal, Trash2 } from 'lucide-react';
import { useEffect, type FormEvent } from 'react';
import { Button, Input, Modal, SearchSelect } from '@/components/ui';
import { cn } from '@/components/ui/cn';

export interface OpcionGrupo {
    id: number;
    nombre: string;
    precio: string;
    insumo_id: number | null;
    cantidad: string | null;
    activo: boolean;
}

export interface GrupoModificador {
    id: number;
    nombre: string;
    minimo: number;
    maximo: number;
    obligatorio: boolean;
    opciones?: OpcionGrupo[] | null;
    productos_count?: number;
}

interface InsumoOpcion {
    id: number;
    nombre: string;
    unidad: string;
}

interface Props {
    abierto: boolean;
    grupo: GrupoModificador | null;
    sucursalId: number;
    insumos: InsumoOpcion[];
    onClose: () => void;
}

interface LineaOpcion {
    id: number | null;
    nombre: string;
    precio: string;
    insumo_id: number | null;
    cantidad: string;
    activo: boolean;
}

const nueva = (): LineaOpcion => ({ id: null, nombre: '', precio: '0', insumo_id: null, cantidad: '', activo: true });

/** Un grupo de modificadores con sus opciones: término de la carne, adicionales, sin cebolla… */
export default function ModificadorModal({ abierto, grupo, sucursalId, insumos, onClose }: Props) {
    const form = useForm({
        nombre: '',
        minimo: 0,
        maximo: 1,
        obligatorio: false,
        opciones: [nueva()] as LineaOpcion[],
    });
    const errores = form.errors as Record<string, string>;

    useEffect(() => {
        if (!abierto) return;
        form.clearErrors();
        form.setData(
            grupo
                ? {
                      nombre: grupo.nombre,
                      minimo: grupo.minimo,
                      maximo: grupo.maximo,
                      obligatorio: grupo.obligatorio,
                      opciones: (grupo.opciones ?? []).map((o) => ({
                          id: o.id,
                          nombre: o.nombre,
                          precio: o.precio,
                          insumo_id: o.insumo_id,
                          cantidad: o.cantidad ? String(Number(o.cantidad)) : '',
                          activo: o.activo,
                      })),
                  }
                : { nombre: '', minimo: 0, maximo: 1, obligatorio: false, opciones: [nueva()] },
        );
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [abierto, grupo]);

    const lineas = form.data.opciones;
    const cambiar = (i: number, cambios: Partial<LineaOpcion>) =>
        form.setData(
            'opciones',
            lineas.map((l, j) => (j === i ? { ...l, ...cambios } : l)),
        );

    function guardar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            opciones: d.opciones.map((o) => ({
                ...o,
                cantidad: o.insumo_id && o.cantidad ? o.cantidad : null,
            })),
        }));
        const opciones = { preserveScroll: true, preserveState: true, onSuccess: onClose };
        if (grupo) form.put(`/modificadores/${grupo.id}`, opciones);
        else form.post(`/sucursales/${sucursalId}/modificadores`, opciones);
    }

    return (
        <Modal
            open={abierto}
            onClose={onClose}
            title={grupo ? 'Editar grupo de modificadores' : 'Nuevo grupo de modificadores'}
            size="2xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-modificador" loading={form.processing}>
                        Guardar
                    </Button>
                </>
            }
        >
            <form id="form-modificador" onSubmit={guardar} className="space-y-4">
                <div className="grid gap-3 sm:grid-cols-[1fr_7rem_7rem]">
                    <Input
                        label="Nombre"
                        icon={SlidersHorizontal}
                        placeholder="Término de la carne, Adicionales…"
                        value={form.data.nombre}
                        onChange={(e) => form.setData('nombre', e.target.value)}
                        error={form.errors.nombre}
                        autoFocus
                    />
                    <Input
                        label="Mínimo"
                        icon={null}
                        type="number"
                        min={0}
                        value={form.data.minimo}
                        onChange={(e) => form.setData('minimo', Number(e.target.value))}
                        error={form.errors.minimo}
                    />
                    <Input
                        label="Máximo"
                        icon={null}
                        type="number"
                        min={1}
                        value={form.data.maximo}
                        onChange={(e) => form.setData('maximo', Number(e.target.value))}
                        error={form.errors.maximo}
                    />
                </div>
                <label className="flex items-center gap-2 text-sm text-gray-700">
                    <input
                        type="checkbox"
                        checked={form.data.obligatorio}
                        onChange={(e) => form.setData('obligatorio', e.target.checked)}
                        className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                    />
                    Obligatorio (hay que elegir al menos una opción)
                </label>

                <div className="space-y-2">
                    <p className="text-sm font-semibold text-gray-800">Opciones</p>
                    {errores.opciones && <p className="text-sm text-red-600">{errores.opciones}</p>}
                    {lineas.length > 0 && (
                        <div className="hidden gap-2 px-2 text-xs font-medium text-slate-500 sm:grid sm:grid-cols-[1fr_6.5rem_1fr_6.5rem_7.5rem]">
                            <span>Opción</span>
                            <span>Precio extra</span>
                            <span>Insumo que gasta</span>
                            <span>Cantidad</span>
                            <span />
                        </div>
                    )}
                    {lineas.map((l, i) => {
                        const insumo = insumos.find((x) => x.id === l.insumo_id);
                        return (
                            <div
                                key={l.id ?? `nueva-${i}`}
                                className={cn(
                                    'grid items-start gap-2 rounded-xl border border-slate-200 p-2 sm:grid-cols-[1fr_6.5rem_1fr_6.5rem_auto]',
                                    !l.activo && 'bg-slate-50 opacity-70',
                                )}
                            >
                                <Input
                                    aria-label="Opción"
                                    icon={null}
                                    placeholder="Queso, 3/4, Sin cebolla…"
                                    value={l.nombre}
                                    onChange={(e) => cambiar(i, { nombre: e.target.value })}
                                    error={errores[`opciones.${i}.nombre`] ?? errores[`opciones.${i}.id`]}
                                />
                                <Input
                                    aria-label="Precio extra"
                                    icon={Banknote}
                                    inputMode="decimal"
                                    placeholder="0.00"
                                    value={l.precio}
                                    onChange={(e) => cambiar(i, { precio: e.target.value })}
                                    error={errores[`opciones.${i}.precio`]}
                                />
                                <SearchSelect
                                    value={l.insumo_id ?? ''}
                                    onChange={(id: string) => cambiar(i, { insumo_id: id ? Number(id) : null })}
                                    placeholder="Sin insumo"
                                    error={errores[`opciones.${i}.insumo_id`]}
                                    options={insumos.map((x) => ({ value: x.id, label: x.nombre, detalle: x.unidad }))}
                                />
                                <Input
                                    aria-label="Cantidad del insumo"
                                    icon={null}
                                    type="number"
                                    step="0.001"
                                    min="0"
                                    disabled={!l.insumo_id}
                                    placeholder={insumo ? insumo.unidad : 'Cantidad'}
                                    value={l.cantidad}
                                    onChange={(e) => cambiar(i, { cantidad: e.target.value })}
                                    error={errores[`opciones.${i}.cantidad`]}
                                />
                                <div className="flex h-9 items-center gap-1">
                                    <label className="flex items-center gap-1 text-xs text-slate-600" title="Activa">
                                        <input
                                            type="checkbox"
                                            checked={l.activo}
                                            onChange={(e) => cambiar(i, { activo: e.target.checked })}
                                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                                        />
                                        Activa
                                    </label>
                                    <button
                                        type="button"
                                        aria-label="Quitar opción"
                                        onClick={() =>
                                            form.setData(
                                                'opciones',
                                                lineas.filter((_, j) => j !== i),
                                            )
                                        }
                                        className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600"
                                    >
                                        <Trash2 className="h-4 w-4" />
                                    </button>
                                </div>
                            </div>
                        );
                    })}
                    <Button
                        type="button"
                        variant="secondary"
                        disabled={lineas.length >= 30}
                        onClick={() => form.setData('opciones', [...lineas, nueva()])}
                    >
                        <Plus className="h-4 w-4" />
                        Agregar opción
                    </Button>
                </div>
            </form>
        </Modal>
    );
}

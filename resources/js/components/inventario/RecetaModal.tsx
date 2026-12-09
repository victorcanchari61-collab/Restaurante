import { useForm } from '@inertiajs/react';
import { Plus, Trash2 } from 'lucide-react';
import { useEffect, type ChangeEvent, type FormEvent } from 'react';
import { Button, Modal, SearchSelect } from '@/components/ui';
import { CATEGORIAS_INSUMO } from '@/lib/inventario';

export interface InsumoReceta {
    id: number;
    nombre: string;
    unidad: string;
    costo: string;
    categoria: string;
}

export interface LineaReceta {
    insumo_id: number;
    cantidad: string;
    insumo?: InsumoReceta | null;
}

interface Props {
    producto: { id: number; nombre: string; precio: string; recetas?: LineaReceta[] | null } | null;
    insumos: InsumoReceta[];
    onClose: () => void;
}

/** Costo de una porción según la receta, con los costos de hoy. */
export const costoReceta = (lineas: { insumo_id: number; cantidad: string | number }[], insumos: InsumoReceta[]) =>
    lineas.reduce((total, l) => {
        const insumo = insumos.find((i) => i.id === l.insumo_id);
        return total + (insumo ? Number(insumo.costo) * Number(l.cantidad || 0) : 0);
    }, 0);

export default function RecetaModal({ producto, insumos, onClose }: Props) {
    const form = useForm<{ insumos: { insumo_id: number; cantidad: string }[] }>({ insumos: [] });

    useEffect(() => {
        if (!producto) return;
        form.clearErrors();
        form.setData({
            insumos: (producto.recetas ?? []).map((l) => ({
                insumo_id: l.insumo_id,
                cantidad: String(Number(l.cantidad)),
            })),
        });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [producto]);

    const lineas = form.data.insumos;
    const usados = new Set(lineas.map((l) => l.insumo_id));
    const errores = form.errors as Record<string, string>;
    const costo = costoReceta(lineas, insumos);
    const precio = Number(producto?.precio ?? 0);

    function cambiar(i: number, cambios: Partial<{ insumo_id: number; cantidad: string }>) {
        form.setData(
            'insumos',
            lineas.map((l, j) => (j === i ? { ...l, ...cambios } : l)),
        );
    }

    function guardar(e: FormEvent) {
        e.preventDefault();
        if (!producto) return;
        form.put(`/productos/${producto.id}/receta`, { preserveScroll: true, preserveState: true, onSuccess: onClose });
    }

    return (
        <Modal
            open={producto !== null}
            onClose={onClose}
            title={`Receta · ${producto?.nombre ?? ''}`}
            size="lg"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-receta" loading={form.processing}>
                        Guardar receta
                    </Button>
                </>
            }
        >
            <form id="form-receta" onSubmit={guardar} className="space-y-3">
                <p className="text-sm text-warm-500">
                    Lo que lleva <strong>una porción</strong>. Al enviar el plato a cocina se descuenta del stock de la
                    sucursal. Para una gaseosa que se vende tal cual, pon 1 unidad del insumo de esa gaseosa.
                </p>

                {lineas.length === 0 && (
                    <p className="rounded-xl border border-dashed border-slate-300 py-6 text-center text-sm text-slate-500">
                        Sin receta: venderlo no descuenta nada del stock.
                    </p>
                )}

                {lineas.map((l, i) => {
                    const insumo = insumos.find((x) => x.id === l.insumo_id);
                    return (
                        <div key={i} className="grid grid-cols-[1fr_9rem_auto] items-start gap-2">
                            <SearchSelect
                                label={i === 0 ? 'Insumo' : undefined}
                                value={l.insumo_id || ''}
                                onChange={(id: number) => cambiar(i, { insumo_id: Number(id) })}
                                placeholder="Elige un insumo"
                                error={errores[`insumos.${i}.insumo_id`]}
                                options={insumos
                                    .filter((x) => x.id === l.insumo_id || !usados.has(x.id))
                                    .map((x) => ({
                                        value: x.id,
                                        label: x.nombre,
                                        detalle: `${CATEGORIAS_INSUMO[x.categoria] ?? x.categoria} · ${x.unidad}`,
                                    }))}
                            />
                            <div>
                                {i === 0 && (
                                    <span className="mb-1.5 block text-sm font-medium text-gray-700">Cantidad</span>
                                )}
                                <div className="flex h-9 items-center gap-1 rounded-lg border border-gray-300 bg-white px-2 focus-within:border-primary-500">
                                    <input
                                        type="number"
                                        step="0.001"
                                        min="0"
                                        aria-label="Cantidad"
                                        value={l.cantidad}
                                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                            cambiar(i, { cantidad: e.target.value })
                                        }
                                        className="min-w-0 flex-1 border-none bg-transparent p-0 text-sm outline-none focus:ring-0"
                                    />
                                    <span className="text-xs text-slate-500">{insumo?.unidad}</span>
                                </div>
                                {errores[`insumos.${i}.cantidad`] && (
                                    <p className="mt-1 text-xs text-red-600">{errores[`insumos.${i}.cantidad`]}</p>
                                )}
                            </div>
                            <button
                                type="button"
                                aria-label="Quitar insumo"
                                onClick={() =>
                                    form.setData(
                                        'insumos',
                                        lineas.filter((_, j) => j !== i),
                                    )
                                }
                                className={`${i === 0 ? 'mt-7' : ''} flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600`}
                            >
                                <Trash2 className="h-4 w-4" />
                            </button>
                        </div>
                    );
                })}

                <Button
                    type="button"
                    variant="secondary"
                    disabled={usados.size >= insumos.length}
                    onClick={() => form.setData('insumos', [...lineas, { insumo_id: 0, cantidad: '' }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar insumo
                </Button>

                {lineas.length > 0 && (
                    <div className="flex flex-wrap justify-between gap-2 rounded-xl bg-slate-50 px-3 py-2 text-sm">
                        <span>
                            Costo por porción: <strong>S/ {costo.toFixed(2)}</strong>
                        </span>
                        {precio > 0 && (
                            <span>
                                Precio S/ {precio.toFixed(2)} · Margen{' '}
                                <strong className={costo > precio ? 'text-red-600' : 'text-emerald-700'}>
                                    {(((precio - costo) / precio) * 100).toFixed(0)}%
                                </strong>
                            </span>
                        )}
                    </div>
                )}
            </form>
        </Modal>
    );
}

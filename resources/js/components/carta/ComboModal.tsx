import { useForm } from '@inertiajs/react';
import { Layers, Plus, Trash2 } from 'lucide-react';
import { useEffect, type FormEvent } from 'react';
import { Button, Input, Modal, SearchSelect } from '@/components/ui';

export interface ComponenteCombo {
    id: number;
    grupo: string;
    orden: number;
    producto_id: number;
    extra: string;
}

interface PlatoCarta {
    id: number;
    nombre: string;
    tipo?: string;
    activo: boolean;
}

interface Props {
    combo: { id: number; nombre: string; componentes?: ComponenteCombo[] | null } | null;
    productos: PlatoCarta[];
    onClose: () => void;
}

interface GrupoForm {
    nombre: string;
    platos: { producto_id: number; extra: string }[];
}

/** Agrupa los componentes guardados en los grupos del formulario, en su orden. */
function gruposDe(componentes: ComponenteCombo[]): GrupoForm[] {
    const grupos: GrupoForm[] = [];
    [...componentes]
        .sort((a, b) => a.orden - b.orden || a.id - b.id)
        .forEach((c) => {
            let g = grupos.find((x) => x.nombre === c.grupo);
            if (!g) {
                g = { nombre: c.grupo, platos: [] };
                grupos.push(g);
            }
            g.platos.push({ producto_id: c.producto_id, extra: String(Number(c.extra)) });
        });
    return grupos;
}

/** Los platos de un combo o menú del día: por grupo, uno fijo o varios para elegir uno. */
export default function ComboModal({ combo, productos, onClose }: Props) {
    const form = useForm<{ grupos: GrupoForm[] }>({ grupos: [] });
    const errores = form.errors as Record<string, string>;
    const elegibles = productos.filter((p) => p.tipo !== 'combo' && p.id !== combo?.id);

    useEffect(() => {
        if (!combo) return;
        form.clearErrors();
        const guardados = gruposDe(combo.componentes ?? []);
        form.setData({ grupos: guardados.length > 0 ? guardados : [{ nombre: 'Entrada', platos: [] }] });
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [combo]);

    const grupos = form.data.grupos;
    const cambiarGrupo = (i: number, g: GrupoForm) =>
        form.setData(
            'grupos',
            grupos.map((x, j) => (j === i ? g : x)),
        );

    function guardar(e: FormEvent) {
        e.preventDefault();
        if (!combo) return;
        form.put(`/productos/${combo.id}/combo`, { preserveScroll: true, preserveState: true, onSuccess: onClose });
    }

    return (
        <Modal
            open={combo !== null}
            onClose={onClose}
            title={`Combo · ${combo?.nombre ?? ''}`}
            size="2xl"
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button type="submit" form="form-combo" loading={form.processing}>
                        Guardar combo
                    </Button>
                </>
            }
        >
            <form id="form-combo" onSubmit={guardar} className="space-y-3">
                {errores.grupos && <p className="text-sm text-red-600">{errores.grupos}</p>}
                {grupos.map((g, i) => (
                    <div key={i} className="space-y-2 rounded-xl border border-slate-200 p-3">
                        <div className="flex items-start gap-2">
                            <div className="flex-1">
                                <Input
                                    aria-label="Grupo"
                                    icon={Layers}
                                    placeholder="Entrada, Fondo, Bebida…"
                                    value={g.nombre}
                                    onChange={(e) => cambiarGrupo(i, { ...g, nombre: e.target.value })}
                                    error={errores[`grupos.${i}.nombre`] ?? errores[`grupos.${i}.platos`]}
                                />
                            </div>
                            <span className="mt-2 text-xs text-slate-500">
                                {g.platos.length > 1 ? 'Elige 1' : 'Fijo'}
                            </span>
                            <button
                                type="button"
                                aria-label="Quitar grupo"
                                onClick={() =>
                                    form.setData(
                                        'grupos',
                                        grupos.filter((_, j) => j !== i),
                                    )
                                }
                                className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600"
                            >
                                <Trash2 className="h-4 w-4" />
                            </button>
                        </div>
                        {g.platos.map((p, k) => (
                            <div key={k} className="grid grid-cols-[1fr_7rem_auto] items-start gap-2 pl-4">
                                <SearchSelect
                                    value={p.producto_id || ''}
                                    onChange={(id: string) =>
                                        cambiarGrupo(i, {
                                            ...g,
                                            platos: g.platos.map((x, j) =>
                                                j === k ? { ...x, producto_id: Number(id) } : x,
                                            ),
                                        })
                                    }
                                    placeholder="Elige un plato"
                                    error={errores[`grupos.${i}.platos.${k}.producto_id`]}
                                    options={elegibles
                                        .filter(
                                            (x) =>
                                                x.id === p.producto_id || !g.platos.some((y) => y.producto_id === x.id),
                                        )
                                        .map((x) => ({
                                            value: x.id,
                                            label: x.nombre,
                                            detalle: x.activo ? undefined : 'Inactivo',
                                        }))}
                                />
                                <Input
                                    aria-label="Extra"
                                    icon={null}
                                    inputMode="decimal"
                                    placeholder="+ S/ 0.00"
                                    value={p.extra}
                                    onChange={(e) =>
                                        cambiarGrupo(i, {
                                            ...g,
                                            platos: g.platos.map((x, j) =>
                                                j === k ? { ...x, extra: e.target.value } : x,
                                            ),
                                        })
                                    }
                                    error={errores[`grupos.${i}.platos.${k}.extra`]}
                                />
                                <button
                                    type="button"
                                    aria-label="Quitar plato"
                                    onClick={() =>
                                        cambiarGrupo(i, { ...g, platos: g.platos.filter((_, j) => j !== k) })
                                    }
                                    className="flex h-9 w-9 cursor-pointer items-center justify-center rounded-lg text-slate-400 hover:bg-red-50 hover:text-red-600"
                                >
                                    <Trash2 className="h-4 w-4" />
                                </button>
                            </div>
                        ))}
                        <button
                            type="button"
                            onClick={() =>
                                cambiarGrupo(i, { ...g, platos: [...g.platos, { producto_id: 0, extra: '0' }] })
                            }
                            className="ml-4 flex cursor-pointer items-center gap-1 text-sm font-medium text-primary-700 hover:underline"
                        >
                            <Plus className="h-4 w-4" /> Agregar plato
                        </button>
                    </div>
                ))}
                <Button
                    type="button"
                    variant="secondary"
                    disabled={grupos.length >= 10}
                    onClick={() => form.setData('grupos', [...grupos, { nombre: '', platos: [] }])}
                >
                    <Plus className="h-4 w-4" />
                    Agregar grupo
                </Button>
            </form>
        </Modal>
    );
}

import { Head, router, useForm } from '@inertiajs/react';
import { ClipboardX, Coins, Eye, Percent, Target, TriangleAlert, UtensilsCrossed } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import { FoodCostBadge, NIVELES, porcentaje, type NivelFoodCost } from '@/components/inventario/FoodCost';
import PageHeader from '@/components/PageHeader';
import { Alert, Badge, Button, ConResumen, DataTable, Input, Modal, TarjetaResumen } from '@/components/ui';
import SucursalDePagina from '@/components/SucursalDePagina';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

interface Linea {
    insumo_id: number;
    insumo: string;
    unidad: string;
    cantidad: string;
    costo_unitario: string;
    subtotal: string;
    parte: string;
    sin_costo: boolean;
}

interface Plato {
    id: number;
    nombre: string;
    categoria_id: number;
    categoria: string;
    activo: boolean;
    precio: string;
    precio_sin_igv: string;
    costo: string;
    margen: string | null;
    food_cost: string | null;
    nivel: NivelFoodCost;
    sin_receta: boolean;
    insumo_sin_costo: boolean;
    receta: Linea[];
    /** Solo combos: cada grupo con el plato que se costea (el fijo o el más caro de preparar). */
    componentes?: { grupo: string; plato: string; opciones: number; costo: string; sin_receta: boolean }[];
}

interface Resumen {
    objetivo: string;
    impuesto: string;
    food_cost: string | null;
    sobre_objetivo: number;
    sin_receta: number;
    margen_promedio: string | null;
}

interface Props {
    sucursal: { id: number; nombre: string };
    sucursales: { id: number; nombre: string }[];
    categorias: { id: number; nombre: string }[];
    platos: Plato[];
    resumen: Resumen;
}

const soles = (v: string | number) => `S/ ${Number(v || 0).toFixed(2)}`;

/** Verde dentro del objetivo, ámbar hasta 10 puntos encima, rojo más arriba. */
function tonoDe(foodCost: string | null, objetivo: string) {
    if (foodCost === null) return 'neutro';
    if (Number(foodCost) <= Number(objetivo)) return 'verde';
    return Number(foodCost) <= Number(objetivo) + 10 ? 'ambar' : 'rojo';
}

export default function FoodCostIndex({ sucursal, sucursales, categorias, platos, resumen }: Props) {
    const puede = usePermisos();
    const [viendo, setViendo] = useState<Plato | null>(null);
    const [editando, setEditando] = useState(false);
    const form = useForm({ food_cost_objetivo: '' });

    function abrirObjetivo() {
        form.clearErrors();
        form.setData('food_cost_objetivo', String(Number(resumen.objetivo)));
        setEditando(true);
    }

    function guardarObjetivo(e: FormEvent) {
        e.preventDefault();
        form.put(`/sucursales/${sucursal.id}/food-cost-objetivo`, {
            preserveScroll: true,
            onSuccess: () => setEditando(false),
        });
    }

    const columnas = [
        {
            key: 'nombre',
            label: 'Plato',
            render: (p: Plato) => (
                <span className="inline-flex min-w-0 items-center gap-2">
                    <UtensilsCrossed className="h-4 w-4 shrink-0 text-primary-600" />
                    <span className={cn('truncate font-medium text-warm-900', !p.activo && 'opacity-60')}>
                        {p.nombre}
                    </span>
                    {!p.activo && <Badge variant="gray">Inactivo</Badge>}
                </span>
            ),
        },
        { key: 'categoria', label: 'Categoría' },
        {
            key: 'precio',
            label: 'Precio',
            align: 'right',
            getSortValue: (p: Plato) => Number(p.precio),
            render: (p: Plato) => <span className="whitespace-nowrap">{soles(p.precio)}</span>,
        },
        {
            key: 'costo',
            label: 'Costo',
            align: 'right',
            getSortValue: (p: Plato) => Number(p.costo),
            render: (p: Plato) =>
                p.sin_receta ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
                        {p.insumo_sin_costo && (
                            <TriangleAlert aria-label="Hay insumos sin costo" className="h-3.5 w-3.5 text-amber-600" />
                        )}
                        {soles(p.costo)}
                    </span>
                ),
        },
        {
            key: 'margen',
            label: 'Margen',
            align: 'right',
            getSortValue: (p: Plato) => Number(p.margen ?? 0),
            render: (p: Plato) =>
                p.margen === null ? (
                    <span className="text-warm-400">—</span>
                ) : (
                    <span className={cn('whitespace-nowrap', Number(p.margen) < 0 && 'font-semibold text-red-600')}>
                        {soles(p.margen)}
                    </span>
                ),
        },
        {
            key: 'food_cost',
            label: 'Food cost',
            align: 'right',
            getSortValue: (p: Plato) => (p.sin_receta ? -1 : Number(p.food_cost ?? 999)),
            getSearchValue: (p: Plato) => NIVELES[p.nivel].label,
            render: (p: Plato) => <FoodCostBadge foodCost={p.food_cost} nivel={p.nivel} />,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (p: Plato) => (
                <button
                    aria-label="Ver receta"
                    title="Ver receta y costos"
                    onClick={() => setViendo(p)}
                    className={claseAccion('ver')}
                >
                    <Eye className="h-4 w-4" />
                </button>
            ),
        },
    ];

    return (
        <AppLayout title="Costo por plato">
            <Head title="Costo por plato" />
            <PageHeader
                title={`Costo por plato · ${sucursal.nombre}`}
                actions={
                    <div className="flex items-center gap-2">
                        {puede('foodcost.edit') ? (
                            <Button variant="secondary" onClick={abrirObjetivo}>
                                <Target className="h-4 w-4" />
                                Objetivo {porcentaje(resumen.objetivo)}
                            </Button>
                        ) : (
                            <Badge variant="blue">Objetivo {porcentaje(resumen.objetivo)}</Badge>
                        )}
                        {sucursales.length > 1 && (
                            <SucursalDePagina
                                sucursales={sucursales}
                                actual={sucursal.id}
                                onCambiar={(id) => router.get(`/sucursales/${id}/costo-por-plato`)}
                            />
                        )}
                    </div>
                }
            />

            <ConResumen
                tarjetas={
                    <>
                        <TarjetaResumen
                            label="Food cost promedio"
                            valor={resumen.food_cost === null ? '—' : porcentaje(resumen.food_cost)}
                            icono={Percent}
                            tono={tonoDe(resumen.food_cost, resumen.objetivo)}
                        />
                        <TarjetaResumen
                            label="Sobre el objetivo"
                            valor={resumen.sobre_objetivo}
                            icono={TriangleAlert}
                            tono="rojo"
                        />
                        <TarjetaResumen label="Sin receta" valor={resumen.sin_receta} icono={ClipboardX} tono="ambar" />
                        <TarjetaResumen
                            label="Margen promedio"
                            valor={resumen.margen_promedio === null ? '—' : soles(resumen.margen_promedio)}
                            icono={Coins}
                            tono="verde"
                        />
                    </>
                }
            >
                <DataTable
                    columns={columnas}
                    rows={platos}
                    onRowClick={setViendo}
                    searchPlaceholder="Buscar platos..."
                    filtros={[
                        {
                            key: 'categoria',
                            label: 'Categoría',
                            opciones: categorias.map((c) => ({ value: String(c.id), label: c.nombre })),
                            coincide: (p: Plato, v: string) => String(p.categoria_id) === v,
                        },
                        {
                            key: 'food_cost',
                            label: 'Food cost',
                            opciones: Object.entries(NIVELES).map(([value, n]) => ({ value, label: n.label })),
                            coincide: (p: Plato, v: string) => p.nivel === v,
                        },
                        {
                            key: 'activo',
                            label: 'Estado',
                            opciones: [
                                { value: '1', label: 'Activos' },
                                { value: '0', label: 'Inactivos' },
                            ],
                            coincide: (p: Plato, v: string) => p.activo === (v === '1'),
                        },
                    ]}
                />
            </ConResumen>

            <Modal
                open={viendo !== null}
                onClose={() => setViendo(null)}
                title={viendo?.nombre ?? ''}
                size="xl"
                footer={
                    <Button variant="secondary" onClick={() => setViendo(null)}>
                        Cerrar
                    </Button>
                }
            >
                {viendo && (
                    <div className="space-y-3">
                        <div className="grid grid-cols-2 gap-2 rounded-xl bg-slate-50 p-3 text-sm sm:grid-cols-5">
                            <Dato etiqueta="Precio" valor={soles(viendo.precio)} />
                            <Dato
                                etiqueta={`Sin IGV (${porcentaje(resumen.impuesto)})`}
                                valor={soles(viendo.precio_sin_igv)}
                            />
                            <Dato etiqueta="Costo" valor={viendo.sin_receta ? '—' : soles(viendo.costo)} />
                            <Dato etiqueta="Margen" valor={viendo.margen === null ? '—' : soles(viendo.margen)} />
                            <div>
                                <p className="text-xs text-warm-500">Food cost</p>
                                <FoodCostBadge foodCost={viendo.food_cost} nivel={viendo.nivel} />
                            </div>
                        </div>
                        {viendo.sin_receta ? (
                            <Alert variant="info">Este plato aún no tiene receta.</Alert>
                        ) : (
                            <>
                                {viendo.insumo_sin_costo && (
                                    <Alert variant="warning">Hay insumos sin costo: el costo real es mayor.</Alert>
                                )}
                                {viendo.componentes && viendo.componentes.length > 0 && (
                                    <div className="overflow-x-auto rounded-xl border border-slate-200">
                                        <table className="w-full text-sm">
                                            <thead className="bg-slate-50 text-xs text-warm-500">
                                                <tr>
                                                    <th className="px-3 py-2 text-left font-semibold">Grupo</th>
                                                    <th className="px-3 py-2 text-left font-semibold">
                                                        Plato costeado
                                                    </th>
                                                    <th className="px-3 py-2 text-right font-semibold">Costo</th>
                                                </tr>
                                            </thead>
                                            <tbody className="divide-y divide-slate-100">
                                                {viendo.componentes.map((c) => (
                                                    <tr key={c.grupo}>
                                                        <td className="px-3 py-2 font-medium text-warm-900">
                                                            {c.grupo}
                                                        </td>
                                                        <td className="px-3 py-2">
                                                            {c.plato}
                                                            {c.opciones > 1 && (
                                                                <span className="ml-1 text-xs text-warm-500">
                                                                    (el más caro de {c.opciones})
                                                                </span>
                                                            )}
                                                        </td>
                                                        <td className="px-3 py-2 text-right whitespace-nowrap">
                                                            {c.sin_receta ? (
                                                                <Badge variant="amber">Sin receta</Badge>
                                                            ) : (
                                                                soles(c.costo)
                                                            )}
                                                        </td>
                                                    </tr>
                                                ))}
                                            </tbody>
                                        </table>
                                    </div>
                                )}
                                <div
                                    className={cn(
                                        'overflow-x-auto rounded-xl border border-slate-200',
                                        viendo.receta.length === 0 && 'hidden',
                                    )}
                                >
                                    <table className="w-full text-sm">
                                        <thead className="bg-slate-50 text-xs text-warm-500">
                                            <tr>
                                                <th className="px-3 py-2 text-left font-semibold">Insumo</th>
                                                <th className="px-3 py-2 text-right font-semibold">Cantidad</th>
                                                <th className="px-3 py-2 text-right font-semibold">Costo unit.</th>
                                                <th className="px-3 py-2 text-right font-semibold">Subtotal</th>
                                                <th className="px-3 py-2 text-right font-semibold">% del costo</th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-slate-100">
                                            {viendo.receta.map((l) => (
                                                <tr key={l.insumo_id}>
                                                    <td className="px-3 py-2 font-medium text-warm-900">{l.insumo}</td>
                                                    <td className="px-3 py-2 text-right whitespace-nowrap">
                                                        {cantidadTexto(l.cantidad)} {l.unidad}
                                                    </td>
                                                    <td className="px-3 py-2 text-right whitespace-nowrap">
                                                        {l.sin_costo ? (
                                                            <Badge variant="amber">Sin costo</Badge>
                                                        ) : (
                                                            `S/ ${Number(l.costo_unitario).toFixed(2)} / ${l.unidad}`
                                                        )}
                                                    </td>
                                                    <td className="px-3 py-2 text-right whitespace-nowrap">
                                                        {soles(Number(l.subtotal).toFixed(2))}
                                                    </td>
                                                    <td className="px-3 py-2">
                                                        <div className="flex items-center justify-end gap-2">
                                                            <span className="hidden h-1.5 w-16 overflow-hidden rounded-full bg-slate-100 sm:block">
                                                                <span
                                                                    className="block h-full bg-primary-600"
                                                                    style={{ width: `${Number(l.parte)}%` }}
                                                                />
                                                            </span>
                                                            <span className="w-14 text-right tabular-nums">
                                                                {porcentaje(l.parte)}
                                                            </span>
                                                        </div>
                                                    </td>
                                                </tr>
                                            ))}
                                        </tbody>
                                    </table>
                                </div>
                            </>
                        )}
                    </div>
                )}
            </Modal>

            <Modal
                open={editando}
                onClose={() => setEditando(false)}
                title="Objetivo de food cost"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEditando(false)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-objetivo" loading={form.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-objetivo" onSubmit={guardarObjetivo}>
                    <Input
                        label="Food cost objetivo (%)"
                        icon={Target}
                        type="number"
                        step="0.01"
                        min="1"
                        max="100"
                        value={form.data.food_cost_objetivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                            form.setData('food_cost_objetivo', e.target.value)
                        }
                        error={form.errors.food_cost_objetivo}
                        autoFocus
                    />
                </form>
            </Modal>
        </AppLayout>
    );
}

function Dato({ etiqueta, valor }: { etiqueta: string; valor: string }) {
    return (
        <div>
            <p className="text-xs text-warm-500">{etiqueta}</p>
            <p className="font-semibold text-warm-900">{valor}</p>
        </div>
    );
}

import { Head, useForm } from '@inertiajs/react';
import { Award, Coins, Gift, PlusCircle, Settings, Users } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Button, Card, ConResumen, DataTable, Input, Modal, SearchSelect } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Programa {
    activo: boolean;
    soles_por_punto: string;
    valor_punto: string;
    minimo_canje: number;
}

interface Cliente {
    id: number;
    nombre: string;
    telefono: string | null;
    num_doc: string | null;
    puntos: number;
}

interface Movimiento {
    id: number;
    cliente_id: number;
    pedido_id: number | null;
    tipo: 'ganado' | 'canjeado' | 'ajuste';
    puntos: number;
    nota: string | null;
    created_at: string;
    cliente?: { nombre: string } | null;
    user?: { name: string } | null;
}

interface Props {
    programa: Programa;
    clientes: Cliente[];
    movimientos: Movimiento[];
    todos: Cliente[];
}

const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const TIPOS = { ganado: 'Ganó', canjeado: 'Canjeó', ajuste: 'Ajuste' };
const fecha = (s: string) =>
    new Date(s).toLocaleString('es-PE', { day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });

export default function PuntosIndex({ programa, clientes, movimientos, todos }: Props) {
    const puede = usePermisos();
    const [ajustando, setAjustando] = useState(false);
    const [configurando, setConfigurando] = useState(false);
    const config = useForm({
        activo: programa.activo,
        soles_por_punto: String(Number(programa.soles_por_punto)),
        valor_punto: String(Number(programa.valor_punto)),
        minimo_canje: String(programa.minimo_canje),
    });
    const ajuste = useForm({ cliente_id: '' as number | '', puntos: '', nota: '' });
    const valor = Number(programa.valor_punto);

    function guardar(e: FormEvent) {
        e.preventDefault();
        config.transform((d) => ({ ...d, minimo_canje: Number(d.minimo_canje) || 0 }));
        config.put('/puntos/programa', { preserveScroll: true, onSuccess: () => setConfigurando(false) });
    }

    function abrirPrograma() {
        config.setData({
            activo: programa.activo,
            soles_por_punto: String(Number(programa.soles_por_punto)),
            valor_punto: String(Number(programa.valor_punto)),
            minimo_canje: String(programa.minimo_canje),
        });
        config.clearErrors();
        setConfigurando(true);
    }

    function abrirAjuste(c: Cliente | null) {
        ajuste.setData({ cliente_id: c?.id ?? '', puntos: '', nota: '' });
        ajuste.clearErrors();
        setAjustando(true);
    }

    function ajustar(e: FormEvent) {
        e.preventDefault();
        if (!ajuste.data.cliente_id) return;
        ajuste.transform((d) => ({ puntos: Number(d.puntos) || 0, nota: d.nota }));
        ajuste.post(`/clientes/${ajuste.data.cliente_id}/puntos`, {
            preserveScroll: true,
            onSuccess: () => setAjustando(false),
        });
    }

    const mes = new Date().toISOString().slice(0, 7);
    const delMes = (tipo: Movimiento['tipo']) =>
        movimientos
            .filter((m) => m.tipo === tipo && m.created_at.startsWith(mes))
            .reduce((t, m) => t + Math.abs(m.puntos), 0);
    const total = clientes.reduce((t, c) => t + c.puntos, 0);
    const n = clientes.length;
    const canjeables = (c: Cliente) => c.puntos >= programa.minimo_canje;
    const cifras = {
        tarjetas: [
            { label: 'Clientes con puntos', valor: String(n), icono: Users, tono: 'modulo', todas: true },
            {
                label: `En circulación (${soles(total * valor)})`,
                valor: `${total} pts`,
                icono: Coins,
                tono: 'ambar',
                filtro: canjeables,
                parte: n ? clientes.filter(canjeables).length / n : 0,
            },
            { label: 'Ganados este mes', valor: `${delMes('ganado')} pts`, icono: Award, tono: 'verde' },
            { label: 'Canjeados este mes', valor: `${delMes('canjeado')} pts`, icono: Gift, tono: 'rojo' },
        ],
        reparto: {
            titulo: 'Quién tiene más',
            formato: (v: number) => `${v} pts`,
            partes: clientes.slice(0, 6).map((c, i) => ({ nombre: c.nombre, valor: c.puntos, color: COLORES[i] })),
        },
    };

    const columnas = [
        {
            key: 'nombre',
            label: 'Cliente',
            getSearchValue: (c: Cliente) => `${c.nombre} ${c.telefono ?? ''} ${c.num_doc ?? ''}`,
            render: (c: Cliente) => (
                <div className="whitespace-nowrap">
                    <p className="font-medium text-warm-900">{c.nombre}</p>
                    <p className="text-xs text-warm-500">{[c.telefono, c.num_doc].filter(Boolean).join(' · ')}</p>
                </div>
            ),
        },
        {
            key: 'puntos',
            label: 'Puntos',
            align: 'right',
            render: (c: Cliente) => <span className="font-semibold">{c.puntos}</span>,
        },
        {
            key: 'vale',
            label: 'Valen',
            align: 'right',
            getSortValue: (c: Cliente) => c.puntos,
            render: (c: Cliente) => soles(c.puntos * valor),
        },
        {
            key: 'canje',
            label: 'Canje',
            render: (c: Cliente) =>
                canjeables(c) ? <Badge variant="green">Puede canjear</Badge> : <Badge variant="gray">Acumulando</Badge>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (c: Cliente) =>
                puede('puntos.movimiento') && (
                    <button
                        aria-label="Ajustar"
                        title="Ajustar puntos"
                        onClick={() => abrirAjuste(c)}
                        className={claseAccion('editar')}
                    >
                        <PlusCircle className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    return (
        <AppLayout title="Puntos de clientes">
            <Head title="Puntos de clientes" />
            <PageHeader
                title="Puntos de clientes"
                actions={
                    <div className="flex items-center gap-2">
                        {programa.activo ? (
                            <Badge variant="green">Programa encendido</Badge>
                        ) : (
                            <Badge variant="gray">Programa apagado</Badge>
                        )}
                        <Button variant="secondary" onClick={abrirPrograma}>
                            <Settings className="h-4 w-4" /> Programa
                        </Button>
                        {puede('puntos.movimiento') && (
                            <Button variant="secondary" onClick={() => abrirAjuste(null)}>
                                <PlusCircle className="h-4 w-4" /> Ajustar puntos
                            </Button>
                        )}
                    </div>
                }
            />

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={clientes} searchPlaceholder="Buscar cliente..." />
            </ConResumen>

            <Card title="Últimos movimientos" className="mt-4">
                {movimientos.length === 0 ? (
                    <p className="py-4 text-center text-sm text-warm-400">Todavía no hay movimientos.</p>
                ) : (
                    <div className="max-h-96 overflow-y-auto">
                        <table className="w-full text-sm">
                            <thead>
                                <tr className="text-left text-xs text-warm-500">
                                    <th className="pb-2 font-semibold">Fecha</th>
                                    <th className="pb-2 font-semibold">Cliente</th>
                                    <th className="pb-2 font-semibold">Movimiento</th>
                                    <th className="pb-2 text-right font-semibold">Puntos</th>
                                </tr>
                            </thead>
                            <tbody>
                                {movimientos.map((m) => (
                                    <tr key={m.id} className="border-t border-slate-100">
                                        <td className="py-1.5 whitespace-nowrap text-warm-600">
                                            {fecha(m.created_at)}
                                        </td>
                                        <td className="py-1.5 font-medium text-warm-900">{m.cliente?.nombre}</td>
                                        <td className="py-1.5 text-warm-600">
                                            {TIPOS[m.tipo]}
                                            {m.pedido_id && ` · pedido #${m.pedido_id}`}
                                            {m.nota && ` · ${m.nota}`}
                                            {m.user && <span className="text-warm-400"> · {m.user.name}</span>}
                                        </td>
                                        <td
                                            className={cn(
                                                'py-1.5 text-right font-semibold tabular-nums',
                                                m.puntos > 0 ? 'text-emerald-700' : 'text-rose-700',
                                            )}
                                        >
                                            {m.puntos > 0 ? '+' : ''}
                                            {m.puntos}
                                        </td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                )}
            </Card>

            <Modal
                open={configurando}
                onClose={() => setConfigurando(false)}
                title="Programa de puntos"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setConfigurando(false)}>
                            {puede('puntos.config') ? 'Cancelar' : 'Cerrar'}
                        </Button>
                        {puede('puntos.config') && (
                            <Button type="submit" form="form-programa" loading={config.processing}>
                                Guardar
                            </Button>
                        )}
                    </>
                }
            >
                <form id="form-programa" onSubmit={guardar} className="grid grid-cols-2 gap-3">
                    <label className="col-span-2 flex items-center gap-2 text-sm font-medium text-gray-700">
                        <input
                            type="checkbox"
                            checked={config.data.activo}
                            disabled={!puede('puntos.config')}
                            onChange={(e) => config.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Programa encendido
                    </label>
                    <Input
                        label="1 punto por cada (S/)"
                        type="number"
                        step="0.01"
                        min="0"
                        disabled={!puede('puntos.config')}
                        value={config.data.soles_por_punto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) =>
                            config.setData('soles_por_punto', e.target.value)
                        }
                        error={config.errors.soles_por_punto}
                    />
                    <Input
                        label="Cada punto vale (S/)"
                        type="number"
                        step="0.01"
                        min="0"
                        disabled={!puede('puntos.config')}
                        value={config.data.valor_punto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => config.setData('valor_punto', e.target.value)}
                        error={config.errors.valor_punto}
                    />
                    <Input
                        label="Se canjea desde (puntos)"
                        type="number"
                        min="1"
                        disabled={!puede('puntos.config')}
                        value={config.data.minimo_canje}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => config.setData('minimo_canje', e.target.value)}
                        error={config.errors.minimo_canje}
                    />
                </form>
                {Number(config.data.soles_por_punto) > 0 && Number(config.data.valor_punto) > 0 && (
                    <p className="mt-3 text-sm text-warm-600">
                        Por cada S/ 100 que gasta, el cliente se lleva{' '}
                        <strong>
                            {soles((100 / Number(config.data.soles_por_punto)) * Number(config.data.valor_punto))}
                        </strong>{' '}
                        para su próxima visita (
                        {((Number(config.data.valor_punto) / Number(config.data.soles_por_punto)) * 100).toFixed(1)}%).
                    </p>
                )}
            </Modal>

            <Modal
                open={ajustando}
                onClose={() => setAjustando(false)}
                title="Ajustar puntos"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAjustando(false)}>
                            Cancelar
                        </Button>
                        <Button
                            type="submit"
                            form="form-ajuste"
                            loading={ajuste.processing}
                            disabled={!ajuste.data.cliente_id}
                        >
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-ajuste" onSubmit={ajustar} className="grid gap-3">
                    <SearchSelect
                        label="Cliente"
                        value={ajuste.data.cliente_id}
                        placeholder="Busca por nombre, teléfono o documento…"
                        onChange={(id: number) => ajuste.setData('cliente_id', id ? Number(id) : '')}
                        options={todos.map((c) => ({
                            value: c.id,
                            label: c.nombre,
                            detalle: [c.telefono, c.num_doc, `${c.puntos} pts`].filter(Boolean).join(' · '),
                        }))}
                    />
                    <Input
                        label="Puntos (negativo para quitar)"
                        type="number"
                        placeholder="50 o -20"
                        value={ajuste.data.puntos}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => ajuste.setData('puntos', e.target.value)}
                        error={ajuste.errors.puntos}
                    />
                    <Input
                        label="Motivo"
                        placeholder="Cumpleaños, reclamo, corrección…"
                        value={ajuste.data.nota}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => ajuste.setData('nota', e.target.value)}
                        error={ajuste.errors.nota}
                    />
                </form>
            </Modal>
        </AppLayout>
    );
}

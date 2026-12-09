import { useForm } from '@inertiajs/react';
import { PackageX } from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import { Badge, Button, DataTable, Input, Modal } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cantidadTexto } from '@/lib/inventario';
import { usePermisos } from '@/lib/permisos';

export interface Lote {
    id: number;
    insumo_id: number;
    codigo: string | null;
    vence_en: string | null;
    cantidad_inicial: string;
    cantidad: string;
    created_at: string;
    insumo?: { nombre: string; unidad: string } | null;
}

/** Días que faltan para que venza (negativo si ya venció); null si no vence. */
export const diasParaVencer = (lote: Lote, hoy: string) =>
    lote.vence_en ? Math.round((Date.parse(lote.vence_en) - Date.parse(hoy)) / 86400000) : null;

export function EstadoLote({ dias, porVencer }: { dias: number | null; porVencer: number }) {
    if (dias === null) return <span className="text-warm-400">No vence</span>;
    if (dias < 0) return <Badge variant="red">Vencido hace {-dias} d</Badge>;
    if (dias === 0) return <Badge variant="red">Vence hoy</Badge>;
    if (dias <= porVencer) return <Badge variant="amber">Vence en {dias} d</Badge>;
    return <Badge variant="green">{dias} días</Badge>;
}

const fecha = (s: string) => new Date(`${s}T00:00:00`).toLocaleDateString('es-PE');

export default function Lotes({ lotes, hoy, porVencer }: { lotes: Lote[]; hoy: string; porVencer: number }) {
    const puede = usePermisos();
    const [baja, setBaja] = useState<Lote | null>(null);
    const form = useForm({ motivo: '' });

    function darDeBaja(e: FormEvent) {
        e.preventDefault();
        if (!baja) return;
        form.post(`/lotes/${baja.id}/baja`, { preserveScroll: true, onSuccess: () => setBaja(null) });
    }

    const columnas = [
        {
            key: 'insumo',
            label: 'Insumo',
            getSearchValue: (l: Lote) => l.insumo?.nombre ?? '',
            render: (l: Lote) => (
                <span className="font-medium whitespace-nowrap text-warm-900">{l.insumo?.nombre}</span>
            ),
        },
        { key: 'codigo', label: 'Lote', render: (l: Lote) => l.codigo ?? '—' },
        {
            key: 'vence_en',
            label: 'Vence',
            getSortValue: (l: Lote) => l.vence_en ?? '9999',
            render: (l: Lote) => <span className="whitespace-nowrap">{l.vence_en ? fecha(l.vence_en) : '—'}</span>,
        },
        {
            key: 'estado',
            label: 'Estado',
            getSortValue: (l: Lote) => diasParaVencer(l, hoy) ?? 99999,
            render: (l: Lote) => <EstadoLote dias={diasParaVencer(l, hoy)} porVencer={porVencer} />,
        },
        {
            key: 'cantidad',
            label: 'Queda',
            align: 'right',
            render: (l: Lote) => (
                <span className="whitespace-nowrap">
                    {cantidadTexto(l.cantidad)} de {cantidadTexto(l.cantidad_inicial)} {l.insumo?.unidad}
                </span>
            ),
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (l: Lote) =>
                puede('stock.movimiento') && (
                    <button
                        aria-label="Dar de baja"
                        title="Dar de baja (merma)"
                        onClick={() => {
                            form.reset();
                            form.clearErrors();
                            form.setData('motivo', (diasParaVencer(l, hoy) ?? 1) < 0 ? 'Vencido' : '');
                            setBaja(l);
                        }}
                        className={claseAccion('eliminar')}
                    >
                        <PackageX className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    return (
        <>
            <DataTable columns={columnas} rows={lotes} searchPlaceholder="Buscar lotes..." />
            <Modal
                open={baja !== null}
                onClose={() => setBaja(null)}
                title="Dar de baja el lote"
                size="sm"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setBaja(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" type="submit" form="form-baja" loading={form.processing}>
                            Dar de baja
                        </Button>
                    </>
                }
            >
                <form id="form-baja" onSubmit={darDeBaja} className="space-y-3">
                    <p className="text-sm text-warm-600">
                        Sale del stock lo que queda:{' '}
                        <strong>
                            {cantidadTexto(baja?.cantidad ?? 0)} {baja?.insumo?.unidad}
                        </strong>{' '}
                        de {baja?.insumo?.nombre}. Queda en el kardex como merma.
                    </p>
                    <Input
                        label="Motivo"
                        placeholder="Vencido, malogrado, se cayó…"
                        value={form.data.motivo}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => form.setData('motivo', e.target.value)}
                        error={form.errors.motivo}
                        autoFocus
                    />
                </form>
            </Modal>
        </>
    );
}

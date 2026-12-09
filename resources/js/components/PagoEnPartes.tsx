import { Plus, Split, Trash2 } from 'lucide-react';
import type { ChangeEvent } from 'react';
import FuentePago, { fuente, type CuentaPago } from '@/components/FuentePago';
import { Input, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { METODOS, soles } from '@/lib/compras';

export interface Parte {
    metodo: string;
    monto: string;
    desde_caja: boolean;
    cuenta_id: number | '';
    operacion: string;
}

/** Los campos de pago de un formulario: un solo método o, con partes, varios. */
export interface DatosPago {
    metodo: string;
    desde_caja: boolean;
    cuenta_id: number | '';
    operacion: string;
    partes: Parte[];
}

export const parteNueva = (metodo: string, monto = ''): Parte => ({
    metodo,
    monto,
    desde_caja: false,
    cuenta_id: '',
    operacion: '',
});

const MAX_PARTES = 5;
const cent = (v: string | number) => Math.round(Number(v || 0) * 100);

/**
 * Con qué se paga: un método (con su caja o cuenta) o, al dividirlo, varias partes que suman el
 * total, como parte en efectivo de la caja y parte por transferencia.
 */
export default function PagoEnPartes({
    datos,
    onCambiar,
    total,
    metodos,
    cajaAbierta,
    cuentas,
    errores,
    className = 'col-span-2',
}: {
    datos: DatosPago;
    onCambiar: (cambio: Partial<DatosPago>) => void;
    total: number;
    metodos: string[];
    cajaAbierta: boolean;
    cuentas: CuentaPago[];
    errores: Record<string, string>;
    className?: string;
}) {
    const opciones = metodos.map((m) => ({ value: m, label: METODOS[m] ?? m }));

    if (datos.partes.length === 0) {
        return (
            <div className={cn(className, 'grid gap-3 sm:grid-cols-2')}>
                <Select
                    label="Pagado con"
                    icon={null}
                    value={datos.metodo}
                    onChange={(e: ChangeEvent<HTMLSelectElement>) => onCambiar({ metodo: e.target.value })}
                    error={errores.metodo}
                    options={opciones}
                />
                <FuentePago
                    className={datos.metodo === 'efectivo' ? 'sm:mt-7' : 'sm:col-span-2'}
                    metodo={datos.metodo}
                    cajaAbierta={cajaAbierta}
                    cuentas={cuentas}
                    desdeCaja={datos.desde_caja}
                    cuentaId={datos.cuenta_id}
                    operacion={datos.operacion}
                    onCaja={(v) => onCambiar({ desde_caja: v })}
                    onCuenta={(v) => onCambiar({ cuenta_id: v })}
                    onOperacion={(v) => onCambiar({ operacion: v })}
                    errorOperacion={errores.operacion}
                    error={errores.desde_caja ?? errores.cuenta_id}
                />
                <button
                    type="button"
                    onClick={() =>
                        onCambiar({
                            partes: [
                                {
                                    ...parteNueva(datos.metodo, ''),
                                    desde_caja: datos.desde_caja,
                                    cuenta_id: datos.cuenta_id,
                                },
                                parteNueva(datos.metodo === 'efectivo' ? 'transferencia' : 'efectivo'),
                            ],
                        })
                    }
                    className="inline-flex w-fit cursor-pointer items-center gap-1.5 text-xs font-semibold text-primary-700 hover:underline sm:col-span-2"
                >
                    <Split className="h-3.5 w-3.5" /> Pagar con varios métodos
                </button>
            </div>
        );
    }

    const cambiar = (i: number, cambio: Partial<Parte>) =>
        onCambiar({ partes: datos.partes.map((p, k) => (k === i ? { ...p, ...cambio } : p)) });
    const quitar = (i: number) => {
        const quedan = datos.partes.filter((_, k) => k !== i);
        if (quedan.length > 1) return onCambiar({ partes: quedan });
        const [p] = quedan;
        onCambiar({
            partes: [],
            metodo: p.metodo,
            desde_caja: p.desde_caja,
            cuenta_id: p.cuenta_id,
            operacion: p.operacion,
        });
    };
    const suma = datos.partes.reduce((t, p) => t + cent(p.monto), 0);
    const falta = cent(total) - suma;

    return (
        <div className={cn(className, 'space-y-2')}>
            {errores.pagos && <p className="text-sm text-red-600">{errores.pagos}</p>}
            {datos.partes.map((p, i) => (
                <div key={i} className="rounded-xl border border-slate-200 p-3">
                    <div className="grid grid-cols-[1fr_8rem_auto] items-end gap-2">
                        <Select
                            label={`Parte ${i + 1}`}
                            icon={null}
                            value={p.metodo}
                            onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                cambiar(i, { metodo: e.target.value, desde_caja: false, cuenta_id: '', operacion: '' })
                            }
                            error={errores[`pagos.${i}.metodo`]}
                            options={opciones}
                        />
                        <Input
                            label="Monto"
                            type="number"
                            step="0.01"
                            min="0"
                            placeholder={falta > 0 ? (falta / 100).toFixed(2) : ''}
                            value={p.monto}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => cambiar(i, { monto: e.target.value })}
                            error={errores[`pagos.${i}.monto`]}
                        />
                        <button
                            type="button"
                            aria-label="Quitar parte"
                            onClick={() => quitar(i)}
                            className="mb-1.5 cursor-pointer rounded p-1.5 text-slate-400 hover:bg-red-50 hover:text-red-600"
                        >
                            <Trash2 className="h-4 w-4" />
                        </button>
                    </div>
                    <FuentePago
                        className="mt-2"
                        metodo={p.metodo}
                        cajaAbierta={cajaAbierta}
                        cuentas={cuentas}
                        desdeCaja={p.desde_caja}
                        cuentaId={p.cuenta_id}
                        operacion={p.operacion}
                        onCaja={(v) => cambiar(i, { desde_caja: v })}
                        onCuenta={(v) => cambiar(i, { cuenta_id: v })}
                        onOperacion={(v) => cambiar(i, { operacion: v })}
                        errorOperacion={errores[`pagos.${i}.operacion`]}
                        error={errores[`pagos.${i}.desde_caja`] ?? errores[`pagos.${i}.cuenta_id`]}
                    />
                </div>
            ))}
            <div className="flex items-center justify-between gap-2 text-sm">
                {datos.partes.length < MAX_PARTES ? (
                    <button
                        type="button"
                        onClick={() =>
                            onCambiar({
                                partes: [
                                    ...datos.partes,
                                    parteNueva('efectivo', falta > 0 ? (falta / 100).toFixed(2) : ''),
                                ],
                            })
                        }
                        className="inline-flex cursor-pointer items-center gap-1 text-xs font-semibold text-primary-700 hover:underline"
                    >
                        <Plus className="h-3.5 w-3.5" /> Otro método
                    </button>
                ) : (
                    <span />
                )}
                <span className={cn('font-semibold', falta === 0 ? 'text-emerald-700' : 'text-amber-700')}>
                    {soles(suma / 100)} de {soles(total)}
                    {falta !== 0 && ` · ${falta > 0 ? 'faltan' : 'sobran'} ${soles(Math.abs(falta) / 100)}`}
                </span>
            </div>
        </div>
    );
}

/** Lo que se manda al servidor: el método y su fuente, o las partes en pagos. */
export function pagoParaEnviar(d: DatosPago, cajaAbierta: boolean) {
    if (d.partes.length === 0) {
        return {
            metodo: d.metodo,
            ...fuente(d.metodo, cajaAbierta, d.desde_caja, d.cuenta_id, d.operacion),
            pagos: [],
        };
    }

    return {
        metodo: d.partes[0].metodo,
        desde_caja: false,
        cuenta_id: null,
        operacion: null,
        pagos: d.partes.map((p) => ({
            metodo: p.metodo,
            monto: p.monto || '0',
            ...fuente(p.metodo, cajaAbierta, p.desde_caja, p.cuenta_id, p.operacion),
        })),
    };
}

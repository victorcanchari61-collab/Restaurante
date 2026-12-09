import type { ChangeEvent } from 'react';
import { Input, Select } from '@/components/ui';
import { cn } from '@/components/ui/cn';

export interface CuentaPago {
    id: number;
    nombre: string;
}

/**
 * De dónde sale un pago: en efectivo, de la caja abierta; con otro método, de una cuenta
 * bancaria, con su N° de operación. Sin elegir nada, solo se registra el pago.
 */
export default function FuentePago({
    metodo,
    cajaAbierta,
    cuentas,
    desdeCaja,
    cuentaId,
    operacion,
    onCaja,
    onCuenta,
    onOperacion,
    error,
    errorOperacion,
    className,
}: {
    metodo: string | null;
    cajaAbierta: boolean;
    cuentas: CuentaPago[];
    desdeCaja: boolean;
    cuentaId: number | '';
    operacion: string;
    onCaja: (v: boolean) => void;
    onCuenta: (v: number | '') => void;
    onOperacion: (v: string) => void;
    error?: string;
    errorOperacion?: string;
    className?: string;
}) {
    if (!metodo) return null;

    if (metodo === 'efectivo') {
        return (
            <div className={className}>
                <label
                    className={cn('flex items-center gap-2 text-sm text-gray-700', !cajaAbierta && 'opacity-50')}
                    title={cajaAbierta ? '' : 'No hay caja abierta en esta sucursal'}
                >
                    <input
                        type="checkbox"
                        disabled={!cajaAbierta}
                        checked={cajaAbierta && desdeCaja}
                        onChange={(e) => onCaja(e.target.checked)}
                        className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                    />
                    Sale del efectivo de la caja
                </label>
                {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
            </div>
        );
    }

    if (cuentas.length === 0) return null;

    return (
        <div className={cn('grid gap-3', cuentaId !== '' && 'sm:grid-cols-2', className)}>
            <Select
                label="Sale de la cuenta"
                icon={null}
                opcional
                value={cuentaId}
                onChange={(e: ChangeEvent<HTMLSelectElement>) => onCuenta(e.target.value ? Number(e.target.value) : '')}
                error={error}
                options={[{ value: '', label: 'Ninguna' }, ...cuentas.map((c) => ({ value: c.id, label: c.nombre }))]}
            />
            {cuentaId !== '' && (
                <Input
                    label="N° de operación"
                    maxLength={40}
                    value={operacion}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => onOperacion(e.target.value)}
                    error={errorOperacion}
                />
            )}
        </div>
    );
}

/** Lo que se manda al servidor según el método: la caja solo con efectivo, la cuenta (y su operación) solo sin él. */
export function fuente(
    metodo: string | null,
    cajaAbierta: boolean,
    desdeCaja: boolean,
    cuentaId: number | '',
    operacion: string,
) {
    const cuenta = metodo && metodo !== 'efectivo' && cuentaId ? cuentaId : null;
    return {
        desde_caja: metodo === 'efectivo' && cajaAbierta && desdeCaja,
        cuenta_id: cuenta,
        operacion: cuenta ? operacion : null,
    };
}

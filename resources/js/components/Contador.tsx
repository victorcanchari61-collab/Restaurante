import { Minus, Plus } from 'lucide-react';
import type { ReactNode } from 'react';

/** Un número con botones de menos y más (adultos, niños…). */
export default function Contador({
    etiqueta,
    icono,
    valor,
    minimo = 0,
    maximo = 50,
    onCambiar,
}: {
    etiqueta: string;
    icono?: ReactNode;
    valor: number;
    minimo?: number;
    maximo?: number;
    onCambiar: (valor: number) => void;
}) {
    return (
        <div className="flex items-center justify-between rounded-xl border border-slate-200 bg-white px-3 py-2">
            <span className="flex items-center gap-2 text-sm font-medium text-slate-700">
                {icono} {etiqueta}
            </span>
            <span className="flex items-center gap-1">
                <button
                    type="button"
                    aria-label={`${etiqueta}: uno menos`}
                    disabled={valor <= minimo}
                    onClick={() => onCambiar(valor - 1)}
                    className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border border-slate-200 text-slate-600 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                >
                    <Minus className="h-4 w-4" />
                </button>
                <span className="w-8 text-center text-lg font-bold tabular-nums">{valor}</span>
                <button
                    type="button"
                    aria-label={`${etiqueta}: uno más`}
                    disabled={valor >= maximo}
                    onClick={() => onCambiar(valor + 1)}
                    className="flex h-8 w-8 cursor-pointer items-center justify-center rounded-lg border border-slate-200 text-slate-600 hover:bg-slate-50 disabled:cursor-not-allowed disabled:opacity-40"
                >
                    <Plus className="h-4 w-4" />
                </button>
            </span>
        </div>
    );
}

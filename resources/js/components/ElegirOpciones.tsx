import { Check } from 'lucide-react';
import type { ReactNode } from 'react';
import { cn } from '@/components/ui/cn';
import { minimoAElegir, type Elegido, type OpcionElegible, type PlatoElegible } from '@/lib/modificadores';

interface Props {
    plato: PlatoElegible;
    elegido: Elegido;
    onChange: (elegido: Elegido) => void;
    /** Color de lo marcado: el del POS o el rosa de la carta pública. */
    tono?: 'primary' | 'rose';
}

const soles = (n: number) => `S/ ${n.toFixed(2)}`;

/** Los grupos de un plato para elegir: un plato por grupo del combo y las opciones de cada modificador. */
export default function ElegirOpciones({ plato, elegido, onChange, tono = 'primary' }: Props) {
    function alternar(lista: number[], grupo: number[], id: number, maximo: number) {
        if (lista.includes(id)) return lista.filter((x) => x !== id);
        if (maximo === 1) return [...lista.filter((x) => !grupo.includes(x)), id];
        const marcadas = lista.filter((x) => grupo.includes(x)).length;
        return marcadas >= maximo ? lista : [...lista, id];
    }

    return (
        <div className="space-y-4">
            {plato.combo.map((g) => {
                const ids = g.platos.map((x) => x.id);
                return (
                    <Grupo key={`combo-${g.nombre}`} titulo={g.nombre} regla="Elige 1" requerido>
                        {g.platos.map((x) => (
                            <Opcion
                                key={x.id}
                                opcion={x}
                                tono={tono}
                                marcada={elegido.componentes.includes(x.id)}
                                onClick={() =>
                                    onChange({ ...elegido, componentes: alternar(elegido.componentes, ids, x.id, 1) })
                                }
                            />
                        ))}
                    </Grupo>
                );
            })}
            {plato.modificadores.map((m) => {
                const ids = m.opciones.map((o) => o.id);
                const minimo = minimoAElegir(m);
                const regla =
                    m.maximo === 1 ? 'Elige 1' : minimo > 0 ? `Elige de ${minimo} a ${m.maximo}` : `Hasta ${m.maximo}`;
                return (
                    <Grupo key={m.id} titulo={m.nombre} regla={regla} requerido={m.obligatorio}>
                        {m.opciones.map((o) => (
                            <Opcion
                                key={o.id}
                                opcion={o}
                                tono={tono}
                                marcada={elegido.opciones.includes(o.id)}
                                onClick={() =>
                                    onChange({ ...elegido, opciones: alternar(elegido.opciones, ids, o.id, m.maximo) })
                                }
                            />
                        ))}
                    </Grupo>
                );
            })}
        </div>
    );
}

function Grupo({
    titulo,
    regla,
    requerido,
    children,
}: {
    titulo: string;
    regla: string;
    requerido: boolean;
    children: ReactNode;
}) {
    return (
        <fieldset>
            <legend className="mb-1.5 flex w-full items-center justify-between gap-2">
                <span className="text-sm font-bold text-slate-900">{titulo}</span>
                <span
                    className={cn(
                        'rounded-full px-2 py-0.5 text-[11px] font-semibold',
                        requerido ? 'bg-amber-100 text-amber-800' : 'bg-slate-100 text-slate-500',
                    )}
                >
                    {regla}
                    {requerido ? ' · obligatorio' : ''}
                </span>
            </legend>
            <div className="grid gap-1.5 sm:grid-cols-2">{children}</div>
        </fieldset>
    );
}

function Opcion({
    opcion,
    marcada,
    tono,
    onClick,
}: {
    opcion: OpcionElegible;
    marcada: boolean;
    tono: 'primary' | 'rose';
    onClick: () => void;
}) {
    const precio = Number(opcion.precio);
    return (
        <button
            type="button"
            aria-pressed={marcada}
            onClick={onClick}
            className={cn(
                'flex cursor-pointer items-center gap-2 rounded-xl border px-3 py-2 text-left text-sm transition',
                marcada
                    ? tono === 'rose'
                        ? 'border-rose-500 bg-rose-50 font-semibold text-rose-800'
                        : 'border-primary-500 bg-primary-600/5 font-semibold text-primary-800'
                    : 'border-slate-200 bg-white text-slate-700 hover:border-slate-300',
            )}
        >
            <span
                className={cn(
                    'flex h-4 w-4 shrink-0 items-center justify-center rounded border',
                    marcada
                        ? tono === 'rose'
                            ? 'border-rose-600 bg-rose-600 text-white'
                            : 'border-primary-600 bg-primary-600 text-white'
                        : 'border-slate-300',
                )}
            >
                {marcada && <Check className="h-3 w-3" />}
            </span>
            <span className="min-w-0 flex-1">{opcion.nombre}</span>
            {precio > 0 && <span className="shrink-0 text-xs text-slate-500">+{soles(precio)}</span>}
        </button>
    );
}

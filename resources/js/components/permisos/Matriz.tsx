import { ChevronDown } from 'lucide-react';
import { useState } from 'react';
import { Badge } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { navGroups } from '@/config/navigation';
import { permiso, VER, type Accion, type Pantalla } from './catalogo';

/**
 * Los permisos ordenados como el menú: un bloque plegable por módulo y, dentro, una fila por pantalla
 * con sus acciones. La usan las dos preguntas de Accesos: qué hace un rol y qué le falta a una persona.
 */
export default function Matriz({
    catalogo,
    acciones,
    marcado,
    fija,
    onToggle,
    onMarcar,
    filtro = '',
}: {
    catalogo: Pantalla[];
    acciones: Accion[];
    marcado: (p: string) => boolean;
    /** Lo que ya tiene y aquí no se toca, con el porqué: se ve en gris. */
    fija?: (p: string) => string | undefined;
    onToggle?: (pantalla: Pantalla, accion: string) => void;
    /** "Marcar / Quitar" por pantalla y "Marcar todo" por módulo. Sin esto no se muestran. */
    onMarcar?: (pantallas: Pantalla[], si: boolean) => void;
    filtro?: string;
}) {
    const [cerrados, setCerrados] = useState<string[]>([]);
    const buscado = filtro.trim().toLowerCase();

    const modulos = navGroups
        .map((g) => ({
            grupo: g,
            pantallas: catalogo.filter(
                (s) => s.modulo === g.label && (!buscado || s.nombre.toLowerCase().includes(buscado)),
            ),
        }))
        .filter((m) => m.pantallas.length > 0);

    if (modulos.length === 0) {
        return <p className="py-6 text-center text-sm text-gray-500">Ninguna pantalla se llama así.</p>;
    }

    const tiene = (p: string) => marcado(p) || fija?.(p) !== undefined;
    const entra = (s: Pantalla) => tiene(permiso(s.clave, s.acciones.includes(VER) ? VER : s.acciones[0]));

    return (
        <div className="space-y-3">
            {modulos.map(({ grupo, pantallas }) => {
                const Icono = grupo.icon;
                const abierto = buscado !== '' || !cerrados.includes(grupo.id);
                const visibles = pantallas.filter(entra).length;
                const completo = pantallas.every((s) => s.acciones.every((a) => tiene(permiso(s.clave, a))));
                // Solo las columnas que existen en este módulo: las demás serían una fila de puntos.
                const columnas = acciones.filter((a) => pantallas.some((s) => s.acciones.includes(a.clave)));

                return (
                    <div
                        key={grupo.id}
                        data-sys={grupo.sys}
                        className="overflow-hidden rounded-xl border border-gray-200 bg-white"
                    >
                        <div className="flex items-center gap-2 bg-gray-50 px-3 py-2">
                            <button
                                type="button"
                                aria-expanded={abierto}
                                onClick={() =>
                                    setCerrados((prev) =>
                                        prev.includes(grupo.id)
                                            ? prev.filter((g) => g !== grupo.id)
                                            : [...prev, grupo.id],
                                    )
                                }
                                className="flex flex-1 cursor-pointer items-center gap-2 text-left"
                            >
                                <ChevronDown
                                    className={cn('h-4 w-4 shrink-0 transition-transform', !abierto && '-rotate-90')}
                                />
                                <Icono className="h-4 w-4 text-primary-600" />
                                <span className="font-semibold text-warm-900">{grupo.label}</span>
                                <span className="text-xs text-gray-500">
                                    {visibles} de {pantallas.length}
                                </span>
                                {visibles === 0 && <Badge>sin acceso</Badge>}
                            </button>
                            {onMarcar && (
                                <button
                                    type="button"
                                    onClick={() => onMarcar(pantallas, !completo)}
                                    className="cursor-pointer text-xs font-semibold text-primary-700 hover:underline"
                                >
                                    {completo ? 'Quitar todo' : 'Marcar todo'}
                                </button>
                            )}
                        </div>

                        {abierto && (
                            <div className="overflow-x-auto">
                                <table className="w-full border-collapse text-sm">
                                    <thead>
                                        <tr className="border-b border-gray-200">
                                            <th className="py-2 pr-3 pl-3 text-left text-[11px] font-semibold tracking-wider text-gray-500 uppercase">
                                                Pantalla
                                            </th>
                                            {columnas.map((a) => (
                                                <th
                                                    key={a.clave}
                                                    className="w-[84px] px-1 py-2 text-center text-[11px] font-semibold tracking-wider text-gray-500 uppercase"
                                                >
                                                    {a.nombre}
                                                </th>
                                            ))}
                                            {onMarcar && (
                                                <th className="w-20 px-2 py-2 text-center text-[11px] font-semibold tracking-wider text-gray-500 uppercase">
                                                    Todo
                                                </th>
                                            )}
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {pantallas.map((s) => {
                                            const lleno = s.acciones.every((a) => tiene(permiso(s.clave, a)));
                                            return (
                                                <tr
                                                    key={s.clave}
                                                    className="border-b border-gray-100 last:border-b-0 hover:bg-gray-50"
                                                >
                                                    <td className="py-2 pr-3 pl-3 font-medium whitespace-nowrap text-warm-900">
                                                        {s.nombre}
                                                    </td>
                                                    {columnas.map((a) => {
                                                        // Un punto, no una casilla apagada: esa acción no existe en esta pantalla.
                                                        if (!s.acciones.includes(a.clave)) {
                                                            return (
                                                                <td
                                                                    key={a.clave}
                                                                    className="px-1 py-2 text-center text-gray-300"
                                                                >
                                                                    ·
                                                                </td>
                                                            );
                                                        }
                                                        const p = permiso(s.clave, a.clave);
                                                        const porque = fija?.(p);
                                                        const apagada = porque !== undefined || !onToggle;
                                                        return (
                                                            <td
                                                                key={a.clave}
                                                                className="px-1 py-2 text-center"
                                                                title={porque}
                                                            >
                                                                <input
                                                                    type="checkbox"
                                                                    checked={tiene(p)}
                                                                    disabled={apagada}
                                                                    onChange={() => onToggle?.(s, a.clave)}
                                                                    aria-label={`${a.nombre} en ${s.nombre}`}
                                                                    className={cn(
                                                                        'h-4 w-4 rounded border-gray-300 accent-primary-600',
                                                                        apagada
                                                                            ? 'cursor-not-allowed opacity-50'
                                                                            : 'cursor-pointer',
                                                                    )}
                                                                />
                                                            </td>
                                                        );
                                                    })}
                                                    {onMarcar && (
                                                        <td className="px-2 py-2 text-center">
                                                            <button
                                                                type="button"
                                                                onClick={() => onMarcar([s], !lleno)}
                                                                className="cursor-pointer text-xs font-semibold text-primary-700 hover:underline"
                                                            >
                                                                {lleno ? 'Quitar' : 'Marcar'}
                                                            </button>
                                                        </td>
                                                    )}
                                                </tr>
                                            );
                                        })}
                                    </tbody>
                                </table>
                            </div>
                        )}
                    </div>
                );
            })}
        </div>
    );
}

/**
 * Marca o desmarca respetando que sin "Ver" no se entra a la pantalla: marcar cualquier acción
 * marca Ver, y quitar Ver quita todas las de esa pantalla. `puede` dice qué se deja tocar.
 */
export function alternar(marcadas: Set<string>, s: Pantalla, accion: string, puede: (p: string) => boolean) {
    const siguiente = new Set(marcadas);
    const poner = (p: string, si: boolean) => {
        if (!puede(p)) return;
        if (si) siguiente.add(p);
        else siguiente.delete(p);
    };
    const p = permiso(s.clave, accion);
    const si = !siguiente.has(p);
    poner(p, si);
    if (accion === VER && !si) s.acciones.forEach((a) => poner(permiso(s.clave, a), false));
    if (accion !== VER && si && s.acciones.includes(VER)) poner(permiso(s.clave, VER), true);
    return siguiente;
}

export function marcarVarias(marcadas: Set<string>, pantallas: Pantalla[], si: boolean, puede: (p: string) => boolean) {
    const siguiente = new Set(marcadas);
    pantallas.forEach((s) =>
        s.acciones.forEach((a) => {
            const p = permiso(s.clave, a);
            if (!puede(p)) return;
            if (si) siguiente.add(p);
            else siguiente.delete(p);
        }),
    );
    return siguiente;
}

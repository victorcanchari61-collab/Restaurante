import { BarChart3, Check, ChevronLeft, ChevronRight, Clock, Lock, Truck, type LucideIcon } from 'lucide-react';
import { Badge } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { navigation } from '@/config/navigation';
import type { Accion, Pantalla } from './catalogo';

interface Vista {
    label: string;
    icon: LucideIcon;
    to: string;
    permiso?: string;
}

interface Grupo {
    label: string;
    icon: LucideIcon;
    sys?: string;
    children?: Vista[];
}

// Módulos que aún no tienen vistas en el menú, y pantallas que viven dentro de otra.
const EXTRA: Record<string, { icon: LucideIcon; sys: string }> = {
    Compras: { icon: Truck, sys: 'compras' },
    Reportes: { icon: BarChart3, sys: 'reportes' },
};
const DENTRO_DE: Record<string, string> = { categoria: 'producto', area: 'mesa' };

/**
 * Los permisos ordenados como el menú: primero los módulos y, al entrar a uno, sus pantallas con
 * cada acción. Lo que ya tienes sale en verde, lo que pediste en ámbar y lo demás se elige para pedirlo.
 */
export default function ModulosPermisos({
    catalogo,
    acciones,
    tiene,
    pedidos,
    modulo,
    onModulo,
    elegido,
    onElegir,
}: {
    catalogo: Pantalla[];
    acciones: Accion[];
    tiene: string[];
    pedidos: string[];
    modulo: string | null;
    onModulo: (m: string | null) => void;
    elegido: string;
    onElegir: (permiso: string) => void;
}) {
    const grupos = navigation as unknown as Grupo[];
    const vistas = grupos.flatMap((g) => g.children ?? []);
    const nombreAccion = Object.fromEntries(acciones.map((a) => [a.clave, a.nombre]));
    const vistaDe = (clave: string) => vistas.find((v) => v.permiso?.startsWith(`${DENTRO_DE[clave] ?? clave}.`));

    const modulos = [...new Set(catalogo.map((p) => p.modulo))].map((nombre) => {
        const grupo = grupos.find((g) => g.label === nombre);
        const pantallas = catalogo.filter((p) => p.modulo === nombre);
        const total = pantallas.reduce((s, p) => s + p.acciones.length, 0);
        const propias = pantallas.reduce(
            (s, p) => s + p.acciones.filter((a) => tiene.includes(`${p.clave}.${a}`)).length,
            0,
        );
        return {
            nombre,
            icon: grupo?.icon ?? EXTRA[nombre]?.icon ?? Lock,
            sys: grupo?.sys ?? EXTRA[nombre]?.sys ?? 'brand',
            pantallas,
            total,
            propias,
        };
    });
    const abierto = modulos.find((m) => m.nombre === modulo);

    if (!abierto) {
        return (
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                {modulos.map(({ nombre, icon: Icon, sys, total, propias }, i) => (
                    <button
                        key={nombre}
                        type="button"
                        data-sys={sys}
                        onClick={() => onModulo(nombre)}
                        style={{ animationDelay: `${i * 35}ms` }}
                        className="animate-subir group flex cursor-pointer flex-col items-start gap-2.5 rounded-xl border border-slate-200 p-3.5 text-left transition hover:-translate-y-0.5 hover:border-primary-300 hover:shadow-md"
                    >
                        <span className="sys-gradient grid size-10 place-items-center rounded-xl text-white">
                            <Icon size={19} />
                        </span>
                        <span className="text-sm font-semibold text-warm-900">{nombre}</span>
                        <span className="h-1.5 w-full overflow-hidden rounded-full bg-field">
                            <span
                                className="sys-gradient animate-crecer block h-full origin-left rounded-full"
                                style={{ width: `${total ? (propias / total) * 100 : 0}%` }}
                            />
                        </span>
                        <span className="flex w-full items-center text-xs text-warm-500">
                            {propias === total ? 'Todo permitido' : `${propias} de ${total} permisos`}
                            <ChevronRight className="ml-auto h-4 w-4 transition group-hover:translate-x-0.5" />
                        </span>
                    </button>
                ))}
            </div>
        );
    }

    return (
        <div className="space-y-3">
            <button
                type="button"
                onClick={() => onModulo(null)}
                className="inline-flex cursor-pointer items-center gap-1 text-sm font-semibold text-primary-700 hover:underline"
            >
                <ChevronLeft className="h-4 w-4" />
                Todos los módulos
            </button>
            {abierto.pantallas.map((p, i) => {
                const vista = vistaDe(p.clave);
                const Icono = vista?.icon ?? abierto.icon;
                return (
                    <div
                        key={p.clave}
                        style={{ animationDelay: `${i * 40}ms` }}
                        className="animate-subir rounded-xl border border-slate-200 p-3"
                    >
                        <div className="flex items-center gap-2">
                            <Icono className="h-4 w-4 text-primary-600" />
                            <span className="font-semibold text-warm-900">{p.nombre}</span>
                            {!vista && <Badge variant="gray">En construcción</Badge>}
                        </div>
                        <div className="mt-2 flex flex-wrap gap-1.5">
                            {p.acciones.map((a) => {
                                const permiso = `${p.clave}.${a}`;
                                const label = nombreAccion[a] ?? a;
                                if (tiene.includes(permiso)) {
                                    return (
                                        <span
                                            key={a}
                                            title="Ya lo tienes"
                                            className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700"
                                        >
                                            <Check className="h-3.5 w-3.5" />
                                            {label}
                                        </span>
                                    );
                                }
                                if (pedidos.includes(permiso)) {
                                    return (
                                        <span
                                            key={a}
                                            title="Ya lo pediste: espera respuesta"
                                            className="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-700"
                                        >
                                            <Clock className="h-3.5 w-3.5" />
                                            {label}
                                        </span>
                                    );
                                }
                                return (
                                    <button
                                        key={a}
                                        type="button"
                                        title="Elegir para pedirlo"
                                        onClick={() => onElegir(elegido === permiso ? '' : permiso)}
                                        className={cn(
                                            'inline-flex cursor-pointer items-center gap-1 rounded-full px-2.5 py-1 text-xs font-semibold transition',
                                            elegido === permiso
                                                ? 'bg-primary-600 text-white shadow-sm ring-2 ring-primary-200'
                                                : 'bg-slate-100 text-slate-600 hover:bg-primary-50 hover:text-primary-700',
                                        )}
                                    >
                                        <Lock className="h-3.5 w-3.5" />
                                        {label}
                                    </button>
                                );
                            })}
                        </div>
                    </div>
                );
            })}
        </div>
    );
}

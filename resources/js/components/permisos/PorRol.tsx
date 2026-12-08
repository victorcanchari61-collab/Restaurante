import { router, usePage } from '@inertiajs/react';
import { Search } from 'lucide-react';
import { useMemo, useState } from 'react';
import { Button } from '@/components/ui';
import type { SharedProps } from '@/types';
import { SUPER_ADMIN, type Accion, type Pantalla, type Rol } from './catalogo';
import Matriz, { alternar, marcarVarias } from './Matriz';
import SelectorRol from './SelectorRol';

export default function PorRol({
    roles,
    catalogo,
    acciones,
    rolId,
    onRol,
    editable,
}: {
    roles: Rol[];
    catalogo: Pantalla[];
    acciones: Accion[];
    rolId: number | undefined;
    onRol: (id: number) => void;
    editable: boolean;
}) {
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const rol = roles.find((r) => r.id === rolId);
    const guardados = useMemo(() => new Set(rol?.permissions?.map((p) => p.name) ?? []), [rol]);
    const [marcadas, setMarcadas] = useState<Set<string>>(guardados);
    const [filtro, setFiltro] = useState('');
    const [guardando, setGuardando] = useState(false);
    const propios = new Set(auth.permissions);

    const esSuper = rol?.name === SUPER_ADMIN;
    const puedeEditar = editable && !esSuper;
    const cambios = marcadas.size !== guardados.size || [...marcadas].some((p) => !guardados.has(p));

    // Nadie reparte lo que no tiene: lo que el rol ya tenía se puede quitar, lo nuevo debe ser propio.
    const puede = (p: string) => puedeEditar && (guardados.has(p) || propios.has(p) || marcadas.has(p));

    function elegir(id: number) {
        if (cambios && !window.confirm('Tienes cambios sin guardar. ¿Descartarlos?')) return;
        const otro = roles.find((r) => r.id === id);
        setMarcadas(new Set(otro?.permissions?.map((p) => p.name) ?? []));
        onRol(id);
    }

    function guardar() {
        if (!rol) return;
        setGuardando(true);
        router.put(
            `/accesos/${rol.id}`,
            { permisos: [...marcadas] },
            { preserveScroll: true, preserveState: true, onFinish: () => setGuardando(false) },
        );
    }

    return (
        <div className="space-y-3">
            <SelectorRol roles={roles} rolId={rolId} onRol={elegir} />

            {rol && (
                <div className="flex flex-wrap items-center gap-3 rounded-xl border border-gray-200 bg-white px-4 py-3">
                    <div className="min-w-0 flex-1">
                        <div className="font-semibold text-warm-900">{rol.name}</div>
                        <div className="text-xs text-gray-500">
                            {esSuper
                                ? 'Tiene todos los permisos del sistema, a cualquier hora; no se configura.'
                                : (rol.descripcion ?? `${rol.users_count ?? 0} usuario(s) con este rol.`)}
                        </div>
                    </div>
                    <label className="relative">
                        <Search className="pointer-events-none absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 text-gray-400" />
                        <input
                            value={filtro}
                            onChange={(e) => setFiltro(e.target.value)}
                            placeholder="Buscar pantalla..."
                            className="h-9 w-52 rounded-lg border border-gray-200 bg-gray-50 pr-3 pl-8 text-sm outline-none focus:border-primary-400 focus:bg-white"
                        />
                    </label>
                </div>
            )}

            {errors?.permisos && (
                <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{errors.permisos}</p>
            )}
            {cambios && (
                <div className="sticky top-2 z-10 flex items-center gap-3 rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800 shadow-sm">
                    <span className="flex-1">Hay cambios sin guardar.</span>
                    <Button size="sm" variant="secondary" onClick={() => setMarcadas(new Set(guardados))}>
                        Descartar
                    </Button>
                    <Button size="sm" onClick={guardar} loading={guardando}>
                        Guardar
                    </Button>
                </div>
            )}

            <Matriz
                catalogo={catalogo}
                acciones={acciones}
                filtro={filtro}
                marcado={(p) => esSuper || marcadas.has(p)}
                fija={(p) =>
                    esSuper
                        ? 'Super Admin lo tiene todo'
                        : puedeEditar && !puede(p)
                          ? 'No puedes dar un permiso que tú no tienes'
                          : undefined
                }
                onToggle={puedeEditar ? (s, a) => setMarcadas(alternar(marcadas, s, a, puede)) : undefined}
                onMarcar={puedeEditar ? (ps, si) => setMarcadas(marcarVarias(marcadas, ps, si, puede)) : undefined}
            />
            <p className="text-xs text-gray-500">
                Quitar <b>Ver</b> retira la pantalla completa; marcar cualquier otra acción activa <b>Ver</b>. Un{' '}
                <b>·</b> significa que esa acción no existe en esa pantalla.
            </p>
        </div>
    );
}

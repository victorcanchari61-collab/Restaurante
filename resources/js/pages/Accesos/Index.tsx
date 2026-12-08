import { Head, router, usePage } from '@inertiajs/react';
import { ChevronDown, IdCard, Save, Search, ShieldCheck } from 'lucide-react';
import { useMemo, useState } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, Button } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { navGroups } from '@/config/navigation';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';
import type { SharedProps } from '@/types';

interface Rol {
    id: number;
    name: string;
    descripcion: string | null;
    users_count?: number;
    permissions?: { id: number; name: string }[];
}

interface Pantalla {
    clave: string;
    nombre: string;
    modulo: string;
    acciones: string[];
}

interface Accion {
    clave: string;
    nombre: string;
}

const SUPER_ADMIN = 'Super Admin';
const VER = 'list';

const permiso = (pantalla: string, accion: string) => `${pantalla}.${accion}`;

function rolInicial(roles: Rol[]) {
    const pedido = Number(new URLSearchParams(window.location.search).get('rol'));
    return (roles.find((r) => r.id === pedido) ?? roles.find((r) => r.name !== SUPER_ADMIN) ?? roles[0])?.id;
}

export default function Index({
    roles,
    catalogo,
    acciones,
}: {
    roles: Rol[];
    catalogo: Pantalla[];
    acciones: Accion[];
}) {
    const puede = usePermisos();
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [rolId, setRolId] = useState(() => rolInicial(roles));
    const rol = roles.find((r) => r.id === rolId);
    const guardados = useMemo(() => new Set(rol?.permissions?.map((p) => p.name) ?? []), [rol]);
    const [marcadas, setMarcadas] = useState<Set<string>>(guardados);
    const [cerrados, setCerrados] = useState<string[]>([]);
    const [filtro, setFiltro] = useState('');
    const [guardando, setGuardando] = useState(false);

    const esSuper = rol?.name === SUPER_ADMIN;
    const editable = puede('acceso.edit') && !esSuper;
    const propios = new Set(auth.permissions);
    const cambios = marcadas.size !== guardados.size || [...marcadas].some((p) => !guardados.has(p));

    function elegir(id: number) {
        if (cambios && !window.confirm('Tienes cambios sin guardar. ¿Descartarlos?')) return;
        const otro = roles.find((r) => r.id === id);
        setRolId(id);
        setMarcadas(new Set(otro?.permissions?.map((p) => p.name) ?? []));
        window.history.replaceState(window.history.state, '', `/accesos?rol=${id}`);
    }

    // Nadie reparte lo que no tiene: lo que el rol ya tenía se puede quitar, lo nuevo debe ser propio.
    const bloqueado = (p: string) => !editable || (!guardados.has(p) && !propios.has(p));

    function poner(siguiente: Set<string>, p: string, si: boolean) {
        if (si && !bloqueado(p)) siguiente.add(p);
        if (!si && editable) siguiente.delete(p);
    }

    // Sin "Ver" no se entra a la pantalla: las otras acciones no tendrían dónde usarse.
    function alternar(pantalla: Pantalla, accion: string) {
        const siguiente = new Set(marcadas);
        const p = permiso(pantalla.clave, accion);
        const si = !siguiente.has(p);
        poner(siguiente, p, si);
        if (accion === VER && !si)
            pantalla.acciones.forEach((a) => poner(siguiente, permiso(pantalla.clave, a), false));
        if (accion !== VER && si && pantalla.acciones.includes(VER))
            poner(siguiente, permiso(pantalla.clave, VER), true);
        setMarcadas(siguiente);
    }

    function marcarTodas(pantallas: Pantalla[], si: boolean) {
        const siguiente = new Set(marcadas);
        pantallas.forEach((s) => s.acciones.forEach((a) => poner(siguiente, permiso(s.clave, a), si)));
        setMarcadas(siguiente);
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

    const buscado = filtro.trim().toLowerCase();
    const modulos = navGroups
        .map((g) => ({
            grupo: g,
            pantallas: catalogo.filter(
                (s) => s.modulo === g.label && (!buscado || s.nombre.toLowerCase().includes(buscado)),
            ),
        }))
        .filter((m) => m.pantallas.length > 0);

    const tiene = (p: string) => esSuper || marcadas.has(p);

    return (
        <AppLayout title="Accesos">
            <Head title="Accesos" />
            <PageHeader
                title="Accesos"
                actions={
                    editable && (
                        <Button onClick={guardar} loading={guardando} disabled={!cambios}>
                            <Save className="h-4 w-4" />
                            Guardar permisos
                        </Button>
                    )
                }
            />

            <div className="grid gap-4 lg:grid-cols-[260px_1fr]">
                <aside className="space-y-1.5">
                    <p className="px-1 text-xs font-semibold tracking-wider text-gray-500 uppercase">Roles</p>
                    {roles.map((r) => (
                        <button
                            key={r.id}
                            type="button"
                            onClick={() => elegir(r.id)}
                            className={cn(
                                'flex w-full cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 text-left text-sm transition-colors',
                                r.id === rolId
                                    ? 'border-primary-600 bg-primary-50 text-primary-800'
                                    : 'border-gray-200 bg-white text-gray-700 hover:border-primary-300',
                            )}
                        >
                            <IdCard className="h-4 w-4 shrink-0 text-primary-600" />
                            <span className="flex-1 truncate font-medium">{r.name}</span>
                            <span className="text-xs text-gray-400">
                                {r.name === SUPER_ADMIN ? 'todo' : (r.permissions?.length ?? 0)}
                            </span>
                        </button>
                    ))}
                </aside>

                <section className="space-y-3">
                    {rol && (
                        <div className="flex flex-wrap items-center gap-3 rounded-xl border border-gray-200 bg-white px-4 py-3">
                            <ShieldCheck className="h-5 w-5 text-primary-600" />
                            <div className="min-w-0 flex-1">
                                <div className="font-semibold text-warm-900">{rol.name}</div>
                                <div className="text-xs text-gray-500">
                                    {esSuper
                                        ? 'Tiene todos los permisos del sistema; no se configura.'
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

                    {modulos.length === 0 && (
                        <p className="py-6 text-center text-sm text-gray-500">Ninguna pantalla se llama así.</p>
                    )}

                    {modulos.map(({ grupo, pantallas }) => {
                        const Icono = grupo.icon;
                        const abierto = buscado !== '' || !cerrados.includes(grupo.id);
                        const visibles = pantallas.filter((s) =>
                            tiene(permiso(s.clave, s.acciones.includes(VER) ? VER : s.acciones[0])),
                        ).length;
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
                                            className={cn(
                                                'h-4 w-4 shrink-0 transition-transform',
                                                !abierto && '-rotate-90',
                                            )}
                                        />
                                        <Icono className="h-4 w-4 text-primary-600" />
                                        <span className="font-semibold text-warm-900">{grupo.label}</span>
                                        <span className="text-xs text-gray-500">
                                            {visibles} de {pantallas.length}
                                        </span>
                                        {visibles === 0 && <Badge>sin acceso</Badge>}
                                    </button>
                                    {editable && (
                                        <button
                                            type="button"
                                            onClick={() => marcarTodas(pantallas, !completo)}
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
                                                    {editable && (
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
                                                                // Un punto, no una casilla desactivada: esa acción no existe en esta pantalla.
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
                                                                const fijo =
                                                                    bloqueado(p) && !(editable && marcadas.has(p));
                                                                return (
                                                                    <td
                                                                        key={a.clave}
                                                                        className="px-1 py-2 text-center"
                                                                        title={
                                                                            fijo && editable
                                                                                ? 'No puedes dar un permiso que tú no tienes'
                                                                                : undefined
                                                                        }
                                                                    >
                                                                        <input
                                                                            type="checkbox"
                                                                            checked={tiene(p)}
                                                                            disabled={fijo}
                                                                            onChange={() => alternar(s, a.clave)}
                                                                            aria-label={`${a.nombre} en ${s.nombre}`}
                                                                            className={cn(
                                                                                'h-4 w-4 rounded border-gray-300 accent-primary-600',
                                                                                fijo
                                                                                    ? 'cursor-not-allowed opacity-50'
                                                                                    : 'cursor-pointer',
                                                                            )}
                                                                        />
                                                                    </td>
                                                                );
                                                            })}
                                                            {editable && (
                                                                <td className="px-2 py-2 text-center">
                                                                    <button
                                                                        type="button"
                                                                        onClick={() => marcarTodas([s], !lleno)}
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
                </section>
            </div>
        </AppLayout>
    );
}

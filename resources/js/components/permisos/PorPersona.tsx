import { router, usePage } from '@inertiajs/react';
import { Ban, Plus, Search } from 'lucide-react';
import { useMemo, useState, type ChangeEvent } from 'react';
import { Badge, Button, DataTable, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import type { SharedProps } from '@/types';
import {
    ALCANCES,
    fechaHora,
    nombrePermiso,
    SUPER_ADMIN,
    type Accion,
    type Alcance,
    type Pantalla,
    type PermisoSuelto,
    type Rol,
    type UsuarioConRoles,
} from './catalogo';
import HastaCuando, { expiraISO, vencida } from './HastaCuando';
import Matriz, { alternar, marcarVarias } from './Matriz';

export default function PorPersona({
    usuarios,
    roles,
    sueltos,
    vigentes,
    catalogo,
    acciones,
    editable,
}: {
    usuarios: UsuarioConRoles[];
    roles: Rol[];
    sueltos: PermisoSuelto[];
    vigentes: Record<number, boolean>;
    catalogo: Pantalla[];
    acciones: Accion[];
    editable: boolean;
}) {
    const [usuarioId, setUsuarioId] = useState(() => usuarios.find((u) => !esSuper(u))?.id ?? usuarios[0]?.id);
    const [abierto, setAbierto] = useState(false);
    const [retirando, setRetirando] = useState<PermisoSuelto | null>(null);
    const usuario = usuarios.find((u) => u.id === usuarioId);
    const suyos = sueltos.filter((p) => p.user_id === usuarioId);
    const nombre = (p: string) => nombrePermiso(catalogo, acciones, p);

    function retirar() {
        if (!retirando) return;
        router.delete(`/permisos-usuario/${retirando.id}`, {
            preserveScroll: true,
            preserveState: true,
            onFinish: () => setRetirando(null),
        });
    }

    const estado = (p: PermisoSuelto) => {
        if (vigentes[p.id]) return <Badge variant="green">Vigente</Badge>;
        if (p.revocado) return <Badge variant="red">Retirado</Badge>;
        if (p.alcance === 'una_vez' && p.usos > 0) return <Badge>Ya usado</Badge>;
        return <Badge>Vencido</Badge>;
    };

    const columnas = [
        {
            key: 'permiso',
            label: 'Permiso',
            getSearchValue: (p: PermisoSuelto) => nombre(p.permiso),
            render: (p: PermisoSuelto) => <span className="font-medium text-warm-900">{nombre(p.permiso)}</span>,
        },
        {
            key: 'alcance',
            label: 'Hasta cuándo',
            getSearchValue: (p: PermisoSuelto) => ALCANCES.find((a) => a.clave === p.alcance)?.nombre ?? '',
            render: (p: PermisoSuelto) =>
                p.alcance === 'temporal' && p.expira_en
                    ? `Hasta ${fechaHora(p.expira_en)}`
                    : ALCANCES.find((a) => a.clave === p.alcance)?.nombre,
        },
        { key: 'estado', label: 'Estado', render: estado },
        {
            key: 'motivo',
            label: 'Motivo',
            render: (p: PermisoSuelto) => p.motivo ?? <span className="text-gray-400">—</span>,
        },
        {
            key: 'created_at',
            label: 'Concedido',
            render: (p: PermisoSuelto) => (
                <span className="text-xs text-gray-600">
                    {fechaHora(p.created_at)}
                    {p.otorgante && <span className="block text-gray-400">por {p.otorgante.name}</span>}
                </span>
            ),
        },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            width: '80px',
            actions: (p: PermisoSuelto) =>
                editable &&
                vigentes[p.id] && (
                    <button
                        aria-label="Retirar"
                        title="Retirar el permiso"
                        onClick={() => setRetirando(p)}
                        className={claseAccion('eliminar')}
                    >
                        <Ban className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    return (
        <div className="space-y-3">
            <div className="flex flex-wrap items-end gap-3">
                <div className="w-72">
                    <Select
                        label="Persona"
                        value={String(usuarioId ?? '')}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => setUsuarioId(Number(e.target.value))}
                        options={usuarios
                            .filter((u) => !esSuper(u))
                            .map((u) => ({
                                value: String(u.id),
                                label: `${u.name} · ${u.roles?.map((r) => r.name).join(', ') || 'sin rol'}`,
                            }))}
                    />
                </div>
                {editable && usuario && !esSuper(usuario) && (
                    <Button onClick={() => setAbierto(true)}>
                        <Plus className="h-4 w-4" />
                        Dar permisos
                    </Button>
                )}
            </div>

            {usuario && esSuper(usuario) ? (
                <p className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800">
                    {usuario.name} es Super Admin: ya tiene todos los permisos.
                </p>
            ) : (
                <DataTable
                    columns={columnas}
                    rows={suyos}
                    searchPlaceholder="Buscar permiso o motivo..."
                    empty={`${usuario?.name ?? 'Esta persona'} no tiene permisos aparte de los de su rol.`}
                />
            )}
            <p className="text-xs text-gray-500">
                Lo que se concede aquí <b>se suma</b> a lo de su rol, nunca lo quita.
            </p>

            {abierto && usuario && (
                <DarPermisos
                    usuario={usuario}
                    roles={roles}
                    vigentes={suyos.filter((p) => vigentes[p.id])}
                    catalogo={catalogo}
                    acciones={acciones}
                    onCerrar={() => setAbierto(false)}
                />
            )}

            <Modal
                open={retirando !== null}
                onClose={() => setRetirando(null)}
                title="Retirar el permiso"
                size="sm"
                mensaje={retirando ? `${usuario?.name} dejará de poder: ${nombre(retirando.permiso)}.` : ''}
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setRetirando(null)}>
                            Cancelar
                        </Button>
                        <Button variant="danger" onClick={retirar}>
                            Retirar
                        </Button>
                    </>
                }
            />
        </div>
    );
}

const esSuper = (u: UsuarioConRoles) => u.roles?.some((r) => r.name === SUPER_ADMIN) ?? false;

function DarPermisos({
    usuario,
    roles,
    vigentes,
    catalogo,
    acciones,
    onCerrar,
}: {
    usuario: UsuarioConRoles;
    roles: Rol[];
    vigentes: PermisoSuelto[];
    catalogo: Pantalla[];
    acciones: Accion[];
    onCerrar: () => void;
}) {
    const { auth, errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [marcadas, setMarcadas] = useState<Set<string>>(new Set());
    const [filtro, setFiltro] = useState('');
    const [alcance, setAlcance] = useState<Alcance>('una_vez');
    const [expira, setExpira] = useState('');
    const [motivo, setMotivo] = useState('');
    const [guardando, setGuardando] = useState(false);
    const propios = new Set(auth.permissions);

    // Lo que ya tiene sale en gris, con el porqué: así no se le da dos veces lo mismo.
    const fijas = useMemo(() => {
        const m = new Map<string, string>();
        const suyos = roles.filter((r) => usuario.roles?.some((x) => x.id === r.id));
        suyos.forEach((r) => r.permissions?.forEach((p) => m.set(p.name, `Ya lo tiene por su rol (${r.name})`)));
        vigentes.forEach((p) => !m.has(p.permiso) && m.set(p.permiso, 'Ya se le concedió y sigue vigente'));
        catalogo.forEach((s) =>
            s.acciones.forEach((a) => {
                const p = `${s.clave}.${a}`;
                if (!m.has(p) && !propios.has(p)) m.set(p, 'No puedes dar un permiso que tú no tienes');
            }),
        );
        return m;
    }, [roles, usuario, vigentes, catalogo, propios]);

    const puede = (p: string) => !fijas.has(p);
    const listo = marcadas.size > 0 && (alcance !== 'temporal' || !vencida(expira));

    function conceder() {
        setGuardando(true);
        router.post(
            `/usuarios/${usuario.id}/permisos`,
            {
                permisos: [...marcadas],
                alcance,
                expira_en: expiraISO(alcance, expira),
                motivo: motivo.trim() || null,
            },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: onCerrar,
                onFinish: () => setGuardando(false),
            },
        );
    }

    const error = errors.permisos ?? errors.expira_en ?? errors.alcance;

    return (
        <Modal
            open
            onClose={onCerrar}
            title={`Dar permisos a ${usuario.name}`}
            size="3xl"
            footer={
                <>
                    <span className="mr-auto text-sm text-gray-500">
                        {marcadas.size > 0
                            ? `${marcadas.size} ${marcadas.size === 1 ? 'permiso' : 'permisos'}`
                            : 'Marca lo que necesita.'}
                    </span>
                    <Button variant="secondary" onClick={onCerrar}>
                        Cancelar
                    </Button>
                    <Button disabled={!listo} loading={guardando} onClick={conceder}>
                        Conceder
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <p className="text-sm font-semibold text-gray-700">
                        ¿Qué necesita hacer?{' '}
                        <span className="font-normal text-gray-500">Lo que ya tiene sale en gris.</span>
                    </p>
                    <label className="relative">
                        <Search className="pointer-events-none absolute top-1/2 left-2.5 h-4 w-4 -translate-y-1/2 text-gray-400" />
                        <input
                            value={filtro}
                            onChange={(e) => setFiltro(e.target.value)}
                            placeholder="Buscar pantalla: caja, mesas…"
                            className="h-9 w-60 rounded-lg border border-gray-200 bg-gray-50 pr-3 pl-8 text-sm outline-none focus:border-primary-400 focus:bg-white"
                        />
                    </label>
                </div>
                <Matriz
                    catalogo={catalogo}
                    acciones={acciones}
                    filtro={filtro}
                    marcado={(p) => marcadas.has(p)}
                    fija={(p) => fijas.get(p)}
                    onToggle={(s, a) => setMarcadas(alternar(marcadas, s, a, puede))}
                    onMarcar={(ps, si) => setMarcadas(marcarVarias(marcadas, ps, si, puede))}
                />
                {marcadas.size > 0 && (
                    <>
                        <ul className="space-y-0.5 rounded-lg bg-emerald-50 px-3 py-2 text-xs text-emerald-800">
                            {[...marcadas].map((p) => (
                                <li key={p}>
                                    <b>Podrá</b> · {nombrePermiso(catalogo, acciones, p)}
                                </li>
                            ))}
                        </ul>
                        <HastaCuando alcance={alcance} onAlcance={setAlcance} expira={expira} onExpira={setExpira} />
                        <label className="block">
                            <span className="mb-1.5 block text-sm font-semibold text-gray-700">
                                Motivo <span className="font-normal text-gray-400">(opcional)</span>
                            </span>
                            <input
                                value={motivo}
                                onChange={(e) => setMotivo(e.target.value)}
                                maxLength={300}
                                placeholder="Anular la boleta B001-25 que salió con el cliente equivocado"
                                className="h-9 w-full rounded-lg border border-gray-200 px-3 text-sm"
                            />
                        </label>
                    </>
                )}
            </div>
        </Modal>
    );
}

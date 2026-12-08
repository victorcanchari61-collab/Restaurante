import { router, usePage } from '@inertiajs/react';
import { Clock, Plus, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent } from 'react';
import { Button, Input, Select } from '@/components/ui';
import type { SharedProps } from '@/types';
import { horaBonita, nombrePermiso, SUPER_ADMIN, type Accion, type Horario, type Pantalla, type Rol } from './catalogo';
import SelectorRol from './SelectorRol';

/** Cómo se lee un horario: "Ya no se puede desde las 11:00 p. m.", "De 8:00 a. m. a 6:00 p. m.". */
function leer(h: Pick<Horario, 'desde' | 'hasta'>) {
    if (h.desde && h.hasta) return `De ${horaBonita(h.desde)} a ${horaBonita(h.hasta)}`;
    if (h.hasta) return `Ya no se puede desde las ${horaBonita(h.hasta)} (vuelve al día siguiente)`;
    if (h.desde) return `Solo desde las ${horaBonita(h.desde)}`;
    return 'A cualquier hora';
}

/** Mismo cálculo que el servidor, con la hora de este equipo. */
function valeAhora(h: Pick<Horario, 'desde' | 'hasta'>) {
    const ahora = new Date().toTimeString().slice(0, 5);
    if (!h.desde && !h.hasta) return true;
    if (!h.desde) return ahora < h.hasta!;
    if (!h.hasta) return ahora >= h.desde;
    return h.desde <= h.hasta ? ahora >= h.desde && ahora < h.hasta : ahora >= h.desde || ahora < h.hasta;
}

/**
 * Horarios del rol: "los meseros cambian el estado de las mesas solo hasta las 11 p. m.". Fuera de horario
 * el rol no lo da; quien lo necesite más tarde puede pedir un permiso suelto.
 */
export default function Horarios({
    roles,
    horarios,
    catalogo,
    acciones,
    rolId,
    onRol,
    editable,
}: {
    roles: Rol[];
    horarios: Horario[];
    catalogo: Pantalla[];
    acciones: Accion[];
    rolId: number | undefined;
    onRol: (id: number) => void;
    editable: boolean;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const rol = roles.find((r) => r.id === rolId);
    const delRol = horarios.filter((h) => h.role_id === rolId);
    const [elegido, setElegido] = useState('');
    const [desde, setDesde] = useState('');
    const [hasta, setHasta] = useState('23:00');
    const nombre = (p: string) => nombrePermiso(catalogo, acciones, p);

    // Solo se limita lo que el rol ya tiene y todavía no tiene horario.
    const opciones = (rol?.permissions ?? [])
        .filter((p) => !delRol.some((h) => h.permiso === p.name))
        .map((p) => ({ value: p.name, label: nombre(p.name) }))
        .sort((a, b) => a.label.localeCompare(b.label));

    function guardar(lista: Pick<Horario, 'permiso' | 'desde' | 'hasta'>[], alTerminar?: () => void) {
        if (!rol) return;
        router.put(
            `/roles/${rol.id}/horarios`,
            { horarios: lista.map(({ permiso, desde, hasta }) => ({ permiso, desde, hasta })) },
            { preserveScroll: true, preserveState: true, onSuccess: alTerminar },
        );
    }

    const agregar = () =>
        guardar([...delRol, { permiso: elegido, desde: desde || null, hasta: hasta || null }], () => setElegido(''));

    return (
        <div className="space-y-3">
            <SelectorRol roles={roles} rolId={rolId} onRol={onRol} />

            {rol?.name === SUPER_ADMIN ? (
                <p className="rounded-lg border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-800">
                    Super Admin puede todo a cualquier hora: no lleva horarios.
                </p>
            ) : (
                <div className="space-y-3 rounded-xl border border-gray-200 bg-white p-4">
                    <p className="flex items-start gap-2 text-xs text-gray-500">
                        <Clock className="mt-px h-3.5 w-3.5 shrink-0" />
                        Todos los días, en hora de Perú. Fuera del horario el rol no lo da; quien lo necesite puede
                        pedir un permiso suelto en Solicitudes.
                    </p>

                    {errors?.horarios && (
                        <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{errors.horarios}</p>
                    )}

                    {delRol.length === 0 ? (
                        <p className="rounded-lg border border-dashed border-gray-300 px-3 py-3 text-sm text-gray-500">
                            Sin horarios: todo lo que tiene {rol?.name} vale a cualquier hora.
                        </p>
                    ) : (
                        <ul className="divide-y divide-gray-100 rounded-lg border border-gray-200">
                            {delRol.map((h) => {
                                const activo = valeAhora(h);
                                return (
                                    <li key={h.permiso} className="flex items-center gap-3 px-3 py-2.5">
                                        <span className="min-w-0 flex-1">
                                            <span className="block truncate text-sm font-semibold text-warm-900">
                                                {nombre(h.permiso)}
                                            </span>
                                            <span className="block text-xs text-gray-500">{leer(h)}</span>
                                        </span>
                                        <span
                                            className={
                                                activo
                                                    ? 'rounded-full bg-emerald-50 px-2 py-0.5 text-[11px] font-semibold text-emerald-700'
                                                    : 'rounded-full bg-red-50 px-2 py-0.5 text-[11px] font-semibold text-red-700'
                                            }
                                        >
                                            {activo ? 'Vale ahora' : 'Fuera de horario ahora'}
                                        </span>
                                        {editable && (
                                            <button
                                                type="button"
                                                onClick={() => guardar(delRol.filter((x) => x.permiso !== h.permiso))}
                                                aria-label="Quitar horario"
                                                title="Quitar horario (vale a cualquier hora)"
                                                className="cursor-pointer rounded-md p-1.5 text-gray-400 transition-colors hover:bg-red-50 hover:text-red-600"
                                            >
                                                <Trash2 className="h-4 w-4" />
                                            </button>
                                        )}
                                    </li>
                                );
                            })}
                        </ul>
                    )}

                    {editable && (
                        <div className="grid items-end gap-2 sm:grid-cols-[minmax(0,1fr)_9rem_9rem_auto]">
                            <Select
                                label="Permiso"
                                value={elegido}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => setElegido(e.target.value)}
                                disabled={opciones.length === 0}
                                options={[
                                    {
                                        value: '',
                                        label: opciones.length
                                            ? 'Elige qué limitar…'
                                            : 'Nada más que limitar (dale permisos en Por rol)',
                                    },
                                    ...opciones,
                                ]}
                            />
                            <Input
                                label="Desde"
                                opcional
                                type="time"
                                value={desde}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => setDesde(e.target.value)}
                            />
                            <Input
                                label="Hasta"
                                type="time"
                                value={hasta}
                                onChange={(e: ChangeEvent<HTMLInputElement>) => setHasta(e.target.value)}
                            />
                            <Button onClick={agregar} disabled={!elegido || (!desde && !hasta)}>
                                <Plus className="h-4 w-4" />
                                Poner horario
                            </Button>
                        </div>
                    )}
                </div>
            )}
        </div>
    );
}

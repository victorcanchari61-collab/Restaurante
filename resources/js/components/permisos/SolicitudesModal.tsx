import { Check, Inbox, X } from 'lucide-react';
import { useCallback, useEffect, useState } from 'react';
import { Modal, Spinner } from '@/components/ui';
import { fechaHora, nombrePermiso, type Accion, type Pantalla, type Solicitud } from './catalogo';
import { Responder } from './Solicitudes';

interface Datos {
    solicitudes: Solicitud[];
    catalogo: Pantalla[];
    acciones: Accion[];
}

/** Las solicitudes de permiso que esperan respuesta, para resolverlas desde el menú sin ir a Accesos. */
export default function SolicitudesModal({ open, onClose }: { open: boolean; onClose: () => void }) {
    const [datos, setDatos] = useState<Datos | null>(null);
    const [respondiendo, setRespondiendo] = useState<{ solicitud: Solicitud; aprobar: boolean } | null>(null);

    const cargar = useCallback(() => {
        void fetch('/solicitudes-permiso', { headers: { Accept: 'application/json' } })
            .then((r) => r.json())
            .then(setDatos);
    }, []);

    useEffect(() => {
        if (open) cargar();
        else setDatos(null);
    }, [open, cargar]);

    const nombre = (p: string) => (datos ? nombrePermiso(datos.catalogo, datos.acciones, p) : p);

    return (
        <>
            <Modal open={open && !respondiendo} onClose={onClose} title="Solicitudes de permiso" size="lg">
                {!datos ? (
                    <div className="grid h-40 place-items-center">
                        <Spinner />
                    </div>
                ) : datos.solicitudes.length === 0 ? (
                    <div className="grid h-40 place-items-center text-center">
                        <div>
                            <Inbox className="mx-auto mb-2 h-8 w-8 text-emerald-500" />
                            <p className="font-semibold text-warm-900">Todo al día</p>
                            <p className="text-sm text-warm-500">No hay solicitudes esperando respuesta.</p>
                        </div>
                    </div>
                ) : (
                    <ul className="space-y-3">
                        {datos.solicitudes.map((s, i) => (
                            <li
                                key={s.id}
                                style={{ animationDelay: `${i * 60}ms` }}
                                className="animate-subir flex items-start gap-3 rounded-xl border border-slate-200 p-3.5"
                            >
                                <span
                                    data-sys="brand"
                                    className="sys-gradient grid size-10 shrink-0 place-items-center rounded-full font-bold text-white"
                                >
                                    {s.user?.name.charAt(0).toUpperCase()}
                                </span>
                                <div className="min-w-0 flex-1">
                                    <p className="text-sm text-warm-900">
                                        <b>{s.user?.name}</b> pide{' '}
                                        <b className="text-primary-700">{nombre(s.permiso)}</b>
                                    </p>
                                    <p className="mt-0.5 text-sm text-warm-500 italic">
                                        {s.motivo ? `«${s.motivo}»` : 'No escribió para qué.'}
                                    </p>
                                    <p className="mt-1 text-xs text-warm-500">{fechaHora(s.created_at)}</p>
                                </div>
                                <div className="flex shrink-0 gap-2">
                                    <button
                                        type="button"
                                        onClick={() => setRespondiendo({ solicitud: s, aprobar: false })}
                                        className="inline-flex cursor-pointer items-center gap-1 rounded-lg border border-red-200 px-2.5 py-1.5 text-xs font-semibold text-red-700 transition hover:bg-red-50"
                                    >
                                        <X className="h-3.5 w-3.5" />
                                        Rechazar
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setRespondiendo({ solicitud: s, aprobar: true })}
                                        className="inline-flex cursor-pointer items-center gap-1 rounded-lg bg-emerald-600 px-2.5 py-1.5 text-xs font-semibold text-white transition hover:bg-emerald-700"
                                    >
                                        <Check className="h-3.5 w-3.5" />
                                        Aprobar
                                    </button>
                                </div>
                            </li>
                        ))}
                    </ul>
                )}
            </Modal>
            {respondiendo && (
                <Responder
                    solicitud={respondiendo.solicitud}
                    aprobar={respondiendo.aprobar}
                    nombre={nombre(respondiendo.solicitud.permiso)}
                    onCerrar={() => {
                        setRespondiendo(null);
                        cargar();
                    }}
                />
            )}
        </>
    );
}

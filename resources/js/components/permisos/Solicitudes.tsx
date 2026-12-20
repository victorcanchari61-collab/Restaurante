import { router, usePage } from '@inertiajs/react';
import { Check, X } from 'lucide-react';
import { useState } from 'react';
import { Badge, Button, DataTable, Modal } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import type { SharedProps } from '@/types';
import { fechaHora, nombrePermiso, type Accion, type Alcance, type Pantalla, type Solicitud } from './catalogo';
import HastaCuando, { expiraISO, vencida } from './HastaCuando';

const ESTADOS = {
    pendiente: <Badge variant="amber">Pendiente</Badge>,
    aprobada: <Badge variant="green">Aprobada</Badge>,
    rechazada: <Badge variant="red">Rechazada</Badge>,
};

/** Lo que la gente pidió al toparse con una acción bloqueada. */
export default function Solicitudes({
    solicitudes,
    catalogo,
    acciones,
    editable,
}: {
    solicitudes: Solicitud[];
    catalogo: Pantalla[];
    acciones: Accion[];
    editable: boolean;
}) {
    const [respondiendo, setRespondiendo] = useState<{ solicitud: Solicitud; aprobar: boolean } | null>(null);
    const nombre = (p: string) => nombrePermiso(catalogo, acciones, p);
    const pendientes = solicitudes.filter((s) => s.estado === 'pendiente').length;

    const columnas = [
        {
            key: 'user',
            label: 'Quién pide',
            getSearchValue: (s: Solicitud) => s.user?.name ?? '',
            render: (s: Solicitud) => <span className="font-medium text-warm-900">{s.user?.name}</span>,
        },
        {
            key: 'permiso',
            label: 'Qué pide',
            getSearchValue: (s: Solicitud) => nombre(s.permiso),
            render: (s: Solicitud) => nombre(s.permiso),
        },
        {
            key: 'motivo',
            label: 'Para qué',
            render: (s: Solicitud) => s.motivo ?? <span className="text-gray-400">no lo escribió</span>,
        },
        { key: 'created_at', label: 'Cuándo', render: (s: Solicitud) => fechaHora(s.created_at) },
        {
            key: 'estado',
            label: 'Estado',
            render: (s: Solicitud) => (
                <span>
                    {ESTADOS[s.estado]}
                    {s.respuesta && <span className="mt-0.5 block text-xs text-gray-500">«{s.respuesta}»</span>}
                </span>
            ),
        },
        {
            type: 'actions',
            key: 'actions',
            label: 'Acciones',
            width: '104px',
            actions: (s: Solicitud) =>
                editable &&
                s.estado === 'pendiente' && (
                    <>
                        <button
                            aria-label="Aprobar"
                            title="Aprobar"
                            onClick={() => setRespondiendo({ solicitud: s, aprobar: true })}
                            className={claseAccion('confirmar')}
                        >
                            <Check className="h-4 w-4" />
                        </button>
                        <button
                            aria-label="Rechazar"
                            title="Rechazar"
                            onClick={() => setRespondiendo({ solicitud: s, aprobar: false })}
                            className={claseAccion('eliminar')}
                        >
                            <X className="h-4 w-4" />
                        </button>
                    </>
                ),
        },
    ];

    return (
        <div className="space-y-3">
            <p className="text-sm text-gray-600">
                {pendientes === 0
                    ? 'No hay nada esperando respuesta.'
                    : `${pendientes} ${pendientes === 1 ? 'solicitud espera' : 'solicitudes esperan'} respuesta.`}
            </p>
            <DataTable
                columns={columnas}
                rows={solicitudes}
                searchPlaceholder="Buscar por persona, permiso o motivo..."
                empty="Nadie ha pedido permisos todavía."
            />
            {respondiendo && (
                <Responder
                    solicitud={respondiendo.solicitud}
                    aprobar={respondiendo.aprobar}
                    nombre={nombre(respondiendo.solicitud.permiso)}
                    onCerrar={() => setRespondiendo(null)}
                />
            )}
        </div>
    );
}

export function Responder({
    solicitud,
    aprobar,
    nombre,
    onCerrar,
}: {
    solicitud: Solicitud;
    aprobar: boolean;
    nombre: string;
    onCerrar: () => void;
}) {
    const { errors } = usePage<SharedProps & { errors: Record<string, string> }>().props;
    const [alcance, setAlcance] = useState<Alcance>('una_vez');
    const [expira, setExpira] = useState('');
    const [respuesta, setRespuesta] = useState('');
    const [guardando, setGuardando] = useState(false);
    const listo = !aprobar || alcance !== 'temporal' || !vencida(expira);
    const error = errors.solicitud ?? errors.permisos ?? errors.expira_en;

    function enviar() {
        setGuardando(true);
        router.post(
            `/solicitudes-permiso/${solicitud.id}/respuesta`,
            {
                aprobada: aprobar,
                alcance: aprobar ? alcance : '',
                expira_en: aprobar ? expiraISO(alcance, expira) : null,
                respuesta: respuesta.trim() || null,
            },
            { preserveScroll: true, preserveState: true, onSuccess: onCerrar, onFinish: () => setGuardando(false) },
        );
    }

    return (
        <Modal
            open
            onClose={onCerrar}
            title={aprobar ? `Conceder a ${solicitud.user?.name}` : `Rechazar a ${solicitud.user?.name}`}
            footer={
                <>
                    <Button variant="secondary" onClick={onCerrar}>
                        Cancelar
                    </Button>
                    <Button
                        variant={aprobar ? 'primary' : 'danger'}
                        disabled={!listo}
                        loading={guardando}
                        onClick={enviar}
                    >
                        {aprobar ? 'Aprobar' : 'Rechazar'}
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}
                <div className="rounded-lg bg-gray-50 px-3 py-2 text-sm">
                    <p className="font-semibold text-warm-900">{nombre}</p>
                    {solicitud.motivo && <p className="mt-1 text-gray-600">«{solicitud.motivo}»</p>}
                </div>
                {aprobar && (
                    <HastaCuando alcance={alcance} onAlcance={setAlcance} expira={expira} onExpira={setExpira} />
                )}
                <label className="block">
                    <span className="mb-1.5 block text-sm font-semibold text-gray-700">
                        Respuesta <span className="font-normal text-gray-400">(opcional)</span>
                    </span>
                    <input
                        value={respuesta}
                        onChange={(e) => setRespuesta(e.target.value)}
                        maxLength={300}
                        className="h-9 w-full rounded-lg border border-gray-200 px-3 text-sm"
                    />
                </label>
            </div>
        </Modal>
    );
}

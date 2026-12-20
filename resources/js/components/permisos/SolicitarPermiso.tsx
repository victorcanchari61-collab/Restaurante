import { router } from '@inertiajs/react';
import { ShieldAlert } from 'lucide-react';
import { useEffect, useState } from 'react';
import { Button, Modal, Spinner } from '@/components/ui';
import { nombrePermiso, type Accion, type Pantalla } from './catalogo';
import ModulosPermisos from './ModulosPermisos';

export interface PermisoNegado {
    permiso: string;
    mensaje: string;
}

interface Opciones {
    catalogo: Pantalla[];
    acciones: Accion[];
    tiene: string[];
    pedidos: string[];
}

/**
 * Pedir un permiso a un administrador. Se abre solo cuando el servidor niega una acción
 * (con ese permiso ya elegido) o desde el menú de la cuenta: ahí se ven los módulos con sus
 * pantallas y cada permiso (los que tienes, los que pediste y los que puedes pedir).
 */
export default function SolicitarPermiso({ negado, onCerrar }: { negado: PermisoNegado | null; onCerrar: () => void }) {
    const [opciones, setOpciones] = useState<Opciones | null>(null);
    const [elegido, setElegido] = useState(negado?.permiso ?? '');
    const [motivo, setMotivo] = useState('');
    const [modulo, setModulo] = useState<string | null>(null);
    const [enviando, setEnviando] = useState(false);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        void fetch('/solicitudes-permiso/create', { headers: { Accept: 'application/json' } })
            .then((r) => r.json())
            .then(setOpciones)
            .catch(() => setOpciones(null));
    }, []);

    const nombre = (p: string) => (opciones ? nombrePermiso(opciones.catalogo, opciones.acciones, p) : p);

    function enviar() {
        setEnviando(true);
        setError(null);
        router.post(
            '/solicitudes-permiso',
            { permiso: elegido, motivo: motivo.trim() || null },
            {
                preserveScroll: true,
                preserveState: true,
                onSuccess: onCerrar,
                onError: (e) => setError(e.permiso ?? e.motivo ?? 'No se pudo enviar la solicitud.'),
                onFinish: () => setEnviando(false),
            },
        );
    }

    return (
        <Modal
            open
            onClose={onCerrar}
            title={negado ? 'No tienes permiso para esto' : modulo ? `Permisos · ${modulo}` : 'Permisos por módulo'}
            size={negado ? 'md' : 'lg'}
            footer={
                <>
                    <Button variant="secondary" onClick={onCerrar}>
                        Cerrar
                    </Button>
                    <Button loading={enviando} disabled={!elegido} onClick={enviar}>
                        {elegido && !negado ? `Pedir «${nombre(elegido)}»` : 'Solicitar permiso'}
                    </Button>
                </>
            }
        >
            <div className="space-y-4">
                {error && <p className="rounded-lg bg-red-50 px-3 py-2 text-sm text-red-700">{error}</p>}
                {negado ? (
                    <div className="flex gap-3">
                        <ShieldAlert className="mt-0.5 h-5 w-5 shrink-0 text-amber-500" />
                        <p className="text-sm text-gray-700">{negado.mensaje}</p>
                    </div>
                ) : !opciones ? (
                    <div className="grid h-40 place-items-center">
                        <Spinner />
                    </div>
                ) : (
                    <ModulosPermisos
                        catalogo={opciones.catalogo}
                        acciones={opciones.acciones}
                        tiene={opciones.tiene}
                        pedidos={opciones.pedidos ?? []}
                        modulo={modulo}
                        onModulo={setModulo}
                        elegido={elegido}
                        onElegir={setElegido}
                    />
                )}
                {(negado || elegido) && (
                    <label className="block">
                        <span className="mb-1.5 block text-sm font-semibold text-gray-700">
                            ¿Para qué lo necesitas? <span className="font-normal text-gray-400">(opcional)</span>
                        </span>
                        <textarea
                            value={motivo}
                            onChange={(e) => setMotivo(e.target.value)}
                            maxLength={300}
                            rows={3}
                            placeholder="Anular la boleta B001-25: salió con el cliente equivocado"
                            className="w-full rounded-lg border border-gray-200 px-3 py-2 text-sm"
                        />
                        <span className="mt-1 block text-xs text-gray-500">
                            Escribirlo ayuda: quien aprueba decide si te lo da por una vez o para siempre.
                        </span>
                    </label>
                )}
            </div>
        </Modal>
    );
}

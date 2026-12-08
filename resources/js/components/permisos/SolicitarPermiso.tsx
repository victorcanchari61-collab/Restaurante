import { router } from '@inertiajs/react';
import { ShieldAlert } from 'lucide-react';
import { useEffect, useState, type ChangeEvent } from 'react';
import { Button, Modal, Select } from '@/components/ui';
import { nombrePermiso, type Accion, type Pantalla } from './catalogo';

export interface PermisoNegado {
    permiso: string;
    mensaje: string;
}

interface Opciones {
    catalogo: Pantalla[];
    acciones: Accion[];
    tiene: string[];
}

/**
 * Pedir un permiso a un administrador. Se abre solo cuando el servidor niega una acción
 * (con ese permiso ya elegido) o desde el menú de la cuenta, eligiendo qué pedir.
 */
export default function SolicitarPermiso({ negado, onCerrar }: { negado: PermisoNegado | null; onCerrar: () => void }) {
    const [opciones, setOpciones] = useState<Opciones | null>(null);
    const [elegido, setElegido] = useState(negado?.permiso ?? '');
    const [motivo, setMotivo] = useState('');
    const [enviando, setEnviando] = useState(false);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        void fetch('/solicitudes-permiso/create', { headers: { Accept: 'application/json' } })
            .then((r) => r.json())
            .then(setOpciones)
            .catch(() => setOpciones(null));
    }, []);

    const pedibles = opciones
        ? opciones.catalogo
              .flatMap((s) => s.acciones.map((a) => `${s.clave}.${a}`))
              .filter((p) => !opciones.tiene.includes(p))
              .map((p) => ({ value: p, label: nombrePermiso(opciones.catalogo, opciones.acciones, p) }))
        : [];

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
            title={negado ? 'No tienes permiso para esto' : 'Solicitar un permiso'}
            size="md"
            footer={
                <>
                    <Button variant="secondary" onClick={onCerrar}>
                        Cerrar
                    </Button>
                    <Button loading={enviando} disabled={!elegido} onClick={enviar}>
                        Solicitar permiso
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
                ) : opciones && pedibles.length === 0 ? (
                    <p className="text-sm text-gray-700">Ya tienes todos los permisos; no hay nada que pedir.</p>
                ) : (
                    <Select
                        label="¿Qué necesitas hacer?"
                        value={elegido}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => setElegido(e.target.value)}
                        options={[{ value: '', label: opciones ? 'Elige un permiso…' : 'Cargando…' }, ...pedibles]}
                    />
                )}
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
            </div>
        </Modal>
    );
}

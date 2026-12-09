import type { ChangeEvent, FormEvent } from 'react';
import { Button, Input, Modal } from '@/components/ui';
import type { TomaInventario } from '@/lib/tomas';

/** Pide el motivo para anular una toma en curso. */
export default function AnularToma({
    toma,
    motivo,
    error,
    procesando,
    onMotivo,
    onSubmit,
    onClose,
}: {
    toma: TomaInventario | null;
    motivo: string;
    error?: string;
    procesando: boolean;
    onMotivo: (motivo: string) => void;
    onSubmit: (e: FormEvent) => void;
    onClose: () => void;
}) {
    return (
        <Modal
            open={toma !== null}
            onClose={onClose}
            title={`Anular toma #${toma?.id ?? ''}`}
            size="sm"
            mensaje="Lo contado se descarta y el stock no cambia."
            footer={
                <>
                    <Button variant="secondary" onClick={onClose}>
                        Cancelar
                    </Button>
                    <Button variant="danger" type="submit" form="form-anular-toma" loading={procesando}>
                        Anular
                    </Button>
                </>
            }
        >
            <form id="form-anular-toma" onSubmit={onSubmit}>
                <Input
                    label="Motivo"
                    placeholder="Se contó mal, se repetirá mañana…"
                    value={motivo}
                    onChange={(e: ChangeEvent<HTMLInputElement>) => onMotivo(e.target.value)}
                    error={error}
                    autoFocus
                />
            </form>
        </Modal>
    );
}

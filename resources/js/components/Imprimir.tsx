import { FileText, Printer } from 'lucide-react';
import { Modal } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { abrirPdf } from '@/components/VistaPdf';

export type Formato = 'ticket' | 'a4';

/**
 * Abre la vista previa del PDF, con pestañas para ticket y A4. Por defecto, el del comprobante;
 * `ruta` es la de los archivos de otro documento (p. ej. `/cajas/3/cierre/archivos`).
 */
export const imprimir = (id: number, formato: Formato, ruta = `/comprobantes/${id}/archivos`, titulo = 'Comprobante') =>
    abrirPdf({
        titulo,
        inicial: formato,
        formatos: [
            { key: 'ticket', label: 'Ticket 80 mm', url: `${ruta}/ticket` },
            { key: 'a4', label: 'A4', url: `${ruta}/a4` },
        ],
    });

/** Los dos botones de impresión: ticket de 80 mm y A4. */
export default function BotonesImprimir({
    id,
    ruta,
    titulo,
    className,
}: {
    id: number;
    ruta?: string;
    titulo?: string;
    className?: string;
}) {
    const boton =
        'inline-flex cursor-pointer items-center gap-1 rounded-md bg-slate-100 px-2 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-200 hover:text-slate-900';

    return (
        <span className={cn('inline-flex gap-1', className)}>
            <button
                type="button"
                title="Ticket 80 mm"
                className={boton}
                onClick={() => imprimir(id, 'ticket', ruta, titulo)}
            >
                <Printer className="h-3.5 w-3.5" /> Ticket
            </button>
            <button type="button" title="Hoja A4" className={boton} onClick={() => imprimir(id, 'a4', ruta, titulo)}>
                <FileText className="h-3.5 w-3.5" /> A4
            </button>
        </span>
    );
}

/** Lo que el servidor deja en el flash al emitir un comprobante, para ofrecer imprimirlo. */
export interface ComprobanteFlash {
    id: number;
    documento: string;
    estado: string;
    /** El enlace y el QR de la encuesta de la visita, para que el cliente la escanee de la pantalla. */
    encuesta?: { url: string; qr: string } | null;
}

const AVISOS: Record<string, { texto: string; tono: string }> = {
    emitido: { texto: 'Nota de venta emitida', tono: 'text-slate-600' },
    aceptado: { texto: 'Aceptada por SUNAT', tono: 'text-emerald-700' },
    observado: { texto: 'Aceptada por SUNAT con observaciones', tono: 'text-emerald-700' },
    rechazado: { texto: 'Rechazada por SUNAT: revísala en Comprobantes', tono: 'text-red-600' },
};

export function ImprimirModal({ comprobante, onClose }: { comprobante: ComprobanteFlash; onClose: () => void }) {
    const aviso = AVISOS[comprobante.estado] ?? {
        texto: 'SUNAT no respondió: se puede reenviar desde Comprobantes',
        tono: 'text-amber-700',
    };
    const elegir = (formato: 'ticket' | 'a4') => {
        imprimir(comprobante.id, formato, undefined, comprobante.documento);
        onClose();
    };

    return (
        <Modal open onClose={onClose} title={`Comprobante ${comprobante.documento}`} size="sm">
            <p className={cn('mb-4 text-sm font-semibold', aviso.tono)}>{aviso.texto}</p>
            <div className="grid grid-cols-2 gap-2">
                <button
                    type="button"
                    autoFocus
                    onClick={() => elegir('ticket')}
                    className="flex cursor-pointer flex-col items-center gap-1 rounded-xl border border-slate-200 p-4 text-sm font-semibold text-slate-800 hover:border-primary-600/60 hover:bg-primary-50"
                >
                    <Printer className="h-6 w-6 text-primary-600" /> Ticket 80 mm
                </button>
                <button
                    type="button"
                    onClick={() => elegir('a4')}
                    className="flex cursor-pointer flex-col items-center gap-1 rounded-xl border border-slate-200 p-4 text-sm font-semibold text-slate-800 hover:border-primary-600/60 hover:bg-primary-50"
                >
                    <FileText className="h-6 w-6 text-primary-600" /> Hoja A4
                </button>
            </div>
            {comprobante.encuesta && (
                <div className="mt-3 flex items-center gap-3 rounded-xl border border-slate-200 p-3">
                    <img src={comprobante.encuesta.qr} alt="QR de la encuesta" className="h-24 w-24 shrink-0" />
                    <p className="text-sm font-semibold text-slate-800">
                        Encuesta de la visita
                        <span className="block text-xs font-normal text-slate-500">Que el cliente la escanee</span>
                    </p>
                </div>
            )}
            <button
                type="button"
                onClick={onClose}
                className="mt-3 w-full cursor-pointer py-1 text-xs font-semibold text-slate-500 hover:text-slate-800"
            >
                No imprimir
            </button>
        </Modal>
    );
}

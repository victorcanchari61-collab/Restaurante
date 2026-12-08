import { FileText, Printer } from 'lucide-react';
import { cn } from '@/components/ui/cn';

export type Formato = 'ticket' | 'a4';

/** Abre el PDF del comprobante en otra pestaña, donde el navegador lo deja listo para imprimir. */
export const imprimir = (id: number, formato: Formato) =>
    window.open(`/comprobantes/${id}/archivos/${formato}`, '_blank', 'noopener');

/** Los dos botones de impresión: ticket de 80 mm y A4. */
export default function BotonesImprimir({ id, className }: { id: number; className?: string }) {
    const boton =
        'inline-flex cursor-pointer items-center gap-1 rounded-md bg-slate-100 px-2 py-1 text-[11px] font-semibold text-slate-600 hover:bg-slate-200 hover:text-slate-900';

    return (
        <span className={cn('inline-flex gap-1', className)}>
            <button type="button" title="Ticket 80 mm" className={boton} onClick={() => imprimir(id, 'ticket')}>
                <Printer className="h-3.5 w-3.5" /> Ticket
            </button>
            <button type="button" title="Hoja A4" className={boton} onClick={() => imprimir(id, 'a4')}>
                <FileText className="h-3.5 w-3.5" /> A4
            </button>
        </span>
    );
}

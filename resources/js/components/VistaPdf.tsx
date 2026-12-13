import { Download, FileText, Printer } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import { Button, Modal, PestanasModal } from '@/components/ui';

export interface FormatoPdf {
    key: string;
    label: string;
    url: string;
}

interface Vista {
    titulo: string;
    formatos: FormatoPdf[];
    inicial?: string;
}

const EVENTO = 'vista-pdf';

/** Muestra un PDF (o varios formatos del mismo documento) en la vista previa, sin salir de la página. */
export const abrirPdf = (vista: Vista) => window.dispatchEvent(new CustomEvent<Vista>(EVENTO, { detail: vista }));

const ICONOS: Record<string, typeof FileText> = { ticket: Printer };

/** La ventana de vista previa; va una sola vez en el layout y la abre `abrirPdf`. */
export function VistaPdfHost() {
    const [vista, setVista] = useState<Vista | null>(null);
    const [formato, setFormato] = useState('');
    const marco = useRef<HTMLIFrameElement>(null);

    useEffect(() => {
        const abrir = (e: Event) => {
            const v = (e as CustomEvent<Vista>).detail;
            setVista(v);
            setFormato(v.inicial ?? v.formatos[0]?.key ?? '');
        };
        window.addEventListener(EVENTO, abrir);
        return () => window.removeEventListener(EVENTO, abrir);
    }, []);

    if (!vista) return null;
    const actual = vista.formatos.find((f) => f.key === formato) ?? vista.formatos[0];
    const cerrar = () => setVista(null);

    const imprimir = () => {
        try {
            marco.current?.contentWindow?.focus();
            marco.current?.contentWindow?.print();
        } catch {
            window.open(actual.url, '_blank', 'noopener');
        }
    };

    return (
        <Modal
            open
            onClose={cerrar}
            title={vista.titulo}
            size="2xl"
            footer={
                <>
                    <Button variant="secondary" onClick={cerrar}>
                        Cerrar
                    </Button>
                    <Button variant="secondary" onClick={imprimir}>
                        <Printer className="h-4 w-4" /> Imprimir
                    </Button>
                    <a
                        href={actual.url}
                        download={`${vista.titulo} ${actual.label}.pdf`.replace(/[\\/:*?"<>|·]+/g, '-')}
                        className="inline-flex h-9 items-center gap-2 rounded-lg bg-primary-600 px-4 text-sm font-semibold text-white hover:bg-primary-700"
                    >
                        <Download className="h-4 w-4" /> Descargar
                    </a>
                </>
            }
        >
            <div className="space-y-3">
                {vista.formatos.length > 1 && (
                    <PestanasModal
                        value={actual.key}
                        onChange={setFormato}
                        items={vista.formatos.map((f) => ({
                            key: f.key,
                            label: f.label,
                            icon: ICONOS[f.key] ?? FileText,
                        }))}
                    />
                )}
                <iframe
                    key={actual.url}
                    ref={marco}
                    src={`${actual.url}#navpanes=0&view=FitH`}
                    title={`${vista.titulo} · ${actual.label}`}
                    className="h-[70vh] w-full rounded-lg border border-slate-200 bg-slate-100"
                />
            </div>
        </Modal>
    );
}

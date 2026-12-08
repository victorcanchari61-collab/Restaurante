import {
    Calendar,
    CalendarCheck,
    Car,
    CircleDot,
    FileText,
    Handshake,
    Lock,
    Package,
    PackageCheck,
    Phone,
    Scale,
    Store,
    StickyNote,
    Truck,
    User,
    UserCheck,
    Wallet,
} from 'lucide-react';
import Button from './Button';
import Modal from './Modal';

/** Ícono de cada dato de cabecera, según su etiqueta. Lo que no figura usa un ícono neutro. */
const ICONOS = {
    Cliente: User,
    Fecha: Calendar,
    Pago: Wallet,
    Entrega: Truck,
    Estado: CircleDot,
    'Almacén': Store,
    'Stock base': Package,
    Reservado: Lock,
    Disponible: PackageCheck,
    Motivo: FileText,
    Transporte: Truck,
    Placa: Car,
    Conductor: User,
    Bultos: Package,
    Peso: Scale,
    'Presté a': Handshake,
    'Me prestó': Handshake,
    'Doc.': FileText,
    'Tel.': Phone,
    'Registró': UserCheck,
    'Devuelto el': CalendarCheck,
    'Obs.': StickyNote,
};

/**
 * Detalle de un documento: se abre al tocar una fila de la lista. En el celular
 * sube como hoja inferior y muestra tarjetas; desde `md`, una ventana con la tabla.
 *
 * summary:  [{ label, value }] — datos de cabecera del documento (opcional)
 * children: las líneas (tabla desde `md` y <LineCards /> en el celular)
 */
export default function DetalleSheet({ open, onClose, title, summary, children }) {
    return (
        <Modal
            open={open}
            onClose={onClose}
            title={title}
            size="3xl"
            footer={
                <Button variant="secondary" onClick={onClose}>
                    Cerrar
                </Button>
            }
        >
            {summary?.length > 0 && (
                <dl className="mb-4 divide-y divide-primary-100 rounded-xl border border-primary-100 bg-primary-50/60 px-3 text-sm">
                    {summary.map((s) => {
                        const Icono = ICONOS[s.label] ?? FileText;
                        return (
                            <div key={s.label} className="flex items-center gap-3 py-2">
                                <Icono className="h-4 w-4 shrink-0 text-primary-600" aria-hidden="true" />
                                <dt className="text-warm-500">{s.label}</dt>
                                <dd className="ml-auto text-right font-medium text-warm-900">{s.value ?? '—'}</dd>
                            </div>
                        );
                    })}
                </dl>
            )}
            {children}
        </Modal>
    );
}

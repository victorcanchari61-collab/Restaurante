import { cn } from './cn';

/** El icono que va dentro de un campo, a la izquierda. */
export default function CampoIcono({ icono: Icono, className = 'text-primary-600' }) {
    if (!Icono) return null;

    return (
        <Icono
            aria-hidden="true"
            className={cn('pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2', className)}
        />
    );
}

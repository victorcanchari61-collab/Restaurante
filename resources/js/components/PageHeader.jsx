import { Plus } from 'lucide-react';
import { createContext, useContext, useLayoutEffect } from 'react';
import { VistaEnFondoContexto } from './accesos/contextos';
import { Button, cn } from './ui';

/** Lo que el Layout presta a la cabecera de la vista: la cuenta (cuando no tiene franja propia) y cómo avisar que la muestra. */
export const CabeceraContexto = createContext(null);

/**
 * La cuenta (buscador y usuario) en la fila del título de la vista. Con las pestañas en columna arriba no
 * queda nada más: así no se gasta una franja entera solo en la cuenta.
 */
export function CuentaEnCabecera({ className }) {
    const cabecera = useContext(CabeceraContexto);
    const enFondo = useContext(VistaEnFondoContexto);
    const registrar = cabecera?.registrar;

    // Antes de pintar, para que el Layout no muestre un instante su propia franja.
    useLayoutEffect(() => {
        if (registrar && !enFondo) return registrar();
    }, [registrar, enFondo]);

    if (!cabecera?.cuenta || enFondo) return null;
    return <div className={cn('flex shrink-0 items-center gap-2', className)}>{cabecera.cuenta}</div>;
}

export default function PageHeader({ title, actions }) {
    return (
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h1 className="text-xl font-bold tracking-tight text-warm-900">{title}</h1>
            <div className="flex flex-wrap items-center gap-2">
                {actions && (
                    // Los accesos rápidos del menú buscan aquí los botones de la vista.
                    <div data-acciones-cabecera className="flex items-center gap-2">
                        {actions}
                    </div>
                )}
                <CuentaEnCabecera />
            </div>
        </div>
    );
}

export function CreateButton({ children = 'Crear', ...props }) {
    return (
        <Button {...props}>
            <Plus className="h-4 w-4" />
            {children}
        </Button>
    );
}

import { Plus } from 'lucide-react';
import { Button } from './ui';

export default function PageHeader({ title, actions }) {
    return (
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
            <h1 className="text-xl font-bold tracking-tight text-warm-900">{title}</h1>
            {actions && (
                // Los accesos rápidos del menú buscan aquí los botones de la vista.
                <div data-acciones-cabecera className="flex items-center gap-2">
                    {actions}
                </div>
            )}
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

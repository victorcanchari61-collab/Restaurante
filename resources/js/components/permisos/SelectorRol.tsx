import { cn } from '@/components/ui/cn';
import { SUPER_ADMIN, type Rol } from './catalogo';

/** Los roles como píldoras, para elegir cuál se configura. */
export default function SelectorRol({
    roles,
    rolId,
    onRol,
}: {
    roles: Rol[];
    rolId: number | undefined;
    onRol: (id: number) => void;
}) {
    return (
        <div
            role="tablist"
            aria-label="Rol a configurar"
            className="inline-flex flex-wrap gap-1 rounded-full bg-gray-100 p-1"
        >
            {roles.map((r) => (
                <button
                    key={r.id}
                    type="button"
                    role="tab"
                    aria-selected={rolId === r.id}
                    onClick={() => onRol(r.id)}
                    className={cn(
                        'cursor-pointer rounded-full px-4 py-1.5 text-sm font-semibold transition-colors',
                        rolId === r.id ? 'bg-white text-primary-700 shadow-sm' : 'text-gray-500 hover:text-gray-800',
                    )}
                >
                    {r.name}
                    <span className="ml-1.5 text-xs font-normal text-gray-400">
                        {r.name === SUPER_ADMIN ? 'todo' : (r.permissions?.length ?? 0)}
                    </span>
                </button>
            ))}
        </div>
    );
}

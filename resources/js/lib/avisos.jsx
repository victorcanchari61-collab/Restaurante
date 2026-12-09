import { usePage } from '@inertiajs/react';
import { cn } from '@/components/ui/cn';

/** Cuántas cosas esperan al usuario en cada vista del menú (por su `to`). */
export function useAvisos() {
    const avisos = usePage().props.avisos ?? {};
    return (to) => avisos[to] ?? 0;
}

/** El número rojo junto a una vista del menú; no se dibuja en cero. */
export function Contador({ n, className }) {
    if (!n) return null;
    return (
        <span
            aria-label={`${n} pendientes`}
            className={cn(
                'inline-flex h-[18px] min-w-[18px] shrink-0 items-center justify-center rounded-full bg-red-600 px-1 text-[10px] font-bold text-white',
                className,
            )}
        >
            {n > 99 ? '99+' : n}
        </span>
    );
}

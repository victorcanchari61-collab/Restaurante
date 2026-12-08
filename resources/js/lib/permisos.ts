import { usePage } from '@inertiajs/react';
import type { SharedProps } from '@/types';

export function usePermisos() {
    const { auth } = usePage<SharedProps>().props;

    return (permiso: string) => auth.permissions.includes(permiso);
}

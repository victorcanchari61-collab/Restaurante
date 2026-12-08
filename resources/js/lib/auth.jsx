import { router, usePage } from '@inertiajs/react';

/**
 * La cuenta con la que se entró, como la esperan los componentes copiados de brother:
 * el usuario (con sus permisos) y cómo cerrar la sesión. Aquí lo da Inertia, no un token.
 */
export function useAuth() {
    const { props } = usePage();
    const user = props.auth?.user ? { ...props.auth.user, permisos: props.auth.permissions ?? [] } : null;

    return { user, logout: () => router.post('/logout') };
}

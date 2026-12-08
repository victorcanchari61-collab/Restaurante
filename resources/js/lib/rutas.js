import { router, usePage } from '@inertiajs/react';

/** La ruta abierta, sin la consulta (lo que daba useLocation de react-router). */
export function useLocation() {
    const { url } = usePage();
    return { pathname: url.split('?')[0] };
}

/** Ir a otra vista con Inertia (lo que daba useNavigate de react-router). */
export function useNavigate() {
    return (to, opciones = {}) => router.visit(to, { replace: Boolean(opciones.replace) });
}

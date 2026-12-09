import { router, usePage, usePoll } from '@inertiajs/react';
import type { ReloadOptions } from '@inertiajs/core';
import { useConnectionStatus, useEcho } from '@laravel/echo-react';
import { useEffect, useRef } from 'react';

interface Cambio {
    modulo: string;
    sucursal_id: number | null;
}

/** Entre un refresco y el siguiente: varios avisos seguidos se juntan en uno. */
const ESPERA = 1200;

/**
 * Escucha los avisos de cambios del servidor (WebSocket) y vuelve a pedir los datos de la
 * pantalla abierta, sin tocar lo que se está escribiendo. Un cambio de otra sucursal no
 * refresca una pantalla de sucursal; si la pestaña está oculta, espera a que se vea.
 */
export function useEnVivo() {
    const { props } = usePage<{ sucursal?: { id: number } | null }>();
    const sucursal = props.sucursal?.id ?? null;
    const pendiente = useRef(false);
    const ultimo = useRef(0);
    const timer = useRef<number | null>(null);

    const refrescar = () => {
        if (timer.current !== null) return;
        if (document.hidden) {
            pendiente.current = true;
            return;
        }
        const falta = Math.max(0, ultimo.current + ESPERA - Date.now());
        timer.current = window.setTimeout(() => {
            timer.current = null;
            ultimo.current = Date.now();
            router.reload({ async: true });
        }, falta);
    };

    useEcho<Cambio>('cambios', '.cambio', (c) => {
        if (c.sucursal_id !== null && sucursal !== null && c.sucursal_id !== sucursal) return;
        refrescar();
    });

    useEffect(() => {
        const alVolver = () => {
            if (document.hidden || !pendiente.current) return;
            pendiente.current = false;
            refrescar();
        };
        document.addEventListener('visibilitychange', alVolver);
        return () => {
            document.removeEventListener('visibilitychange', alVolver);
            if (timer.current !== null) window.clearTimeout(timer.current);
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);
}

/**
 * Consulta cada `intervalo` ms solo si no hay conexión en vivo (Reverb apagado o sin red):
 * con la conexión, los avisos ya refrescan la pantalla.
 */
export function useRespaldo(intervalo: number, opciones: ReloadOptions) {
    const estado = useConnectionStatus();
    const { start, stop } = usePoll(intervalo, opciones, { autoStart: false });

    useEffect(() => {
        if (estado === 'connected') stop();
        else start();
        return stop;
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [estado]);
}

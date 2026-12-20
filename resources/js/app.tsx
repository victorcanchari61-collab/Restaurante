import '../css/app.css';
import { createInertiaApp, router, socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';
import type { AuthorizerCallback } from 'pusher-js';

// Los avisos en vivo llegan por Reverb a través del mismo dominio de la página (el servidor web
// pasa /app/ a Reverb), así una tablet en la red no necesita otro puerto. Cada petición manda su
// socket para no avisarse a sí misma.
const seguro = typeof window !== 'undefined' && window.location.protocol === 'https:';
const puerto = typeof window !== 'undefined' ? Number(window.location.port) || (seguro ? 443 : 80) : 80;
configureEcho({
    broadcaster: 'reverb',
    namespace: false,
    wsHost: typeof window !== 'undefined' ? window.location.hostname : undefined,
    wsPort: puerto,
    wssPort: puerto,
    forceTLS: seguro,
    enabledTransports: ['ws', 'wss'],
    // El token CSRF se lee de la cookie en cada pedido: cambia al iniciar sesión.
    authorizer: (channel: { name: string }) => ({
        authorize: (socketId: string, listo: AuthorizerCallback) => {
            const xsrf = document.cookie.match(/(?:^|; )XSRF-TOKEN=([^;]*)/)?.[1];
            fetch('/broadcasting/auth', {
                method: 'POST',
                credentials: 'same-origin',
                headers: {
                    Accept: 'application/json',
                    'Content-Type': 'application/x-www-form-urlencoded',
                    'X-XSRF-TOKEN': xsrf ? decodeURIComponent(xsrf) : '',
                },
                body: new URLSearchParams({ socket_id: socketId, channel_name: channel.name }),
            })
                .then((r) => (r.ok ? r.json() : Promise.reject(new Error(`auth ${r.status}`))))
                .then((datos) => listo(null, datos))
                .catch((e: Error) => listo(e, null));
        },
    }),
});
socketId.resolveUsing(() => echo().socketId());

// Página vencida (token CSRF viejo, sesión expirada): en vez del error 419, se recarga la
// página y el servidor manda al login si hace falta.
router.on('httpException', (event) => {
    if (event.detail.response.status !== 419) return;
    window.location.reload();
    return false;
});

void createInertiaApp({
    serverHead: true,
    // Sin barra de carga arriba al cambiar de vista: las pestañas ya muestran la vista nueva.
    progress: false,
});

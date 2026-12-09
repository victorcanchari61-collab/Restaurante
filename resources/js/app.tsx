import '../css/app.css';
import { createInertiaApp, socketId } from '@inertiajs/react';
import { configureEcho, echo } from '@laravel/echo-react';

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
});
socketId.resolveUsing(() => echo().socketId());

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#2563eb',
    },
});

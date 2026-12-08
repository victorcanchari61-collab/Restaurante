import { useEffect, useState } from 'react';

/**
 * Tema de la pantalla: claro, oscuro o el del sistema (sigue al de Windows,
 * macOS o el celular). Se recuerda en este navegador. El <head> de la página
 * lo aplica antes de dibujar, para que no parpadee.
 */
export const TEMAS = ['claro', 'oscuro', 'sistema'];

const CLAVE = 'tema';
const consulta = () => window.matchMedia('(prefers-color-scheme: dark)');

const guardado = () => {
    try {
        const t = localStorage.getItem(CLAVE);
        return TEMAS.includes(t) ? t : 'sistema';
    } catch {
        return 'sistema';
    }
};

function aplicar(tema) {
    const oscuro = tema === 'oscuro' || (tema === 'sistema' && consulta().matches);
    document.documentElement.dataset.tema = oscuro ? 'oscuro' : 'claro';
}

export function useTema() {
    const [tema, setTema] = useState(guardado);

    useEffect(() => {
        aplicar(tema);
        try {
            localStorage.setItem(CLAVE, tema);
        } catch {
            /* sin almacenamiento: vale para esta visita */
        }
        if (tema !== 'sistema') return undefined;

        const mq = consulta();
        const cambio = () => aplicar('sistema');
        mq.addEventListener('change', cambio);
        return () => mq.removeEventListener('change', cambio);
    }, [tema]);

    return [tema, setTema];
}

import { useCallback, useState } from 'react';

/** Cómo se navega: menú lateral, barra fija abajo o barra arriba. */
const FORMATOS = ['lateral', 'barra', 'superior'];
const LADOS = ['izquierda', 'derecha'];

function leer(clave, permitidos, porDefecto) {
    try {
        const guardado = localStorage.getItem(clave);
        return permitidos.includes(guardado) ? guardado : porDefecto;
    } catch {
        return porDefecto;
    }
}

/**
 * El formato de navegación elegido, recordado en este navegador bajo `clave`
 * (con el id del usuario: al cambiar de cuenta se lee el de la otra).
 */
export function useFormatoNavegacion(clave) {
    const [estado, setEstado] = useState(() => ({
        clave,
        formato: leer(clave, FORMATOS, 'lateral'),
    }));

    // Otra cuenta en el mismo navegador: se lee su preferencia, no la anterior.
    if (estado.clave !== clave) {
        setEstado({ clave, formato: leer(clave, FORMATOS, 'lateral') });
    }

    const cambiar = useCallback(
        (formato) => {
            setEstado({ clave, formato });
            try {
                localStorage.setItem(clave, formato);
            } catch {
                // Modo privado: rige en esta sesión, solo no se recuerda.
            }
        },
        [clave],
    );

    return [estado.formato, cambiar];
}

/** De qué lado de la pantalla va el menú lateral. */
export function useLadoNavegacion(clave) {
    const [estado, setEstado] = useState(() => ({
        clave,
        lado: leer(clave, LADOS, 'izquierda'),
    }));

    if (estado.clave !== clave) {
        setEstado({ clave, lado: leer(clave, LADOS, 'izquierda') });
    }

    const cambiar = useCallback(
        (lado) => {
            setEstado({ clave, lado });
            try {
                localStorage.setItem(clave, lado);
            } catch {
                // Modo privado: rige en esta sesión, solo no se recuerda.
            }
        },
        [clave],
    );

    return [estado.lado, cambiar];
}

/** Si la barra inferior se esconde sola y vuelve al acercar el mouse al borde de abajo. */
export function useOcultarBarra(clave) {
    const [estado, setEstado] = useState(() => ({ clave, ocultar: leer(clave, ['si', 'no'], 'no') === 'si' }));

    if (estado.clave !== clave) {
        setEstado({ clave, ocultar: leer(clave, ['si', 'no'], 'no') === 'si' });
    }

    const cambiar = useCallback(
        (ocultar) => {
            setEstado({ clave, ocultar });
            try {
                localStorage.setItem(clave, ocultar ? 'si' : 'no');
            } catch {
                // Modo privado: rige en esta sesión, solo no se recuerda.
            }
        },
        [clave],
    );

    return [estado.ocultar, cambiar];
}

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

/** Una preferencia de la navegación guardada en este navegador; `permitidos` son sus valores posibles. */
function usePreferencia(clave, permitidos, porDefecto) {
    const [estado, setEstado] = useState(() => ({ clave, valor: leer(clave, permitidos, porDefecto) }));

    if (estado.clave !== clave) {
        setEstado({ clave, valor: leer(clave, permitidos, porDefecto) });
    }

    const cambiar = useCallback(
        (valor) => {
            setEstado({ clave, valor });
            try {
                localStorage.setItem(clave, valor);
            } catch {
                // Modo privado: rige en esta sesión, solo no se recuerda.
            }
        },
        [clave],
    );

    return [estado.valor, cambiar];
}

/** Si algo flotante (la barra inferior, la columna de pestañas) se esconde solo y vuelve al acercar el mouse. */
export function useAutoOcultar(clave, porDefecto = false) {
    const [valor, cambiar] = usePreferencia(clave, ['si', 'no'], porDefecto ? 'si' : 'no');
    return [valor === 'si', useCallback((ocultar) => cambiar(ocultar ? 'si' : 'no'), [cambiar])];
}

/** Dónde van las pestañas con la barra inferior: en la franja de arriba o en una columna flotante a un costado. */
export function usePosicionPestanas(clave) {
    return usePreferencia(clave, ['arriba', 'izquierda', 'derecha'], 'arriba');
}

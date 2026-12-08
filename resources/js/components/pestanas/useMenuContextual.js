import { useCallback, useState } from 'react';

/** El estado de un menú contextual: dónde está abierto y sobre qué. */
export function useMenuContextual() {
    const [estado, setEstado] = useState(null);
    const abrir = useCallback((e, dato) => {
        e.preventDefault();
        setEstado({ x: e.clientX, y: e.clientY, dato });
    }, []);
    const cerrar = useCallback(() => setEstado(null), []);
    return { estado, abrir, cerrar };
}

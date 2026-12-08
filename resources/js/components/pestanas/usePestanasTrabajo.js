import { useCallback, useEffect, useMemo, useReducer, useRef } from 'react';
import { guardarPestanas, leerPestanas, pestanasIniciales, reductorPestanas } from './estadoPestanas';

const cualquiera = () => true;

/**
 * Las pestañas de trabajo, sincronizadas con la URL en los dos sentidos:
 * la URL manda al llegar a una vista; la pestaña activa manda al abrir,
 * cerrar o enfocar una pestaña. Se recuerdan por usuario.
 */
export function usePestanasTrabajo({
    claveRuta,
    onNavegar,
    claveGuardado,
    esValida = cualquiera,
    maximo = 12,
    inicio = '/dashboard',
}) {
    const reductor = useMemo(() => reductorPestanas(maximo), [maximo]);
    const [estado, despachar] = useReducer(reductor, undefined, () =>
        pestanasIniciales({ guardadas: leerPestanas(claveGuardado), claveRuta, esValida, maximo, inicio }),
    );

    // Lo último que dijo la URL, para que el efecto de abajo no dependa de ella.
    const ruta = useRef({ claveRuta, onNavegar });
    useEffect(() => {
        ruta.current = { claveRuta, onNavegar };
    });

    // URL → pestañas
    useEffect(() => {
        if (esValida(claveRuta)) despachar({ tipo: 'ir', clave: claveRuta });
    }, [claveRuta, esValida]);

    /** La dirección exacta pedida al abrir una pestaña, cuando no es la de la vista (p. ej. su formulario de alta). */
    const destino = useRef(null);

    // Pestañas → URL
    useEffect(() => {
        const pedido = destino.current;
        destino.current = null;
        if (estado.activa === ruta.current.claveRuta) return;
        ruta.current.onNavegar(pedido?.clave === estado.activa ? pedido.ruta : estado.activa);
    }, [estado.activa]);

    useEffect(() => guardarPestanas(claveGuardado, estado), [claveGuardado, estado]);

    const abrir = useCallback((clave, rutaPedida = clave) => {
        destino.current = { clave, ruta: rutaPedida };
        despachar({ tipo: 'abrir', clave });
    }, []);
    const cerrar = useCallback((clave) => despachar({ tipo: 'cerrar', clave }), []);
    const cerrarOtras = useCallback((clave) => despachar({ tipo: 'cerrarOtras', clave }), []);
    const cerrarDerecha = useCallback((clave) => despachar({ tipo: 'cerrarDerecha', clave }), []);
    const mover = useCallback((clave, a) => despachar({ tipo: 'mover', clave, a }), []);

    return {
        claves: estado.claves,
        activa: estado.activa,
        maximo,
        caben: estado.claves.length < maximo,
        abrir,
        cerrar,
        cerrarOtras,
        cerrarDerecha,
        mover,
    };
}

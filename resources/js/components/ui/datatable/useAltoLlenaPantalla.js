import { useLayoutEffect, useState } from 'react';

/** Alto mínimo del cuerpo: cuando la tabla es lo último de la página y cuando la vista pone algo debajo. */
const ALTO_MINIMO = 140;
const ALTO_MINIMO_CON_DETALLE = 280;
/** Hasta aquí, lo que hay bajo el cuerpo es solo el pie de paginación y el margen de la página. */
const SOLO_PIE = 140;
/** Lo mínimo entre la paginación y la barra inferior para ponerla a su costado. */
const SEPARACION_BARRA = 12;

/**
 * El cuerpo de la tabla ocupa lo que queda de la ventana: se mide dónde está de
 * verdad y lo que va debajo, y se vuelve a medir cuando la página cambia.
 *
 * Con la barra de navegación abajo, si la paginación entra a su costado baja
 * hasta la altura de la barra y la tabla se queda con ese alto.
 */
export function useAltoLlenaPantalla({ activo, cuerpo, pie, filas, paginas }) {
    const [alto, setAlto] = useState(null);
    const [pieBajado, setPieBajado] = useState(0);

    useLayoutEffect(() => {
        const el = cuerpo.current;
        if (!activo || !el) return undefined;

        const calcular = () => {
            const caja = el.getBoundingClientRect();
            const main = el.closest('main');
            // Oculta (tarjetas del celular) o dentro de una ventana: no se fija el alto.
            if (caja.width === 0 || !main || el.closest('[role="dialog"]')) {
                setAlto(null);
                setPieBajado(0);
                return;
            }

            const ultimo = [...main.children].reverse().find((hijo) => hijo.getBoundingClientRect().height > 0);
            if (!ultimo) return;
            const relleno = parseFloat(getComputedStyle(main).paddingBottom) || 0;
            // La paginación bajada puede asomar fuera de su contenedor: dentro de una columna
            // (tabla con tarjetas al costado) su margen negativo lo encoge en vez de salir de él.
            // Sin contarla, el alto oscilaba entre dos valores y la pantalla parpadeaba.
            const finPie = pie.current?.getBoundingClientRect().bottom ?? 0;
            const fondo = Math.max(ultimo.getBoundingClientRect().bottom, finPie);
            const debajo =
                Math.max(0, fondo - caja.bottom) +
                (parseFloat(getComputedStyle(ultimo).marginBottom) || 0) +
                relleno;

            let bajar = 0;
            const barra = document.querySelector('[data-barra-inferior]');
            const botones = pie.current?.querySelector('nav');
            if (barra && botones) {
                const esLoUltimo = Math.abs(finPie - fondo) < 2;
                const alCostado =
                    botones.getBoundingClientRect().left > barra.getBoundingClientRect().right + SEPARACION_BARRA;
                if (esLoUltimo && alCostado) bajar = Math.max(0, relleno - 16);
            }
            setPieBajado(bajar);

            const minimo = debajo - relleno > SOLO_PIE ? ALTO_MINIMO_CON_DETALLE : ALTO_MINIMO;
            setAlto(Math.max(minimo, Math.floor(window.innerHeight - caja.top - window.scrollY - debajo - 1 + bajar)));
        };

        calcular();
        window.addEventListener('resize', calcular);
        const observador = new ResizeObserver(calcular);
        observador.observe(document.body);
        const barra = document.querySelector('[data-barra-inferior]');
        if (barra) observador.observe(barra);
        const botones = pie.current?.querySelector('nav');
        if (botones) observador.observe(botones);
        return () => {
            window.removeEventListener('resize', calcular);
            observador.disconnect();
        };
    }, [activo, cuerpo, pie, filas, paginas]);

    return { alto: activo ? alto : null, pieBajado: activo ? pieBajado : 0 };
}

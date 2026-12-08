import { useContext, useEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import { ACCESOS_RAPIDOS } from './accesosRapidos';
import { AccesoRapidoContexto } from './contextos';
import PanelAccesos from './PanelAccesos';

/** Al ir de la lista al panel el mouse cruza un hueco: se espera un poco antes de cerrarlo. */
const GRACIA_CIERRE = 180;

/**
 * Al pasar el mouse por una vista del menú, al lado sale un panel con los botones
 * de su cabecera. Lo usan el submenú flotante y el menú lateral abierto.
 *
 * Quien lo usa llama a `entrar` al pasar por un renglón y a `salir` al dejar la
 * lista, y pinta `panel`.
 *
 *   onAbrirVista — abre una vista, como al elegirla en el menú
 *   onElegido    — tras elegir un acceso (el submenú se cierra)
 */
export function useAccesosAlPasar({ onAbrirVista, onElegido }) {
    const usarAcceso = useContext(AccesoRapidoContexto);
    const refPanel = useRef(null);
    const [abierto, setAbierto] = useState(null);

    const temporizador = useRef(undefined);
    const seguir = () => window.clearTimeout(temporizador.current);
    const salir = () => {
        seguir();
        temporizador.current = window.setTimeout(() => setAbierto(null), GRACIA_CIERRE);
    };
    useEffect(() => () => window.clearTimeout(temporizador.current), []);

    // Si la página o la lista se mueven, el renglón ya no está donde se midió.
    useEffect(() => {
        if (!abierto) return undefined;
        const soltar = () => setAbierto(null);
        const alDesplazar = (e) => {
            if (!refPanel.current?.contains(e.target)) soltar();
        };
        window.addEventListener('scroll', alDesplazar, true);
        window.addEventListener('resize', soltar);
        return () => {
            window.removeEventListener('scroll', alDesplazar, true);
            window.removeEventListener('resize', soltar);
        };
    }, [abierto]);

    const entrar = (item, sys, fila, borde) => {
        // En pantallas táctiles no hay "pasar el mouse": el toque entra a la vista.
        if (!window.matchMedia('(hover: hover)').matches) return;
        seguir();
        setAbierto(ACCESOS_RAPIDOS[item.to] ? { item, sys, fila, borde } : null);
    };

    const elegir = (acceso) => {
        const vista = abierto.item.to;
        setAbierto(null);
        onElegido?.();
        usarAcceso?.(vista, acceso, onAbrirVista);
    };

    const panel = abierto
        ? createPortal(
              <PanelAccesos
                  refPanel={refPanel}
                  abierto={abierto}
                  accesos={ACCESOS_RAPIDOS[abierto.item.to]}
                  onEntrar={seguir}
                  onSalir={salir}
                  onElegir={elegir}
              />,
              document.body,
          )
        : null;

    return {
        /** Si la vista tiene accesos (para marcar su renglón). */
        tieneAccesos: (to) => Boolean(ACCESOS_RAPIDOS[to]),
        /** Si el panel abierto es el de esta vista. */
        mostrando: (to) => abierto?.item.to === to,
        entrar,
        salir,
        /** Para que un clic dentro del panel no cuente como "fuera" del submenú. */
        refPanel,
        panel,
    };
}

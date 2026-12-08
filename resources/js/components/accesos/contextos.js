import { createContext } from 'react';

/** Cómo se usa un acceso rápido del menú: (vista, acceso, abrirVista) => void. */
export const AccesoRapidoContexto = createContext(null);

/**
 * La vista que lo consume está montada en el fondo, solo para usar uno de sus
 * botones: { sys } es el color de su módulo, que sus ventanas conservan aunque
 * se vean encima de otra vista.
 */
export const VistaEnFondoContexto = createContext(null);

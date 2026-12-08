import { createContext } from 'react';

/**
 * El filtro de la tarjeta elegida: { etiqueta, aviso, coincide(fila), quitar() } o
 * null. Lo pone la columna de tarjetas y lo aplica la tabla que va a su lado.
 */
export const FiltroTarjetaContexto = createContext(null);

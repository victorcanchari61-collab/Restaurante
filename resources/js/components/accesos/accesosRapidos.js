/**
 * Botones de cabecera que el menú ofrece al pasar el mouse por una vista, por ruta.
 * Por ahora ninguna vista los tiene; se agregan aquí como en brother.
 */
export const ACCESOS_RAPIDOS = {};

export function pulsarAccesoRapido(_vista, _acceso, irALaVista) {
    irALaVista();
    return () => {};
}

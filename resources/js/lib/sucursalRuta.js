/**
 * La misma vista en otra sucursal: /sucursales/1/tomas-inventario/7 → /sucursales/2/tomas-inventario.
 * Lo que va después de la vista es de la sucursal anterior y se deja. Una ruta que no es de una
 * sucursal da null: se queda donde está.
 */
export function enOtraSucursal(url, id) {
    const vista = url.split(/[?#]/)[0].match(/^\/sucursales\/\d+\/([^/]+)/);
    return vista ? `/sucursales/${id}/${vista[1]}` : null;
}

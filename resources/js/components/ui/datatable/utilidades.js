/** Funciones puras de la tabla: texto comparable, valores de celda y paginación. */

/** Texto comparable: sin acentos y en minúsculas, para que "razon" encuentre "Razón". */
export const comoTexto = (valor) =>
    (valor == null ? '' : String(valor))
        .normalize('NFD')
        .replace(/[̀-ͯ]/g, '')
        .toLowerCase();

/** Texto plano de lo que una columna pinta, para que una celda con `render` también se pueda buscar. */
function textoPlano(nodo, profundidad = 0) {
    if (nodo == null || typeof nodo === 'boolean' || profundidad > 6) return '';
    if (typeof nodo === 'string' || typeof nodo === 'number') return String(nodo);
    if (Array.isArray(nodo)) return nodo.map((n) => textoPlano(n, profundidad + 1)).join(' ');

    const props = nodo.props;
    if (!props) return '';
    return [props.children, props.value, props.label]
        .map((p) => textoPlano(p, profundidad + 1))
        .filter(Boolean)
        .join(' ');
}

const CLAVES_TEXTO = ['name', 'nombre', 'label', 'razon_social', 'descripcion', 'title', 'codigo'];

/** Valor de una celda: el campo simple, el nombre del objeto relacionado o lo que se ve en pantalla. */
function valorDeCelda(fila, col) {
    const crudo = fila[col.key];
    if (crudo !== null && crudo !== undefined && typeof crudo !== 'object') return crudo;

    if (crudo && typeof crudo === 'object' && !Array.isArray(crudo)) {
        const clave = CLAVES_TEXTO.find((k) => typeof crudo[k] === 'string');
        if (clave) return crudo[clave];
    }

    return col.render ? textoPlano(col.render(fila)) : (crudo ?? '');
}

export const valorDeBusqueda = (fila, col) =>
    col.getSearchValue ? col.getSearchValue(fila) : valorDeCelda(fila, col);

export const valorDeOrden = (fila, col) =>
    col.getSortValue ? col.getSortValue(fila) : valorDeCelda(fila, col);

const colador = new Intl.Collator('es', { numeric: true, sensitivity: 'base' });

export function comparar(a, b) {
    if (a == null && b == null) return 0;
    if (a == null) return 1;
    if (b == null) return -1;
    if (typeof a === 'number' && typeof b === 'number') return a - b;
    return colador.compare(String(a), String(b));
}

/** El ancho declarado en píxeles ('110px' o 110), o null si la columna se reparte el espacio. */
export function anchoEnPx(ancho) {
    if (typeof ancho === 'number') return ancho;
    if (typeof ancho === 'string' && ancho.endsWith('px')) return parseFloat(ancho);
    return null;
}

/**
 * Números de página con puntos suspensivos. Con muchas páginas siempre son 7
 * casillas, para que los botones no cambien de lugar al navegar.
 */
export function numerosDePagina(actual, total) {
    if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
    if (actual <= 4) return [1, 2, 3, 4, 5, '...', total];
    if (actual >= total - 3) return [1, '...', total - 4, total - 3, total - 2, total - 1, total];
    return [1, '...', actual - 1, actual, actual + 1, '...', total];
}

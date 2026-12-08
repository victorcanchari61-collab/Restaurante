/** Los módulos con color propio (ver resources/css/themes.css). */
const SISTEMAS = ['brand', 'ventas', 'catalogo', 'compras', 'inventario', 'tesoreria', 'reportes', 'gestion'];

/**
 * El degradado de cada módulo para el trazo de sus iconos. Se monta una sola vez
 * en la estructura de la aplicación.
 */
export function DegradadosIconos() {
    return (
        <svg width="0" height="0" aria-hidden="true" focusable="false" className="pointer-events-none absolute">
            <defs>
                {SISTEMAS.map((sys) => (
                    // Coordenadas del dibujo (24x24): así también se pintan los trazos rectos.
                    <linearGradient
                        key={sys}
                        id={`icono-${sys}`}
                        data-sys={sys}
                        gradientUnits="userSpaceOnUse"
                        x1="3"
                        y1="3"
                        x2="21"
                        y2="21"
                    >
                        <stop offset="0" style={{ stopColor: 'var(--grad-start)' }} />
                        <stop offset="1" style={{ stopColor: 'var(--grad-end)' }} />
                    </linearGradient>
                ))}
            </defs>
        </svg>
    );
}

/** Un icono pintado con los dos colores de su módulo. */
export function IconoModulo({ icon: Icono, sys = 'brand', ...props }) {
    return <Icono {...props} stroke={`url(#icono-${sys})`} />;
}

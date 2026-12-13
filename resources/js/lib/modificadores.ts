/** Lo que se elige al pedir un plato: las opciones de sus modificadores y, si es combo, un plato por grupo. */

export interface OpcionElegible {
    id: number;
    nombre: string;
    precio: string;
}

export interface ModificadorElegible {
    id: number;
    nombre: string;
    minimo: number;
    maximo: number;
    obligatorio: boolean;
    opciones: OpcionElegible[];
}

/** Un grupo del combo; cada plato lleva el id de su componente y su extra como precio. */
export interface GrupoCombo {
    nombre: string;
    platos: OpcionElegible[];
}

export interface PlatoElegible {
    id: number;
    nombre: string;
    precio: string;
    modificadores: ModificadorElegible[];
    combo: GrupoCombo[];
}

export interface Elegido {
    opciones: number[];
    componentes: number[];
}

/** La copia de lo elegido que guarda cada plato pedido. */
export interface Eleccion {
    opcion_id?: number;
    componente_id?: number;
    producto_id?: number;
    grupo: string;
    nombre: string;
    precio: string;
}

/** Cómo viene un producto en la carta del POS (los modelos completos). */
export interface ProductoConOpciones {
    id: number;
    nombre: string;
    precio: string;
    tipo?: string;
    modificadores?: (Omit<ModificadorElegible, 'opciones'> & { opciones?: OpcionElegible[] | null })[] | null;
    componentes?:
        | { id: number; grupo: string; extra: string; producto?: { nombre: string; activo: boolean } | null }[]
        | null;
}

/** Lleva un producto de la carta del POS a la forma de la carta pública. */
export function elegibleDe(p: ProductoConOpciones): PlatoElegible {
    const combo: GrupoCombo[] = [];
    if (p.tipo === 'combo') {
        for (const c of p.componentes ?? []) {
            let grupo = combo.find((g) => g.nombre === c.grupo);
            if (!grupo) {
                grupo = { nombre: c.grupo, platos: [] };
                combo.push(grupo);
            }
            if (c.producto?.activo) grupo.platos.push({ id: c.id, nombre: c.producto.nombre, precio: c.extra });
        }
    }

    return {
        id: p.id,
        nombre: p.nombre,
        precio: p.precio,
        modificadores: (p.modificadores ?? [])
            .map((m) => ({ ...m, opciones: m.opciones ?? [] }))
            .filter((m) => m.opciones.length > 0),
        combo,
    };
}

export const tieneOpciones = (p: PlatoElegible) => p.modificadores.length > 0 || p.combo.length > 0;

/** Lo elegido de entrada: en cada grupo del combo con un solo plato, ese plato. */
export const elegidoInicial = (p: PlatoElegible): Elegido => ({
    opciones: [],
    componentes: p.combo.filter((g) => g.platos.length === 1).map((g) => g.platos[0].id),
});

export const minimoAElegir = (m: ModificadorElegible) => (m.obligatorio ? Math.max(m.minimo, 1) : m.minimo);

/** Qué falta para poder pedir el plato, con las mismas reglas que el servidor; null si nada. */
export function faltaPorElegir(p: PlatoElegible, e: Elegido): string | null {
    for (const g of p.combo) {
        const n = g.platos.filter((x) => e.componentes.includes(x.id)).length;
        if (g.platos.length === 0) return `No queda ${g.nombre} disponible.`;
        if (n !== 1) return `Elige 1 en ${g.nombre}.`;
    }
    for (const m of p.modificadores) {
        const n = m.opciones.filter((o) => e.opciones.includes(o.id)).length;
        const minimo = minimoAElegir(m);
        if ((m.obligatorio || n > 0) && n < minimo)
            return minimo === 1 ? `Elige ${m.nombre}.` : `Elige al menos ${minimo} en ${m.nombre}.`;
        if (n > m.maximo) return `Elige como máximo ${m.maximo} en ${m.nombre}.`;
    }
    return null;
}

/** La copia de lo elegido, en el orden del servidor: primero los platos del combo. */
export function eleccionesDe(p: PlatoElegible, e: Elegido): Eleccion[] {
    return [
        ...p.combo.flatMap((g) =>
            g.platos
                .filter((x) => e.componentes.includes(x.id))
                .map((x) => ({ componente_id: x.id, grupo: g.nombre, nombre: x.nombre, precio: x.precio })),
        ),
        ...p.modificadores.flatMap((m) =>
            m.opciones
                .filter((o) => e.opciones.includes(o.id))
                .map((o) => ({ opcion_id: o.id, grupo: m.nombre, nombre: o.nombre, precio: o.precio })),
        ),
    ];
}

export const precioConExtras = (p: PlatoElegible, e: Elegido) =>
    eleccionesDe(p, e).reduce((total, x) => total + Number(x.precio), Number(p.precio));

/** Cómo se lee lo elegido junto al plato: "3/4 · +Queso". Lo que se cobra aparte va con "+". */
export function detalleElecciones(elecciones: Eleccion[] | null | undefined): string {
    return (elecciones ?? []).map((e) => (e.opcion_id && Number(e.precio) > 0 ? `+${e.nombre}` : e.nombre)).join(' · ');
}

/** Clave para juntar en una línea los platos pedidos con lo mismo elegido. */
export const claveElegido = (e: Elegido) =>
    `${[...e.opciones].sort((a, b) => a - b).join(',')}|${[...e.componentes].sort((a, b) => a - b).join(',')}`;

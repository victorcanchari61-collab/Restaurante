export const CATEGORIAS_INSUMO: Record<string, string> = {
    cocina: 'Cocina',
    bebida: 'Bebidas',
    bar: 'Bar / licores',
    limpieza: 'Limpieza',
    descartable: 'Descartables',
    otro: 'Otros',
};

export const UNIDADES: Record<string, string> = {
    kg: 'Kilogramo (kg)',
    g: 'Gramo (g)',
    l: 'Litro (l)',
    ml: 'Mililitro (ml)',
    und: 'Unidad (und)',
};

interface ConStock {
    cantidad: string;
    stock_minimo: string;
}

export type EstadoStock = 'agotado' | 'bajo' | 'ok';

/** Agotado en cero o menos; bajo si no pasa el mínimo (cuando hay uno). */
export function estadoStock(i: ConStock): EstadoStock {
    const cantidad = Number(i.cantidad);
    if (cantidad <= 0) return 'agotado';
    if (Number(i.stock_minimo) > 0 && cantidad <= Number(i.stock_minimo)) return 'bajo';
    return 'ok';
}

/** 2.500 → "2.5"; sin ceros de más. */
export const cantidadTexto = (v: string | number) => Number(v).toLocaleString('es-PE', { maximumFractionDigits: 3 });

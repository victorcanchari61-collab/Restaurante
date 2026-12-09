import { CATEGORIAS_INSUMO } from './inventario';

export type EstadoToma = 'en_curso' | 'cerrada' | 'anulada';

export interface TomaLinea {
    id: number;
    insumo_id: number;
    stock_sistema: string;
    costo: string;
    cantidad_contada: string | null;
    stock_cierre: string | null;
    ajuste: string | null;
    inventario_movimiento_id: number | null;
    insumo?: { id: number; nombre: string; categoria: string; unidad: string } | null;
}

export interface TomaInventario {
    id: number;
    sucursal_id: number;
    categoria: string | null;
    fecha: string;
    responsable: string;
    nota: string | null;
    estado: EstadoToma;
    total_lineas: number;
    contadas: number;
    faltante: string;
    sobrante: string;
    cerrada_en: string | null;
    motivo_anulacion: string | null;
    user?: { name: string } | null;
    lineas?: TomaLinea[] | null;
}

/** Qué se cuenta: una categoría de insumos o todos. */
export const alcanceToma = (t: Pick<TomaInventario, 'categoria'>) =>
    t.categoria ? (CATEGORIAS_INSUMO[t.categoria] ?? t.categoria) : 'Todos los insumos';

/** "2026-12-09" → "09/12/2026". */
export const fechaCorta = (f: string) => `${f.slice(8, 10)}/${f.slice(5, 7)}/${f.slice(0, 4)}`;

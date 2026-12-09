export type TipoPedido = 'mesa' | 'llevar' | 'delivery';

interface ConNombre {
    id: number;
    tipo?: string;
    mesa?: { numero: string } | null;
    cliente_nombre?: string | null;
}

export const TIPOS_PEDIDO: Record<TipoPedido, string> = {
    mesa: 'En mesa',
    llevar: 'Para llevar',
    delivery: 'Delivery',
};

/** Cómo se nombra un pedido en pantalla: "Mesa 4", "Para llevar · Ana", "Delivery · Ana". */
export function nombrePedido(p: ConNombre): string {
    if (p.mesa) return `Mesa ${p.mesa.numero}`;
    const tipo = p.tipo === 'delivery' ? 'Delivery' : p.tipo === 'llevar' ? 'Para llevar' : `Pedido #${p.id}`;
    return p.cliente_nombre ? `${tipo} · ${p.cliente_nombre}` : tipo;
}

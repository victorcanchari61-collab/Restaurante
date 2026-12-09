import { Badge } from '@/components/ui';

export type NivelFoodCost = 'objetivo' | 'cerca' | 'sobre' | 'sin_receta';

export const NIVELES: Record<NivelFoodCost, { label: string; variant: 'green' | 'amber' | 'red' | 'gray' }> = {
    objetivo: { label: 'En el objetivo', variant: 'green' },
    cerca: { label: 'Hasta 10 pts encima', variant: 'amber' },
    sobre: { label: 'Sobre el objetivo', variant: 'red' },
    sin_receta: { label: 'Sin receta', variant: 'gray' },
};

/** 38.7 → "38.7 %"; sin ceros de más. */
export const porcentaje = (v: string | number) =>
    `${Number(v).toLocaleString('es-PE', { maximumFractionDigits: 2 })} %`;

/** El food cost con el color de su nivel frente al objetivo. */
export function FoodCostBadge({ foodCost, nivel }: { foodCost: string | null; nivel: NivelFoodCost }) {
    if (nivel === 'sin_receta') return <Badge variant="gray">Sin receta</Badge>;

    return <Badge variant={NIVELES[nivel].variant}>{foodCost === null ? 'Sin precio' : porcentaje(foodCost)}</Badge>;
}

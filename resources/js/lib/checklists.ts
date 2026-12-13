export const TIPOS_CHECKLIST: Record<string, string> = {
    apertura: 'Apertura',
    cierre: 'Cierre',
    limpieza: 'Limpieza',
    inocuidad: 'Inocuidad / BPM',
    otro: 'Otro',
};

export const FRECUENCIAS: Record<string, string> = {
    diario: 'Diario',
    semanal: 'Semanal',
    libre: 'Cuando toque',
};

export const TIPOS_ITEM: Record<string, string> = {
    si_no: 'Sí / No',
    numero: 'Número',
    texto: 'Texto',
};

export interface ItemChecklist {
    id: number;
    orden: number;
    texto: string;
    tipo: 'si_no' | 'numero' | 'texto';
    minimo: string | null;
    maximo: string | null;
    unidad: string | null;
    requerido: boolean;
}

/** El rango de un ítem numérico, como "0 a 5 °C", "≥ 60 °C" o "≤ 4 °C". */
export function rango(item: { minimo: string | null; maximo: string | null; unidad: string | null }) {
    const n = (v: string) => String(Number(v));
    const u = item.unidad ? ` ${item.unidad}` : '';
    if (item.minimo !== null && item.maximo !== null) return `${n(item.minimo)} a ${n(item.maximo)}${u}`;
    if (item.minimo !== null) return `≥ ${n(item.minimo)}${u}`;
    if (item.maximo !== null) return `≤ ${n(item.maximo)}${u}`;
    return null;
}

/** Si un número cae dentro del rango del ítem; null si el ítem no tiene rango. */
export function enRango(item: { minimo: string | null; maximo: string | null }, valor: number) {
    if (item.minimo === null && item.maximo === null) return null;
    return (
        (item.minimo === null || valor >= Number(item.minimo)) && (item.maximo === null || valor <= Number(item.maximo))
    );
}

/** Color del puntaje: verde desde 90 %, ámbar desde 70 %, rojo debajo. */
export function tonoPuntaje(puntaje: number): 'green' | 'amber' | 'red' {
    if (puntaje >= 90) return 'green';
    if (puntaje >= 70) return 'amber';
    return 'red';
}

export const CARGOS: Record<string, string> = {
    mozo: 'Mozo',
    cocinero: 'Cocinero',
    ayudante: 'Ayudante de cocina',
    bartender: 'Bartender',
    cajero: 'Cajero',
    delivery: 'Repartidor',
    limpieza: 'Limpieza',
    administrador: 'Administrador',
    otro: 'Otro',
};

export const PERIODOS: Record<string, string> = {
    mensual: 'Mensual',
    quincenal: 'Quincenal',
    semanal: 'Semanal',
    diario: 'Diario',
};

/** Horas entre dos marcas "HH:MM", como "8 h 30 min". */
export function horas(entrada: string, salida: string | null) {
    if (!salida) return null;
    const min = (h: string) => Number(h.slice(0, 2)) * 60 + Number(h.slice(3, 5));
    const total = Math.max(0, min(salida) - min(entrada));
    return `${Math.floor(total / 60)} h${total % 60 ? ` ${total % 60} min` : ''}`;
}

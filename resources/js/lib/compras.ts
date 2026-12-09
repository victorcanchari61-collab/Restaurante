export const RUBROS: Record<string, string> = {
    abarrotes: 'Abarrotes',
    carnes: 'Carnes y pescados',
    verduras: 'Frutas y verduras',
    bebidas: 'Bebidas y licores',
    limpieza: 'Limpieza y descartables',
    equipos: 'Equipos y menaje',
    servicios: 'Servicios',
    otro: 'Otro',
};

export const DOCS_COMPRA: Record<string, string> = {
    factura: 'Factura',
    boleta: 'Boleta',
    ticket: 'Ticket',
    guia: 'Guía / nota',
    ninguno: 'Sin comprobante',
};

export const METODOS: Record<string, string> = {
    efectivo: 'Efectivo',
    tarjeta: 'Tarjeta',
    yape: 'Yape',
    plin: 'Plin',
    transferencia: 'Transferencia',
    credito: 'Crédito',
    mixto: 'Mixto',
};

export const soles = (v: number | string) =>
    `S/ ${Number(v).toLocaleString('es-PE', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`;

export const CATEGORIAS_GASTO: Record<string, string> = {
    servicios: 'Servicios (luz, agua, gas, internet)',
    alquiler: 'Alquiler',
    sueldos: 'Sueldos y propinas',
    mantenimiento: 'Mantenimiento y reparaciones',
    impuestos: 'Impuestos y trámites',
    marketing: 'Publicidad',
    transporte: 'Transporte y movilidad',
    limpieza: 'Limpieza y fumigación',
    otro: 'Otros',
};

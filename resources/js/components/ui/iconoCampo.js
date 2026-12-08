import {
    AlignLeft,
    BadgeCheck,
    Banknote,
    Barcode,
    Boxes,
    Building2,
    Calendar,
    CircleDot,
    Coins,
    CreditCard,
    FileText,
    Hash,
    IdCard,
    KeyRound,
    Landmark,
    Layers,
    Link,
    ListChecks,
    Mail,
    MapPin,
    Package,
    PenLine,
    Percent,
    Phone,
    Ruler,
    Shield,
    Smartphone,
    Tag,
    Tags,
    Truck,
    UserRound,
    Wallet,
    Warehouse,
    Weight,
} from 'lucide-react';

/** Minúsculas y sin tildes. */
const normalizar = (texto) =>
    texto
        .normalize('NFD')
        .replace(/\p{M}/gu, '')
        .toLowerCase();

/**
 * Qué icono lleva un campo según lo que dice su etiqueta. Manda la primera regla
 * que coincide: las específicas van antes que las generales.
 */
const REGLAS = [
    [/contrasena|clave/, KeyRound],
    [/correo|email/, Mail],
    [/telefono|celular/, Phone],
    [/usuario|responsable|conductor$|contacto|titular|vendedor/, UserRound],
    [/tipo doc|comprobante|emitir/, FileText],
    [/metodo|tipo de pago|forma de pago/, Wallet],
    [/operacion|serie|numero$|ultimo numero|^n. cuenta|^n. dias/, Hash],
    [/tarjeta/, CreditCard],
    [/billetera/, Smartphone],
    // Con límite de palabra al empezar: "dirección" lleva "cci" dentro.
    [/\bcuenta|\bcci\b/, CreditCard],
    [/\bbanco\b/, Landmark],
    [/ruc|dni|documento|licencia|ubigeo/, IdCard],
    [/direccion|departamento|provincia|distrito|ciudad/, MapPin],
    [/almacen/, Warehouse],
    [/proveedor|transportista|placa|vehiculo|modalidad/, Truck],
    [/cliente/, UserRound],
    [/empresa|razon social|nombre comercial/, Building2],
    [/peso/, Weight],
    [/bultos|producto/, Package],
    [/codigo de barra/, Barcode],
    [/codigo|^n°/, Hash],
    [/moneda/, Coins],
    [/monto|precio|costo|importe|limite|efectivo|flete|saldo|total|pagas/, Banknote],
    [/impuesto|igv/, Percent],
    [/unidad|abreviatura|equivale|factor/, Ruler],
    [/cantidad|stock|disponible|cuanto/, Boxes],
    [/categoria|clasificacion/, Tags],
    [/marca/, Tag],
    [/vence|vencimiento|fecha/, Calendar],
    [/\brol\b/, Shield],
    [/caja/, Wallet],
    [/logo|url|imagen/, Link],
    [/estado/, CircleDot],
    [/motivo|concepto/, ListChecks],
    [/descripcion|observaciones|detalle|nota/, AlignLeft],
    [/tipo|ver por|compro por/, Layers],
    [/nombre|alias/, BadgeCheck],
];

/**
 * El icono de un campo: por su tipo y, si no, por su etiqueta. Sin etiqueta (los
 * campos dentro de una tabla) no lleva ninguno.
 */
export function iconoDe(label, type) {
    if (typeof label !== 'string' || !label || type === 'file') return null;
    if (type === 'password') return KeyRound;
    if (type === 'email') return Mail;
    if (type === 'date') return Calendar;

    const texto = normalizar(label);
    return REGLAS.find(([patron]) => patron.test(texto))?.[1] ?? PenLine;
}

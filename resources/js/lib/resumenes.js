/**
 * Lo que acompaña a cada listado: sus tarjetas y el gráfico de reparto (como en brother).
 * Cada función recibe lo que su vista ya cargó y devuelve { tarjetas, reparto }.
 *
 * Una tarjeta puede llevar:
 *   filtro — (fila) => boolean: al tocarla, la tabla muestra solo esas filas
 *   todas  — es el total: tocarla quita el filtro
 */
import { CATEGORIAS_INSUMO, estadoStock } from './inventario';
import {
    Building2,
    ChefHat,
    CircleCheck,
    CircleX,
    Clock,
    Boxes,
    PackageX,
    TriangleAlert,
    CookingPot,
    FileText,
    IdCard,
    KeyRound,
    SlidersHorizontal,
    Tags,
    Users,
    UtensilsCrossed,
} from 'lucide-react';

const BIEN = '#0ca30c';
const MAL = '#d03b3b';
const SERIES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100'];
const RESTO = '#94a3b8';

const cifra = (label, valor, icono, tono = 'neutro', extra = {}) => ({ label, valor, icono, tono, ...extra });
const parteDe = (n, total) => (total > 0 ? n / total : 0);
const cuantos = (lista, condicion) => lista.filter(condicion).length;

const grupo = (label, filas, filtro, icono, tono, { conParte = true, base = filas.length } = {}) => {
    const n = cuantos(filas, filtro);
    return cifra(label, n, icono, tono, { filtro, parte: conParte ? parteDe(n, base) : undefined });
};
const todas = (label, valor, icono, tono = 'modulo') => cifra(label, valor, icono, tono, { todas: true });

const activa = (x) => Boolean(x.activo);
const inactiva = (x) => !x.activo;

const reparto = (titulo, partes) => ({
    titulo,
    partes: partes.map(([nombre, valor, color]) => ({ nombre, valor, color })),
    formato: String,
});

const porGrupo = (titulo, lista, nombreDe) => {
    const conteo = new Map();
    lista.forEach((fila) => {
        const nombre = nombreDe(fila) || 'Sin asignar';
        conteo.set(nombre, (conteo.get(nombre) ?? 0) + 1);
    });
    const ordenados = [...conteo].sort((a, b) => b[1] - a[1]);
    const caben = ordenados.length > SERIES.length ? SERIES.length - 1 : SERIES.length;
    const partes = ordenados.slice(0, caben).map(([nombre, n], i) => [nombre, n, SERIES[i]]);
    const otros = ordenados.slice(caben).reduce((total, [, n]) => total + n, 0);
    if (otros > 0) partes.push(['Otros', otros, RESTO]);

    return reparto(titulo, partes);
};

const catalogo = (nombre, icono, lista) => [
    todas(nombre, lista.length, icono),
    grupo('Activos', lista, activa, CircleCheck, 'verde'),
    grupo('Inactivos', lista, inactiva, CircleX, 'rojo'),
];

const repartoActivos = (lista) =>
    reparto('Activos e inactivos', [
        ['Activos', cuantos(lista, activa), BIEN],
        ['Inactivos', cuantos(lista, inactiva), MAL],
    ]);

export const cifrasDe = {
    sucursales: (sucursales) => ({
        tarjetas: [
            ...catalogo('Sucursales', Building2, sucursales),
            grupo('Sin personal', sucursales, (s) => !s.users_count, Users, 'ambar'),
        ],
        reparto: repartoActivos(sucursales),
    }),

    estaciones: (estaciones) => ({
        tarjetas: [
            ...catalogo('Estaciones', ChefHat, estaciones),
            grupo('Sin productos', estaciones, (e) => !e.productos_count, CookingPot, 'ambar'),
        ],
        reparto: porGrupo(
            'Productos por estación',
            estaciones.flatMap((e) => Array.from({ length: e.productos_count ?? 0 }, () => e)),
            (e) => e.nombre,
        ),
    }),

    insumos: (insumos) => ({
        tarjetas: [
            ...catalogo('Insumos', Boxes, insumos),
            grupo(
                'Sin receta',
                insumos,
                (i) => !i.recetas_count && !['limpieza', 'descartable', 'otro'].includes(i.categoria),
                CookingPot,
                'ambar',
            ),
        ],
        reparto: porGrupo('Insumos por categoría', insumos, (i) => CATEGORIAS_INSUMO[i.categoria]),
    }),

    stock: (filas) => ({
        tarjetas: [
            todas('Insumos', filas.length, Boxes),
            grupo('Agotados', filas, (f) => estadoStock(f) === 'agotado', PackageX, 'rojo'),
            grupo('Bajo el mínimo', filas, (f) => estadoStock(f) === 'bajo', TriangleAlert, 'ambar'),
            grupo('Con stock', filas, (f) => estadoStock(f) === 'ok', CircleCheck, 'verde'),
        ],
        reparto: reparto('Estado del stock', [
            ['Con stock', cuantos(filas, (f) => estadoStock(f) === 'ok'), BIEN],
            ['Bajo el mínimo', cuantos(filas, (f) => estadoStock(f) === 'bajo'), '#eda100'],
            ['Agotados', cuantos(filas, (f) => estadoStock(f) === 'agotado'), MAL],
        ]),
    }),

    productos: (productos, nombreCategoria) => ({
        tarjetas: [
            ...catalogo('Productos', UtensilsCrossed, productos),
            grupo('No van a cocina', productos, (p) => !p.estacion_id, CookingPot, 'ambar'),
        ],
        reparto: porGrupo('Productos por categoría', productos, (p) => nombreCategoria(p.categoria_id)),
    }),

    modificadores: (grupos) => ({
        tarjetas: [
            todas('Grupos', grupos.length, SlidersHorizontal),
            grupo('Obligatorios', grupos, (g) => g.obligatorio, CircleCheck, 'verde'),
            grupo('Sin productos', grupos, (g) => !g.productos_count, UtensilsCrossed, 'ambar'),
        ],
        reparto: reparto('Obligatorios y opcionales', [
            ['Obligatorios', cuantos(grupos, (g) => g.obligatorio), SERIES[0]],
            ['Opcionales', cuantos(grupos, (g) => !g.obligatorio), SERIES[1]],
        ]),
    }),

    categorias: (categorias) => ({
        tarjetas: [
            ...catalogo('Categorías', Tags, categorias),
            grupo('Sin productos', categorias, (c) => !c.productos_count, UtensilsCrossed, 'ambar'),
        ],
        reparto: repartoActivos(categorias),
    }),

    comprobantes: (comprobantes, nombreTipo) => ({
        tarjetas: [
            todas('Comprobantes', comprobantes.length, FileText),
            grupo('Aceptados', comprobantes, (c) => ['aceptado', 'observado'].includes(c.estado), CircleCheck, 'verde'),
            grupo(
                'Por enviar',
                comprobantes,
                (c) => ['pendiente', 'enviando', 'error'].includes(c.estado),
                Clock,
                'ambar',
            ),
            grupo('Rechazados', comprobantes, (c) => c.estado === 'rechazado', CircleX, 'rojo'),
        ],
        reparto: porGrupo('Por tipo', comprobantes, (c) => nombreTipo(c.tipo)),
    }),

    usuarios: (usuarios) => ({
        tarjetas: [
            ...catalogo('Usuarios', Users, usuarios),
            grupo('Con PIN', usuarios, (u) => u.tiene_pin, KeyRound, 'ambar'),
        ],
        reparto: porGrupo('Usuarios por rol', usuarios, (u) => u.roles?.map((r) => r.name).join(', ')),
    }),

    roles: (roles) => ({
        tarjetas: [
            todas('Roles', roles.length, IdCard),
            grupo('Con usuarios', roles, (r) => (r.users_count ?? 0) > 0, Users, 'verde'),
            grupo('Sin permisos', roles, (r) => !r.permissions?.length && r.name !== 'Super Admin', CircleX, 'ambar'),
        ],
        reparto: porGrupo(
            'Usuarios por rol',
            roles.flatMap((r) => Array.from({ length: r.users_count ?? 0 }, () => r)),
            (r) => r.name,
        ),
    }),
};

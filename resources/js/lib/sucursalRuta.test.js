import { describe, expect, it } from 'vite-plus/test';
import { enOtraSucursal } from './sucursalRuta';

describe('enOtraSucursal', () => {
    it('lleva la vista abierta a la otra sucursal', () => {
        expect(enOtraSucursal('/sucursales/1/productos', 2)).toBe('/sucursales/2/productos');
        expect(enOtraSucursal('/sucursales/1/reportes?desde=2026-12-01', 2)).toBe('/sucursales/2/reportes');
    });

    it('deja lo que es de la sucursal anterior', () => {
        expect(enOtraSucursal('/sucursales/1/tomas-inventario/7', 2)).toBe('/sucursales/2/tomas-inventario');
        expect(enOtraSucursal('/sucursales/1/carta-qr/hoja', 3)).toBe('/sucursales/3/carta-qr');
    });

    it('no mueve las vistas globales', () => {
        expect(enOtraSucursal('/sucursales', 2)).toBeNull();
        expect(enOtraSucursal('/pedidos/5', 2)).toBeNull();
        expect(enOtraSucursal('/dashboard', 2)).toBeNull();
    });
});

export const soles = (n: string | number) => `S/ ${Number(n).toFixed(2)}`;

/** El último pedido que el cliente mandó desde la carta QR, para volver a verlo o pedir algo más. */
export interface UltimoPedido {
    carta: string;
    pedido: string;
}

const CLAVE = 'carta-qr';

export function leerUltimoPedido(): UltimoPedido | null {
    try {
        const guardado = JSON.parse(window.localStorage.getItem(CLAVE) ?? 'null') as UltimoPedido | null;
        return guardado?.carta && guardado.pedido ? guardado : null;
    } catch {
        return null;
    }
}

export function guardarUltimoPedido(ultimo: UltimoPedido) {
    try {
        window.localStorage.setItem(CLAVE, JSON.stringify(ultimo));
    } catch {
        // Sin almacenamiento (modo privado), solo no se recuerda.
    }
}

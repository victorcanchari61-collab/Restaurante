import { cn } from './cn';

/**
 * El aspecto de todo campo (Input, Select, textarea): fondo gris azulado y sin borde visible; al pasar
 * el mouse, un poco más oscuro; al escribir, blanco con el borde del color del módulo. `foco` dice si el
 * foco lo recibe un hijo (un div con el input adentro) o el mismo elemento (un select, un textarea).
 */
export const claseCampo = (error = false, foco = 'hijo') =>
    cn(
        'rounded-md border bg-field text-sm text-gray-900 transition-colors',
        foco === 'hijo'
            ? '[&:not(:focus-within)]:hover:bg-field-hover focus-within:bg-white'
            : '[&:not(:focus)]:hover:bg-field-hover focus:bg-white focus:outline-none',
        error
            ? 'border-red-500'
            : foco === 'hijo'
              ? 'border-transparent focus-within:border-primary-600/60'
              : 'border-transparent focus:border-primary-600/60',
    );

/** La etiqueta de un campo: en negrita, con "(opcional)" en gris si corresponde. */
export function Etiqueta({ htmlFor, children, opcional }) {
    return (
        <label htmlFor={htmlFor} className="mb-1.5 block text-sm font-semibold text-gray-800">
            {children}
            {opcional && <span className="ml-1.5 font-normal text-gray-400">(opcional)</span>}
        </label>
    );
}

/**
 * Los botones de la columna Acciones: una píldora de color con el icono en blanco.
 * Cada significado tiene su color, igual en todos los módulos: así "eliminar" se
 * reconoce por su rojo en cualquier pantalla.
 */
const TONOS = {
    ver: 'bg-sky-600 [--base:#075985]',
    editar: 'bg-cyan-600 [--base:#155e75]',
    eliminar: 'bg-rose-600 [--base:#9f1239]',
    confirmar: 'bg-emerald-600 [--base:#065f46]',
    anular: 'bg-amber-600 [--base:#92400e]',
    documento: 'bg-red-600 [--base:#991b1b]',
    baja: 'bg-slate-600 [--base:#1e293b]',
    imprimir: 'bg-violet-600 [--base:#4c1d95]',
    codigo: 'bg-orange-500 [--base:#9a3412]',
    enviar: 'bg-indigo-600 [--base:#312e81]',
    permisos: 'bg-fuchsia-600 [--base:#701a75]',
};

// La base más oscura da el relieve: al pasar el mouse se levanta y al pulsar se hunde.
const PILDORA = [
    'inline-flex cursor-pointer items-center justify-center gap-1.5 rounded-lg px-2.5 py-[2px] text-white',
    '[&_svg]:size-3.5 [&_svg]:stroke-[2.5] shadow-[0_3px_0_var(--base)] transition duration-100',
    'hover:-translate-y-px hover:brightness-110 active:translate-y-[2px] active:shadow-[0_1px_0_var(--base)]',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-slate-400 focus-visible:ring-offset-1',
    'disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400 disabled:shadow-none disabled:hover:translate-y-0',
].join(' ');

export const claseAccion = (tono = 'editar') => `${PILDORA} ${TONOS[tono] ?? TONOS.editar}`;

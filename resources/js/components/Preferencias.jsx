import { Monitor, Moon, PanelBottom, PanelLeft, PanelRight, PanelTop, Sun } from 'lucide-react';
import { useTema } from '../lib/tema';
import { Modal, cn } from './ui';

const TEMAS = [
    { id: 'claro', etiqueta: 'Claro', icono: Sun },
    { id: 'oscuro', etiqueta: 'Oscuro', icono: Moon },
    { id: 'sistema', etiqueta: 'Sistema', icono: Monitor },
];

const FORMATOS = [
    { id: 'lateral', etiqueta: 'Menú lateral', icono: PanelLeft },
    { id: 'barra', etiqueta: 'Barra inferior', icono: PanelBottom },
    { id: 'superior', etiqueta: 'Barra superior', icono: PanelTop },
];

const LADOS = [
    { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
    { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
];

const POSICIONES_PESTANAS = [
    { id: 'arriba', etiqueta: 'Arriba', icono: PanelTop },
    { id: 'izquierda', etiqueta: 'Izquierda', icono: PanelLeft },
    { id: 'derecha', etiqueta: 'Derecha', icono: PanelRight },
];

function Grupo({ titulo, className, children }) {
    return (
        <section className={cn('space-y-2', className)}>
            <h3 className="text-[11px] font-semibold uppercase tracking-wide text-slate-400">{titulo}</h3>
            {children}
        </section>
    );
}

/** Tarjetas para elegir una opción; la elegida queda marcada. */
function Opciones({ opciones, valor, onElegir, etiqueta }) {
    return (
        <div
            role="radiogroup"
            aria-label={etiqueta}
            className={cn('grid gap-2', opciones.length === 2 ? 'grid-cols-2' : 'grid-cols-3')}
        >
            {opciones.map((o) => (
                <button
                    key={o.id}
                    type="button"
                    role="radio"
                    aria-checked={valor === o.id}
                    onClick={() => onElegir(o.id)}
                    className={cn(
                        'flex cursor-pointer flex-col items-center gap-1.5 rounded-xl border px-2 py-3 text-xs font-medium transition-colors',
                        valor === o.id
                            ? 'border-primary-600 bg-primary-600/10 text-primary-700'
                            : 'border-slate-200 text-slate-600 hover:bg-slate-50 hover:text-slate-900',
                    )}
                >
                    <o.icono size={20} />
                    {o.etiqueta}
                </button>
            ))}
        </div>
    );
}

function Interruptor({ activo, onCambiar, children }) {
    return (
        <button
            type="button"
            role="switch"
            aria-checked={activo}
            onClick={() => onCambiar(!activo)}
            className="flex w-full cursor-pointer items-center justify-between gap-3 rounded-xl border border-slate-200 px-3 py-2.5 text-left text-sm text-slate-900 hover:bg-slate-50"
        >
            <span>{children}</span>
            <span
                aria-hidden="true"
                className={cn(
                    'relative h-5 w-9 shrink-0 rounded-full transition-colors',
                    activo ? 'bg-primary-600' : 'bg-slate-300',
                )}
            >
                <span
                    className={cn(
                        'absolute top-0.5 size-4 rounded-full bg-white shadow transition-[left]',
                        activo ? 'left-[1.125rem]' : 'left-0.5',
                    )}
                />
            </span>
        </button>
    );
}

/** Cómo se ve el sistema para esta persona. Cada cambio se aplica al instante. */
export default function Preferencias({
    open,
    onClose,
    formato,
    onFormato,
    lado,
    onLado,
    ocultarBarra,
    onOcultarBarra,
    posPestanas,
    onPosPestanas,
    ocultarPestanas,
    onOcultarPestanas,
}) {
    const [tema, setTema] = useTema();

    return (
        <Modal open={open} onClose={onClose} title="Preferencias" size="md">
            <div className="space-y-5">
                <Grupo titulo="Tema">
                    <Opciones opciones={TEMAS} valor={tema} onElegir={setTema} etiqueta="Tema" />
                </Grupo>

                <Grupo titulo="Navegación">
                    <Opciones opciones={FORMATOS} valor={formato} onElegir={onFormato} etiqueta="Navegación" />
                    {formato === 'barra' && (
                        <Interruptor activo={ocultarBarra} onCambiar={onOcultarBarra}>
                            Ocultar barra automáticamente
                        </Interruptor>
                    )}
                </Grupo>

                {formato === 'lateral' && (
                    <Grupo titulo="Lado del menú">
                        <Opciones opciones={LADOS} valor={lado} onElegir={onLado} etiqueta="Lado del menú" />
                    </Grupo>
                )}

                {formato === 'barra' && (
                    <Grupo titulo="Pestañas" className="hidden lg:block">
                        <Opciones
                            opciones={POSICIONES_PESTANAS}
                            valor={posPestanas}
                            onElegir={onPosPestanas}
                            etiqueta="Pestañas"
                        />
                        {posPestanas !== 'arriba' && (
                            <Interruptor activo={ocultarPestanas} onCambiar={onOcultarPestanas}>
                                Ocultar pestañas automáticamente
                            </Interruptor>
                        )}
                    </Grupo>
                )}
            </div>
        </Modal>
    );
}

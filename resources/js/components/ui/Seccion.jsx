import { cn } from './cn';

/** Tarjeta con título de un formulario. `extra` va a la derecha del título. */
export default function Seccion({ title, extra, className, children }) {
    return (
        <section className={cn('min-w-0 rounded-[20px] border border-edge bg-white p-4 shadow-sm sm:p-5', className)}>
            <div className="mb-4 flex items-center justify-between gap-3">
                <h2 className="text-base font-bold text-warm-900">{title}</h2>
                {extra}
            </div>
            {children}
        </section>
    );
}

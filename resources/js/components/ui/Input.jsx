import { forwardRef, useId } from 'react';
import { cn } from './cn';
import { claseCampo, Etiqueta } from './campo';
import { iconoDe } from './iconoCampo';

const Input = forwardRef(function Input({ label, icon, error, opcional, className, id: idProp, ...props }, ref) {
    const autoId = useId();
    const id = idProp ?? autoId;
    // `icon` manda; `icon={null}` lo quita; si no se dice nada, sale de la etiqueta.
    const Icono = icon === undefined ? iconoDe(label, props.type) : icon;

    return (
        <div className="w-full">
            {label && (
                <Etiqueta htmlFor={id} opcional={opcional}>
                    {label}
                </Etiqueta>
            )}
            <div
                className={cn(
                    'flex h-9 items-center gap-2 px-3',
                    claseCampo(Boolean(error)),
                    props.disabled && 'opacity-60',
                )}
            >
                {Icono && <Icono aria-hidden="true" className="h-4 w-4 shrink-0 text-primary-600" />}
                <input
                    id={id}
                    ref={ref}
                    aria-invalid={Boolean(error)}
                    className={cn(
                        'min-w-0 flex-1 border-none bg-transparent p-0 text-sm text-gray-900 outline-none placeholder:text-gray-400 focus:ring-0 disabled:cursor-not-allowed',
                        className,
                    )}
                    {...props}
                />
            </div>
            {error && <p className="mt-1.5 text-xs text-red-600">{error}</p>}
        </div>
    );
});

export default Input;

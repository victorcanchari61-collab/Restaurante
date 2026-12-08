import { ChevronDown } from 'lucide-react';
import { forwardRef, useId } from 'react';
import { cn } from './cn';
import { claseCampo, Etiqueta } from './campo';
import { iconoDe } from './iconoCampo';

const Select = forwardRef(function Select(
    { label, icon, error, opcional, options = [], className, id: idProp, ...props },
    ref,
) {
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
            <div className="relative">
                {Icono && (
                    <Icono
                        aria-hidden="true"
                        className="pointer-events-none absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-primary-600"
                    />
                )}
                <select
                    id={id}
                    ref={ref}
                    aria-invalid={Boolean(error)}
                    className={cn(
                        'block h-9 w-full cursor-pointer appearance-none pr-9 pl-3 disabled:cursor-not-allowed disabled:opacity-60',
                        claseCampo(Boolean(error), 'propio'),
                        Icono && 'pl-9',
                        className,
                    )}
                    {...props}
                >
                    {options.map(({ value, label: optionLabel }) => (
                        <option key={value} value={value}>
                            {optionLabel}
                        </option>
                    ))}
                </select>
                <ChevronDown
                    aria-hidden="true"
                    className="pointer-events-none absolute right-3 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-400"
                />
            </div>
            {error && <p className="mt-1.5 text-xs text-red-600">{error}</p>}
        </div>
    );
});

export default Select;

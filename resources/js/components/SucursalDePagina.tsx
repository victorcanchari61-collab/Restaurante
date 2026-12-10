import { SearchSelect } from '@/components/ui';

interface Props {
    sucursales: { id: number; nombre: string }[];
    actual: number;
    onCambiar: (id: number) => void;
    /** Suma "Todas las sucursales" como opción 0. */
    todas?: boolean;
}

/** La sucursal que muestra la vista, en su cabecera. */
export default function SucursalDePagina({ sucursales, actual, onCambiar, todas = false }: Props) {
    const opciones = sucursales.map((s) => ({ value: s.id, label: s.nombre }));

    return (
        <div className={todas ? 'w-52' : 'w-48'}>
            <SearchSelect
                value={actual}
                icon={null}
                aria-label="Sucursal"
                clearable={false}
                onChange={(valor: number) => valor !== actual && onCambiar(valor)}
                options={todas ? [{ value: 0, label: 'Todas las sucursales' }, ...opciones] : opciones}
            />
        </div>
    );
}

import { Head } from '@inertiajs/react';
import { Encabezado, EnVivo, Equipo, Finanzas, Ventas, VISTAS, type Tablero } from '@/components/graficos/Tableros';
import AppLayout from '@/layouts/AppLayout';

const CUERPOS = { ventas: Ventas, finanzas: Finanzas, equipo: Equipo, 'en-vivo': EnVivo } as const;

/** Una vista del Dashboard: Ventas, Finanzas, Equipo o En vivo. */
export default function Vista({ vista, tablero }: { vista: keyof typeof CUERPOS; tablero: Tablero }) {
    const datos = VISTAS.find((v) => v.clave === vista)!;
    const Cuerpo = CUERPOS[vista];
    const titulo = `Dashboard · ${datos.label}`;

    return (
        <AppLayout title={titulo}>
            <Head title={titulo} />
            <Encabezado tablero={tablero} titulo={titulo} icono={<datos.icono className="h-5 w-5" />}>
                {vista === 'en-vivo' && (
                    <span className="flex items-center gap-1.5 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700">
                        <span className="size-2 animate-pulse rounded-full bg-emerald-500" />
                        En vivo
                    </span>
                )}
            </Encabezado>
            <div key={`${vista}-${tablero.rango}`}>
                <Cuerpo tablero={tablero} />
            </div>
        </AppLayout>
    );
}

import { Head } from '@inertiajs/react';
import { Printer } from 'lucide-react';
import { useEffect } from 'react';

interface Codigo {
    url: string;
    qr: string;
}

interface Props {
    sucursal: { id: number; nombre: string };
    areas: { id: number; nombre: string; mesas: ({ id: number; numero: string; activo: boolean } & Codigo)[] }[];
    general: Codigo;
    todas: boolean;
}

/** La hoja con los códigos QR para recortar y poner en las mesas; se abre lista para imprimir. */
export default function Hoja({ sucursal, areas, general, todas }: Props) {
    useEffect(() => {
        const t = window.setTimeout(() => window.print(), 300);
        return () => window.clearTimeout(t);
    }, []);

    const mesas = areas.flatMap((a) => a.mesas.filter((m) => m.activo).map((m) => ({ ...m, area: a.nombre })));

    return (
        <div className="min-h-screen bg-white p-6 text-slate-900 print:p-0">
            <Head title={`Códigos QR · ${sucursal.nombre}`} />
            <div className="mb-6 flex items-center justify-between print:hidden">
                <h1 className="text-lg font-bold">Códigos QR · {sucursal.nombre}</h1>
                <button
                    type="button"
                    onClick={() => window.print()}
                    className="flex cursor-pointer items-center gap-2 rounded-lg bg-slate-900 px-4 py-2 text-sm font-semibold text-white"
                >
                    <Printer className="h-4 w-4" /> Imprimir
                </button>
            </div>

            <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 print:grid-cols-3">
                {todas && general.qr && (
                    <Tarjeta
                        sucursal={sucursal.nombre}
                        titulo="Carta"
                        detalle="Escanea para ver la carta"
                        qr={general.qr}
                    />
                )}
                {mesas.map((m) => (
                    <Tarjeta
                        key={m.id}
                        sucursal={sucursal.nombre}
                        titulo={`Mesa ${m.numero}`}
                        detalle="Escanea para ver la carta y pedir"
                        qr={m.qr}
                    />
                ))}
            </div>
            {mesas.length === 0 && <p className="text-sm text-slate-500">No hay mesas con el código encendido.</p>}
        </div>
    );
}

function Tarjeta({ sucursal, titulo, detalle, qr }: { sucursal: string; titulo: string; detalle: string; qr: string }) {
    return (
        <div className="flex break-inside-avoid flex-col items-center gap-1 rounded-2xl border-2 border-dashed border-slate-300 p-4 text-center">
            <p className="text-sm font-semibold text-slate-500">{sucursal}</p>
            <p className="text-2xl font-extrabold">{titulo}</p>
            <img src={qr} alt={titulo} className="h-44 w-44" />
            <p className="text-xs text-slate-500">{detalle}</p>
        </div>
    );
}

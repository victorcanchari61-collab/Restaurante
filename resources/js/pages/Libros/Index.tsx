import { Head, router } from '@inertiajs/react';
import { Ban, FileDown, FileSpreadsheet, HandCoins, Landmark, ReceiptText, ShoppingCart } from 'lucide-react';
import type { ChangeEvent } from 'react';
import PageHeader from '@/components/PageHeader';
import { Alert, Input, Seccion, Select, TarjetaResumen } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';

type Libro = 'ventas' | 'compras';

interface Props {
    periodo: string;
    sucursales: { id: number; nombre: string }[];
    elegidas: number[];
    emisor: { ruc: string; razon_social: string } | null;
    resumen: {
        ventas: number;
        total_ventas: string;
        anuladas: number;
        compras: number;
        total_compras: string;
        detracciones: number;
        con_retenciones: number;
    };
    archivos: Record<Libro, string>;
}

const claseDescarga =
    'inline-flex items-center justify-center gap-2 rounded-md px-3 py-2 text-sm font-medium shadow-sm transition';

export default function LibrosIndex({ periodo, sucursales, elegidas, emisor, resumen, archivos }: Props) {
    const sucursal = elegidas.length === 1 && sucursales.length > 1 ? elegidas[0] : 0;
    const consulta = (p: string, s: number) => {
        const q = new URLSearchParams({ periodo: p });
        if (s) q.set('sucursales', String(s));
        return q;
    };
    const ir = (p: string, s: number) => router.get(`/libros?${consulta(p, s)}`, {}, { preserveScroll: true });
    const descarga = (libro: Libro, formato: 'txt' | 'csv') => {
        const q = consulta(periodo, sucursal);
        q.set('formato', formato);
        return `/libros/${libro}?${q}`;
    };

    return (
        <AppLayout title="Libros electrónicos">
            <Head title="Libros electrónicos" />
            <PageHeader
                title="Libros electrónicos"
                actions={
                    <div className="flex items-center gap-2">
                        {sucursales.length > 1 && (
                            <div className="w-52">
                                <Select
                                    value={sucursal}
                                    icon={null}
                                    aria-label="Sucursal"
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        ir(periodo, Number(e.target.value))
                                    }
                                    options={[
                                        { value: 0, label: 'Todas las sucursales' },
                                        ...sucursales.map((s) => ({ value: s.id, label: s.nombre })),
                                    ]}
                                />
                            </div>
                        )}
                        <div className="w-44">
                            <Input
                                type="month"
                                aria-label="Periodo"
                                icon={null}
                                value={periodo}
                                onChange={(e: ChangeEvent<HTMLInputElement>) =>
                                    e.target.value && ir(e.target.value, sucursal)
                                }
                            />
                        </div>
                    </div>
                }
            />

            {!emisor && (
                <Alert variant="warning" className="mb-4">
                    Configura los datos de la empresa en Configuración › Facturación para generar los libros.
                </Alert>
            )}

            <div className="mb-4 grid grid-cols-2 gap-2.5 xl:grid-cols-4">
                <TarjetaResumen
                    label="Comprobantes de venta"
                    valor={String(resumen.ventas)}
                    icono={ReceiptText}
                    tono="modulo"
                />
                <TarjetaResumen
                    label="Ventas del mes"
                    valor={soles(resumen.total_ventas)}
                    icono={HandCoins}
                    tono="verde"
                />
                <TarjetaResumen
                    label="Compras anotadas"
                    valor={String(resumen.compras)}
                    icono={ShoppingCart}
                    tono="neutro"
                />
                <TarjetaResumen
                    label="Compras del mes"
                    valor={soles(resumen.total_compras)}
                    icono={Landmark}
                    tono="ambar"
                />
            </div>

            <div className="grid gap-4 xl:grid-cols-2">
                <LibroCard
                    titulo="Registro de Ventas e Ingresos (14.1)"
                    archivo={archivos.ventas}
                    detalle={[
                        `${resumen.ventas} comprobantes`,
                        ...(resumen.anuladas > 0 ? [`${resumen.anuladas} anulados o rechazados`] : []),
                    ]}
                    txt={descarga('ventas', 'txt')}
                    csv={descarga('ventas', 'csv')}
                    habilitado={emisor !== null}
                />
                <LibroCard
                    titulo="Registro de Compras (8.1)"
                    archivo={archivos.compras}
                    detalle={[
                        `${resumen.compras} comprobantes`,
                        `${resumen.detracciones} con constancia de detracción`,
                        `${resumen.con_retenciones} con retención`,
                    ]}
                    txt={descarga('compras', 'txt')}
                    csv={descarga('compras', 'csv')}
                    habilitado={emisor !== null}
                />
            </div>
        </AppLayout>
    );
}

function LibroCard({
    titulo,
    archivo,
    detalle,
    txt,
    csv,
    habilitado,
}: {
    titulo: string;
    archivo: string;
    detalle: string[];
    txt: string;
    csv: string;
    habilitado: boolean;
}) {
    return (
        <Seccion title={titulo}>
            <div className="flex items-start gap-3">
                <FileSpreadsheet className="mt-0.5 h-5 w-5 shrink-0 text-primary-600" />
                <div className="min-w-0 flex-1">
                    <p className="truncate font-mono text-xs text-slate-500">{archivo}</p>
                    <ul className="mt-1 space-y-0.5 text-sm text-slate-700">
                        {detalle.map((d) => (
                            <li key={d}>{d}</li>
                        ))}
                    </ul>
                </div>
            </div>
            {habilitado ? (
                <div className="mt-4 flex flex-wrap gap-2">
                    <a href={txt} className={`${claseDescarga} sys-gradient text-white hover:brightness-95`}>
                        <FileDown className="h-4 w-4" /> TXT para el PLE
                    </a>
                    <a
                        href={csv}
                        className={`${claseDescarga} bg-white text-gray-700 ring-1 ring-gray-300 ring-inset hover:bg-gray-50`}
                    >
                        <FileSpreadsheet className="h-4 w-4" /> CSV para Excel
                    </a>
                </div>
            ) : (
                <p className="mt-4 flex items-center gap-1.5 text-sm text-slate-500">
                    <Ban className="h-4 w-4" /> Sin empresa configurada
                </p>
            )}
        </Seccion>
    );
}

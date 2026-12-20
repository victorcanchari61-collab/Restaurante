import { Head, Link, router, usePage } from '@inertiajs/react';
import { BarChart3, Check, ChevronRight, Clock, Fingerprint, Lock, Truck, type LucideIcon } from 'lucide-react';
import { useState } from 'react';
import { Badge, Modal } from '@/components/ui';
import { cn } from '@/components/ui/cn';
import { navigation } from '@/config/navigation';
import Tableros, { type Tablero } from '@/components/graficos/Tableros';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

interface Pantalla {
    clave: string;
    nombre: string;
    modulo: string;
    acciones: string[];
}

interface Props {
    catalogo: Pantalla[];
    acciones: { clave: string; nombre: string }[];
    tiene: string[];
    pedidos: string[] | null;
    roles: string[];
    marca: { entrada: string | null; salida: string | null } | null;
    tablero: Tablero | null;
}

interface Vista {
    label: string;
    icon: LucideIcon;
    to: string;
    permiso?: string;
}

interface Grupo {
    label: string;
    icon: LucideIcon;
    sys?: string;
    children?: Vista[];
}

// Módulos que aún no tienen vistas en el menú, y pantallas que viven dentro de otra.
const EXTRA: Record<string, { icon: LucideIcon; sys: string }> = {
    Compras: { icon: Truck, sys: 'compras' },
    Reportes: { icon: BarChart3, sys: 'reportes' },
};
const DENTRO_DE: Record<string, string> = { categoria: 'producto', area: 'mesa' };

export default function Dashboard({ catalogo, acciones, tiene, pedidos, roles, marca, tablero }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const [abierto, setAbierto] = useState<string | null>(null);
    const [enviando, setEnviando] = useState<string | null>(null);
    const pedidosSet = new Set(pedidos ?? []);
    const grupos = navigation as unknown as Grupo[];
    const vistas = grupos.flatMap((g) => g.children ?? []);
    const nombreAccion = Object.fromEntries(acciones.map((a) => [a.clave, a.nombre]));

    const vistaDe = (clave: string) => {
        const propia = DENTRO_DE[clave] ?? clave;
        return vistas.find((v) => v.permiso?.startsWith(`${propia}.`));
    };
    const puedeVer = (p: Pantalla) => p.acciones.some((a) => tiene.includes(`${p.clave}.${a}`));

    const modulos = [...new Set(catalogo.map((p) => p.modulo))].map((nombre) => {
        const grupo = grupos.find((g) => g.label === nombre);
        const pantallas = catalogo.filter((p) => p.modulo === nombre);
        return {
            nombre,
            icon: grupo?.icon ?? EXTRA[nombre]?.icon ?? Lock,
            sys: grupo?.sys ?? EXTRA[nombre]?.sys ?? 'brand',
            pantallas,
            libres: pantallas.filter(puedeVer).length,
        };
    });
    const modulo = modulos.find((m) => m.nombre === abierto);

    function pedir(permiso: string) {
        setEnviando(permiso);
        router.post(
            '/solicitudes-permiso',
            { permiso, motivo: null },
            { preserveScroll: true, preserveState: true, onFinish: () => setEnviando(null) },
        );
    }

    return (
        <AppLayout title="Inicio">
            <Head title="Inicio" />

            <div className="animate-subir flex items-center gap-4 rounded-xl border border-slate-200 bg-white p-5 shadow-sm">
                <span
                    data-sys="brand"
                    className="sys-gradient grid size-12 place-items-center rounded-full text-lg font-bold text-white"
                >
                    {auth.user?.name.charAt(0).toUpperCase()}
                </span>
                <div>
                    <p className="text-sm text-warm-500">Hola,</p>
                    <p className="font-display text-xl font-bold text-warm-900">{auth.user?.name}</p>
                </div>
                <div className="ml-auto flex flex-wrap items-center gap-1.5">
                    {marca &&
                        (marca.salida ? (
                            <span className="mr-2 text-sm text-warm-500">
                                Hoy: {marca.entrada} – {marca.salida}
                            </span>
                        ) : (
                            <button
                                type="button"
                                onClick={() => router.post('/mi-asistencia', {}, { preserveScroll: true })}
                                className="mr-2 inline-flex cursor-pointer items-center gap-1.5 rounded-lg bg-primary-600 px-3 py-2 text-sm font-semibold text-white hover:bg-primary-700"
                            >
                                <Fingerprint className="h-4 w-4" />
                                {marca.entrada ? `Marcar salida · entraste ${marca.entrada}` : 'Marcar entrada'}
                            </button>
                        ))}
                    {roles.map((r) => (
                        <Badge key={r} variant="blue">
                            {r}
                        </Badge>
                    ))}
                </div>
            </div>

            <div className="mt-6">{tablero && <Tableros tablero={tablero} />}</div>

            <h2 className="mb-3 font-display text-lg font-bold text-warm-900">Módulos</h2>
            <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-4">
                {modulos.map(({ nombre, icon: Icon, sys, pantallas, libres }, i) => (
                    <button
                        key={nombre}
                        type="button"
                        data-sys={sys}
                        onClick={() => setAbierto(nombre)}
                        style={{ animationDelay: `${i * 60}ms` }}
                        className="animate-subir group flex cursor-pointer flex-col items-start gap-3 rounded-xl border border-slate-200 bg-white p-5 text-left shadow-sm transition hover:-translate-y-0.5 hover:shadow-md"
                    >
                        <span className="sys-gradient grid size-11 place-items-center rounded-xl text-white">
                            <Icon size={20} />
                        </span>
                        <span className="font-semibold text-warm-900">{nombre}</span>
                        <span className="flex w-full items-center gap-1 text-xs text-warm-500">
                            {libres < pantallas.length && <Lock className="h-3.5 w-3.5" />}
                            {libres < pantallas.length
                                ? `${libres} de ${pantallas.length} vistas`
                                : `${pantallas.length} ${pantallas.length === 1 ? 'vista' : 'vistas'}`}
                            <ChevronRight className="ml-auto h-4 w-4 transition group-hover:translate-x-0.5" />
                        </span>
                    </button>
                ))}
            </div>

            <Modal open={modulo !== undefined} onClose={() => setAbierto(null)} title={modulo?.nombre ?? ''} size="lg">
                <div className="space-y-3">
                    {modulo?.pantallas.map((p) => {
                        const vista = vistaDe(p.clave);
                        const Icono = vista?.icon ?? modulo.icon;
                        const entra = vista && puedeVer(p);
                        return (
                            <div key={p.clave} className="rounded-xl border border-slate-200 p-3">
                                <div className="flex items-center gap-2">
                                    <Icono className="h-4 w-4 text-primary-600" />
                                    {entra ? (
                                        <Link
                                            href={vista.to}
                                            className="font-semibold text-warm-900 hover:text-primary-700 hover:underline"
                                        >
                                            {p.nombre}
                                        </Link>
                                    ) : (
                                        <span className="font-semibold text-warm-900">{p.nombre}</span>
                                    )}
                                    {!vista && <Badge variant="gray">En construcción</Badge>}
                                </div>
                                <div className="mt-2 flex flex-wrap gap-1.5">
                                    {p.acciones.map((a) => {
                                        const permiso = `${p.clave}.${a}`;
                                        const label = nombreAccion[a] ?? a;
                                        if (tiene.includes(permiso)) {
                                            return (
                                                <span
                                                    key={a}
                                                    title="Ya lo tienes"
                                                    className="inline-flex items-center gap-1 rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-semibold text-emerald-700"
                                                >
                                                    <Check className="h-3.5 w-3.5" />
                                                    {label}
                                                </span>
                                            );
                                        }
                                        if (pedidosSet.has(permiso)) {
                                            return (
                                                <span
                                                    key={a}
                                                    title="Pedido, esperando respuesta"
                                                    className="inline-flex items-center gap-1 rounded-full bg-amber-50 px-2.5 py-1 text-xs font-semibold text-amber-700"
                                                >
                                                    <Clock className="h-3.5 w-3.5" />
                                                    {label}
                                                </span>
                                            );
                                        }
                                        return (
                                            <button
                                                key={a}
                                                type="button"
                                                title="Pedir este permiso"
                                                disabled={enviando !== null}
                                                onClick={() => pedir(permiso)}
                                                className={cn(
                                                    'inline-flex cursor-pointer items-center gap-1 rounded-full bg-slate-100 px-2.5 py-1 text-xs font-semibold text-slate-600 transition hover:bg-primary-50 hover:text-primary-700',
                                                    enviando === permiso && 'animate-pulse',
                                                )}
                                            >
                                                <Lock className="h-3.5 w-3.5" />
                                                {label}
                                            </button>
                                        );
                                    })}
                                </div>
                            </div>
                        );
                    })}
                </div>
            </Modal>
        </AppLayout>
    );
}

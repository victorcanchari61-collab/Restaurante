import { Link, router, usePage } from '@inertiajs/react';
import { Armchair, Building2, ChefHat, Flame, LayoutDashboard, LogOut, Menu, UtensilsCrossed, X } from 'lucide-react';
import { useEffect, useState, type ReactNode } from 'react';
import { cn } from '@/components/ui/cn';
import { usePermisos } from '@/lib/permisos';
import type { SharedProps } from '@/types';

interface NavItem {
    label: string;
    href: string;
    icon: typeof LayoutDashboard;
    permiso?: string;
    activa?: RegExp;
}

const navegacion: NavItem[] = [
    { label: 'Inicio', href: '/dashboard', icon: LayoutDashboard },
    {
        label: 'Sucursales',
        href: '/sucursales',
        icon: Building2,
        permiso: 'sucursal.list',
        activa: /^\/sucursales(?!\/\d+\/mesas)/,
    },
    { label: 'Mesas', href: '/mesas', icon: Armchair, permiso: 'mesa.list', activa: /\/mesas/ },
    { label: 'Productos', href: '/productos', icon: ChefHat, permiso: 'producto.list' },
    { label: 'Estaciones', href: '/estaciones', icon: Flame, permiso: 'estacion.list' },
];

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { props, url, flash } = usePage<SharedProps>();
    const puede = usePermisos();
    const [abierto, setAbierto] = useState(false);
    const [toast, setToast] = useState<string | null>(null);

    useEffect(() => {
        if (typeof flash.toast !== 'string') return;
        setToast(flash.toast);
        const t = setTimeout(() => setToast(null), 3000);
        return () => clearTimeout(t);
    }, [flash]);

    const items = navegacion.filter((item) => !item.permiso || puede(item.permiso));

    return (
        <div data-sys="brand" className="min-h-screen bg-cream">
            {abierto && (
                <div
                    className="fixed inset-0 z-30 bg-black/35 backdrop-blur-[2px] lg:hidden"
                    onClick={() => setAbierto(false)}
                    aria-hidden="true"
                />
            )}

            <aside
                className={cn(
                    'fixed inset-y-0 left-0 z-40 flex w-60 flex-col border-r border-slate-200 bg-white transition-transform duration-200 lg:translate-x-0',
                    abierto ? 'translate-x-0' : '-translate-x-full',
                )}
            >
                <div className="flex h-14 items-center justify-between gap-2 border-b border-slate-200 px-4">
                    <Link href="/dashboard" className="flex items-center gap-2">
                        <span className="sys-gradient flex h-8 w-8 items-center justify-center rounded-lg text-white">
                            <UtensilsCrossed size={16} />
                        </span>
                        <span className="font-display text-lg font-extrabold text-grad">{props.name}</span>
                    </Link>
                    <button
                        type="button"
                        onClick={() => setAbierto(false)}
                        className="rounded-md p-1 text-slate-500 hover:bg-slate-50 lg:hidden"
                        aria-label="Cerrar menú"
                    >
                        <X size={18} />
                    </button>
                </div>

                <nav className="flex-1 space-y-1 overflow-y-auto p-2">
                    {items.map(({ label, href, icon: Icon, activa }) => {
                        const activo = activa ? activa.test(url) : url.startsWith(href);
                        return (
                            <Link
                                key={href}
                                href={href}
                                className={cn(
                                    'flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors',
                                    activo
                                        ? 'bg-primary-50 text-primary-700'
                                        : 'text-slate-600 hover:bg-slate-50 hover:text-slate-900',
                                )}
                            >
                                <Icon size={18} className={cn('shrink-0', activo && 'text-primary-600')} />
                                <span className="truncate">{label}</span>
                            </Link>
                        );
                    })}
                </nav>
            </aside>

            <div className="flex min-h-screen flex-col lg:pl-60">
                <header className="sticky top-0 z-20 flex h-14 items-center gap-3 border-b border-slate-200 bg-white px-3 sm:px-5">
                    <button
                        type="button"
                        onClick={() => setAbierto(true)}
                        className="rounded-md p-1.5 text-slate-500 hover:bg-slate-50 lg:hidden"
                        aria-label="Abrir menú"
                    >
                        <Menu size={20} />
                    </button>
                    <h1 className="min-w-0 flex-1 truncate text-base font-semibold text-warm-900">{title}</h1>

                    <div className="flex items-center gap-3">
                        <div className="hidden text-right sm:block">
                            <p className="text-sm font-medium text-warm-900">{props.auth.user?.name}</p>
                            <p className="text-xs text-warm-500">{props.auth.user?.email}</p>
                        </div>
                        <button
                            type="button"
                            onClick={() => router.post('/logout')}
                            className="flex cursor-pointer items-center gap-1.5 rounded-lg px-2.5 py-1.5 text-sm text-slate-600 transition hover:bg-slate-100 hover:text-slate-900"
                        >
                            <LogOut size={16} />
                            <span className="hidden sm:inline">Salir</span>
                        </button>
                    </div>
                </header>

                <main className="flex-1 px-4 py-4 sm:px-6">{children}</main>
            </div>

            {toast && (
                <div className="fixed right-4 bottom-4 z-[110] animate-[toast-in_0.25s_ease-out] rounded-lg bg-slate-900 px-4 py-2.5 text-sm text-white shadow-lg">
                    {toast}
                </div>
            )}
        </div>
    );
}

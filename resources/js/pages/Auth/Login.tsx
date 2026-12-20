import { Head, router, useForm } from '@inertiajs/react';
import {
    AlertCircle,
    Armchair,
    ArrowRight,
    Briefcase,
    Delete,
    Eye,
    EyeOff,
    Flame,
    Grid3x3,
    KeyRound,
    Lock,
    Mail,
    PackageCheck,
    Sparkles,
    TrendingUp,
} from 'lucide-react';
import { useEffect, useRef, useState, type FormEvent } from 'react';
import Logo, { LogoIcono } from '@/components/Logo';
import { cn } from '@/components/ui/cn';

type Modo = 'admin' | 'pin';
type Sede = 'all' | 'miraflores' | 'sanisidro';

interface Metricas {
    label: string;
    revenue: string;
    growth: string;
    kdsTime: string;
    kdsBar: string;
    tables: string;
    tablesPct: string;
    stock: string;
}

// Vista previa del panel: cifras ilustrativas hasta que existan los módulos de Pedidos, Cocina y Caja.
const sedes: Record<Sede, Metricas> = {
    all: {
        label: 'Cadena (3)',
        revenue: 'S/ 24,890.00',
        growth: '+18.4%',
        kdsTime: '09m 40s',
        kdsBar: '78%',
        tables: '42 / 54 mesas activas',
        tablesPct: '78%',
        stock: '98.4% abastecido',
    },
    miraflores: {
        label: 'Miraflores',
        revenue: 'S/ 11,320.00',
        growth: '+22.1%',
        kdsTime: '08m 15s',
        kdsBar: '85%',
        tables: '19 / 22 mesas activas',
        tablesPct: '86%',
        stock: '99.1% abastecido',
    },
    sanisidro: {
        label: 'San Isidro',
        revenue: 'S/ 8,940.00',
        growth: '+14.7%',
        kdsTime: '10m 20s',
        kdsBar: '70%',
        tables: '14 / 18 mesas activas',
        tablesPct: '77%',
        stock: '97.8% abastecido',
    },
};

const jakarta = 'font-["Plus_Jakarta_Sans"]';
const inputClass =
    'w-full rounded-xl border border-zinc-300 bg-white py-2.5 pl-10 text-sm text-zinc-900 placeholder-zinc-400 shadow-xs transition-all focus:border-zinc-900 focus:ring-3 focus:ring-zinc-900/10 focus:outline-none';
const tecla = cn(
    jakarta,
    'h-12 cursor-pointer rounded-xl border border-zinc-200/90 bg-white text-base font-bold text-zinc-900 shadow-2xs transition hover:bg-zinc-100 active:scale-95',
);
const teclaGris =
    'h-12 cursor-pointer rounded-xl border border-zinc-200 bg-zinc-100 text-zinc-500 transition hover:bg-zinc-200/80 active:scale-95';
const tarjeta = 'rounded-2xl border border-white/10 bg-white/[0.04] backdrop-blur-md transition hover:border-white/20';

export default function Login({ status }: { status: string | null }) {
    const [modo, setModo] = useState<Modo>('admin');
    const [verClave, setVerClave] = useState(false);
    const [pin, setPin] = useState('');
    const [pinError, setPinError] = useState<string | null>(null);
    const [enviandoPin, setEnviandoPin] = useState(false);
    const [sede, setSede] = useState<Sede>('all');
    const [toast, setToast] = useState<string | null>(null);
    const [shake, setShake] = useState(false);

    // El ingreso tiene su propio diseño claro; el tema elegido rige ya dentro del sistema.
    useEffect(() => {
        document.documentElement.dataset.tema = 'claro';
    }, []);
    const toastTimer = useRef<ReturnType<typeof setTimeout>>(undefined);

    const form = useForm({ email: '', password: '', remember: true });
    const error = modo === 'admin' ? (form.errors.email ?? form.errors.password) : pinError;

    useEffect(() => {
        if (!error) return;
        setShake(true);
        const t = setTimeout(() => setShake(false), 350);
        return () => clearTimeout(t);
    }, [error]);

    useEffect(() => {
        if (pin.length !== 4 || enviandoPin) return;
        setEnviandoPin(true);
        router.post(
            '/login/pin',
            { pin },
            {
                // El aviso se mantiene mientras se digita el siguiente PIN, para que el teclado no se mueva.
                onError: (errors) => {
                    setPinError(errors.pin ?? 'PIN incorrecto.');
                    setPin('');
                },
                onFinish: () => setEnviandoPin(false),
            },
        );
    }, [pin, enviandoPin]);

    function agregarDigito(d: string) {
        if (enviandoPin) return;
        setPin((actual) => (actual.length >= 4 ? actual : actual + d));
    }

    useEffect(() => {
        if (modo !== 'pin') return;
        const onKey = (e: KeyboardEvent) => {
            if (e.key >= '0' && e.key <= '9') {
                setPin((actual) => (actual.length >= 4 ? actual : actual + e.key));
            }
            if (e.key === 'Backspace') setPin((p) => p.slice(0, -1));
            if (e.key === 'Escape') setPin('');
        };
        document.addEventListener('keydown', onKey);
        return () => document.removeEventListener('keydown', onKey);
    }, [modo]);

    function avisar(texto: string) {
        setToast(texto);
        clearTimeout(toastTimer.current);
        toastTimer.current = setTimeout(() => setToast(null), 3000);
    }

    function ingresar(e: FormEvent) {
        e.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }

    function cambiarModo(nuevo: Modo) {
        setModo(nuevo);
        setPin('');
        setPinError(null);
        form.clearErrors();
    }

    const datos = sedes[sede];

    return (
        <>
            <Head title="Iniciar sesión" />
            <div className='flex min-h-screen flex-col overflow-x-hidden bg-[#0C0E12] font-["Inter"] text-zinc-900 antialiased selection:bg-amber-500/20 selection:text-amber-900 lg:flex-row lg:bg-[#FAFAFA]'>
                {/* En el celular, la marca arriba sobre fondo oscuro, como en la app. */}
                <div className="relative overflow-hidden px-7 pt-7 pb-8 text-white lg:hidden">
                    <div className="dot-pattern pointer-events-none absolute inset-0" />
                    <div className="pointer-events-none absolute -top-20 -right-16 h-64 w-64 rounded-full bg-amber-500/20 blur-[70px]" />
                    <div className="relative flex items-center justify-between gap-3">
                        <LogoIcono size={52} sobreOscuro />
                        <div className="inline-flex items-center gap-1.5 rounded-full border border-white/10 bg-white/[0.05] px-2.5 py-1 text-[11.5px] text-zinc-300">
                            <span className="h-1.5 w-1.5 rounded-full bg-amber-400" />
                            <span>Sala · Cocina · Caja</span>
                        </div>
                    </div>
                    <h2
                        className={cn(
                            jakarta,
                            'relative mt-6 text-[30px] leading-[1.12] font-extrabold tracking-tight text-white',
                        )}
                    >
                        Toda tu cadena,
                        <br />
                        <span className="bg-gradient-to-r from-amber-300 via-orange-300 to-amber-500 bg-clip-text text-transparent">
                            en un solo lugar.
                        </span>
                    </h2>
                    <p className="relative mt-2.5 text-sm leading-relaxed text-zinc-400">
                        Salón, pedidos, cocina, caja e inventario desde tu celular.
                    </p>
                </div>

                {/* Panel izquierdo: formulario */}
                <div className="relative z-10 flex w-full flex-1 flex-col justify-between rounded-t-[28px] bg-[#FAFAFA] px-6 pt-7 pb-4 sm:p-10 lg:min-h-screen lg:w-[45%] lg:flex-none lg:rounded-none xl:p-14">
                    <div className="hidden items-center justify-end lg:flex">
                        <div className="inline-flex items-center gap-1.5 rounded-full bg-zinc-200/60 px-2.5 py-1 text-[11px] font-medium text-zinc-600">
                            <span className="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                            <span>Beta</span>
                        </div>
                    </div>

                    <div className="mx-auto w-full max-w-[390px] space-y-6 lg:my-auto lg:py-10">
                        <div className="hidden justify-center lg:flex">
                            <Logo size={60} vertical />
                        </div>
                        <div className="space-y-2">
                            <h1 className={cn(jakarta, 'text-2xl font-bold tracking-tight text-zinc-900 sm:text-3xl')}>
                                Iniciar sesión
                            </h1>
                        </div>

                        <div className="grid grid-cols-2 rounded-xl border border-zinc-200/80 bg-zinc-200/70 p-1">
                            {(
                                [
                                    ['admin', 'Administración', Briefcase],
                                    ['pin', 'Caja / Salón (PIN)', Grid3x3],
                                ] as const
                            ).map(([valor, label, Icono]) => (
                                <button
                                    key={valor}
                                    type="button"
                                    onClick={() => cambiarModo(valor)}
                                    className={cn(
                                        'flex cursor-pointer items-center justify-center gap-1.5 rounded-lg px-3 py-2 text-xs transition-all',
                                        modo === valor
                                            ? 'bg-white font-semibold text-zinc-900 shadow-sm'
                                            : 'font-medium text-zinc-600 hover:text-zinc-900',
                                    )}
                                >
                                    <Icono className={cn('h-3.5 w-3.5', modo === valor && 'text-amber-600')} />
                                    <span>{label}</span>
                                </button>
                            ))}
                        </div>

                        {status && (
                            <div className="rounded-xl border border-amber-200 bg-amber-50 p-3 text-xs text-amber-800">
                                {status}
                            </div>
                        )}

                        {error && (
                            <div
                                role="alert"
                                className={cn(
                                    'flex items-center gap-2 rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-700',
                                    shake && 'animate-[shake_0.35s_ease-in-out]',
                                )}
                            >
                                <AlertCircle className="h-4 w-4 shrink-0 text-red-500" />
                                <span>{error}</span>
                            </div>
                        )}

                        {modo === 'admin' ? (
                            <form onSubmit={ingresar} className="space-y-4" noValidate>
                                <div className="space-y-1.5">
                                    <label htmlFor="email" className="text-xs font-semibold text-zinc-700">
                                        Correo electrónico
                                    </label>
                                    <div className="relative">
                                        <Mail className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-zinc-400" />
                                        <input
                                            id="email"
                                            type="email"
                                            autoComplete="username"
                                            autoFocus
                                            placeholder="gerencia@restaurante.pe"
                                            value={form.data.email}
                                            onChange={(e) => form.setData('email', e.target.value)}
                                            className={cn(inputClass, 'pr-4')}
                                        />
                                    </div>
                                </div>

                                <div className="space-y-1.5">
                                    <div className="flex items-center justify-between">
                                        <label htmlFor="password" className="text-xs font-semibold text-zinc-700">
                                            Contraseña
                                        </label>
                                        <button
                                            type="button"
                                            onClick={() =>
                                                avisar('Pide a un administrador que restablezca tu contraseña.')
                                            }
                                            className="cursor-pointer text-xs font-medium text-zinc-500 transition hover:text-zinc-900"
                                        >
                                            ¿Olvidaste tu contraseña?
                                        </button>
                                    </div>
                                    <div className="relative">
                                        <KeyRound className="pointer-events-none absolute top-1/2 left-3.5 h-4 w-4 -translate-y-1/2 text-zinc-400" />
                                        <input
                                            id="password"
                                            type={verClave ? 'text' : 'password'}
                                            autoComplete="current-password"
                                            placeholder="••••••••••••"
                                            value={form.data.password}
                                            onChange={(e) => form.setData('password', e.target.value)}
                                            className={cn(inputClass, 'pr-10')}
                                        />
                                        <button
                                            type="button"
                                            onClick={() => setVerClave((v) => !v)}
                                            className="absolute inset-y-0 right-0 flex cursor-pointer items-center pr-3.5 text-zinc-400 transition hover:text-zinc-700"
                                            aria-label="Mostrar u ocultar contraseña"
                                        >
                                            {verClave ? <EyeOff className="h-4 w-4" /> : <Eye className="h-4 w-4" />}
                                        </button>
                                    </div>
                                </div>

                                <label className="inline-flex cursor-pointer items-center gap-2.5 pt-1 select-none">
                                    <input
                                        type="checkbox"
                                        checked={form.data.remember}
                                        onChange={(e) => form.setData('remember', e.target.checked)}
                                        className="h-4 w-4 rounded border-zinc-300 accent-primary-600"
                                    />
                                    <span className="text-xs font-medium text-zinc-600">
                                        Recordarme en este dispositivo
                                    </span>
                                </label>

                                <button
                                    type="submit"
                                    disabled={form.processing}
                                    className="mt-2 flex w-full cursor-pointer items-center justify-center gap-2 rounded-xl sys-gradient px-4 py-3 text-sm font-semibold text-white shadow-md shadow-orange-600/25 transition-all hover:brightness-110 active:scale-[0.99] disabled:opacity-70"
                                >
                                    {form.processing ? (
                                        <>
                                            <span className="h-4 w-4 animate-spin rounded-full border-2 border-white/30 border-t-white" />
                                            <span>Autenticando...</span>
                                        </>
                                    ) : (
                                        <>
                                            <span>Ingresar</span>
                                            <ArrowRight className="h-4 w-4" />
                                        </>
                                    )}
                                </button>
                            </form>
                        ) : (
                            <div className="space-y-5 pt-1">
                                <div className="space-y-2 text-center">
                                    <p className="text-xs text-zinc-500">Digita tu código de operador de 4 dígitos</p>
                                    <div className="flex justify-center gap-3 py-2">
                                        {[0, 1, 2, 3].map((i) => (
                                            <div
                                                key={i}
                                                className={cn(
                                                    'flex h-13 w-12 items-center justify-center rounded-xl border text-xl font-bold shadow-xs transition-all',
                                                    i < pin.length
                                                        ? 'border-zinc-900 bg-zinc-900 text-white'
                                                        : 'border-zinc-300 bg-white text-zinc-900',
                                                )}
                                            >
                                                {i < pin.length ? '•' : ''}
                                            </div>
                                        ))}
                                    </div>
                                </div>

                                <div className="mx-auto grid max-w-[276px] grid-cols-3 gap-2.5">
                                    {['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((d) => (
                                        <button
                                            key={d}
                                            type="button"
                                            onClick={() => agregarDigito(d)}
                                            className={tecla}
                                        >
                                            {d}
                                        </button>
                                    ))}
                                    <button
                                        type="button"
                                        onClick={() => setPin('')}
                                        className={cn(teclaGris, 'text-xs font-medium')}
                                    >
                                        Borrar
                                    </button>
                                    <button type="button" onClick={() => agregarDigito('0')} className={tecla}>
                                        0
                                    </button>
                                    <button
                                        type="button"
                                        onClick={() => setPin((p) => p.slice(0, -1))}
                                        className={cn(teclaGris, 'flex items-center justify-center text-zinc-600')}
                                        aria-label="Retroceder"
                                    >
                                        <Delete className="h-4 w-4" />
                                    </button>
                                </div>
                            </div>
                        )}
                    </div>

                    <div className="mt-8 flex items-center justify-between text-xs text-zinc-400 lg:mt-0">
                        <span>© {new Date().getFullYear()} Platyum</span>
                        <span className="flex items-center gap-1">
                            <Lock className="h-3 w-3" />
                            <span>Acceso seguro</span>
                        </span>
                    </div>
                </div>

                {/* Panel derecho: vista de la cadena */}
                <div className="relative hidden w-full flex-col justify-between overflow-hidden bg-[#0C0E12] p-8 text-white sm:p-12 lg:flex lg:w-[55%] xl:p-16">
                    <div className="dot-pattern pointer-events-none absolute inset-0" />
                    <div className="pointer-events-none absolute top-[-10%] right-[-5%] h-[440px] w-[440px] rounded-full bg-amber-500/15 blur-[110px]" />
                    <div className="pointer-events-none absolute bottom-[-10%] left-[5%] h-[380px] w-[380px] rounded-full bg-orange-600/10 blur-[100px]" />

                    <div className="relative z-10 flex flex-wrap items-center justify-between gap-4">
                        <div className="inline-flex items-center gap-2 rounded-full border border-white/10 bg-white/[0.05] px-3 py-1.5 text-xs text-zinc-300">
                            <span className="h-2 w-2 animate-pulse rounded-full bg-amber-400" />
                            <span>Vista consolidada en tiempo real</span>
                        </div>
                        <div className="inline-flex items-center gap-1 rounded-xl border border-white/10 bg-white/[0.04] p-1 backdrop-blur-md">
                            {(Object.keys(sedes) as Sede[]).map((clave) => (
                                <button
                                    key={clave}
                                    type="button"
                                    onClick={() => setSede(clave)}
                                    className={cn(
                                        'cursor-pointer rounded-lg px-2.5 py-1 text-[11px] transition',
                                        sede === clave
                                            ? 'bg-amber-500 font-semibold text-zinc-950'
                                            : 'font-medium text-zinc-400 hover:text-white',
                                    )}
                                >
                                    {sedes[clave].label}
                                </button>
                            ))}
                        </div>
                    </div>

                    <div className="relative z-10 mx-auto my-auto w-full max-w-2xl space-y-8 py-10">
                        <Logo size={120} conNombre={false} sobreOscuro />
                        <div className="space-y-3">
                            <h2
                                className={cn(
                                    jakarta,
                                    'text-3xl leading-[1.12] font-extrabold tracking-tight text-white sm:text-4xl xl:text-[42px]',
                                )}
                            >
                                Toda tu cadena,
                                <br />
                                <span className="bg-gradient-to-r from-amber-300 via-orange-300 to-amber-500 bg-clip-text text-transparent">
                                    en un solo lugar.
                                </span>
                            </h2>
                            <p className="max-w-lg text-sm leading-relaxed text-zinc-400 sm:text-base">
                                Sucursales, pedidos, cocina, caja e inventario con información consolidada para la
                                administración.
                            </p>
                        </div>

                        <div className="grid grid-cols-1 gap-4 sm:grid-cols-12">
                            <div className={cn(tarjeta, 'flex flex-col justify-between space-y-4 p-5 sm:col-span-7')}>
                                <div className="flex items-start justify-between">
                                    <div>
                                        <span className="block text-xs text-zinc-400">Ventas del turno</span>
                                        <span
                                            className={cn(
                                                jakarta,
                                                'mt-0.5 block text-2xl font-bold tracking-tight text-white sm:text-3xl',
                                            )}
                                        >
                                            {datos.revenue}
                                        </span>
                                    </div>
                                    <span className="inline-flex items-center gap-1 rounded-lg bg-emerald-500/15 px-2 py-1 text-xs font-semibold text-emerald-400">
                                        <TrendingUp className="h-3.5 w-3.5" />
                                        {datos.growth}
                                    </span>
                                </div>
                                <svg viewBox="0 0 260 54" className="h-12 w-full overflow-visible">
                                    <defs>
                                        <linearGradient id="amberGrad" x1="0" y1="0" x2="0" y2="1">
                                            <stop offset="0%" stopColor="#f59e0b" stopOpacity="0.35" />
                                            <stop offset="100%" stopColor="#f59e0b" stopOpacity="0" />
                                        </linearGradient>
                                    </defs>
                                    <path
                                        d="M0,45 Q35,38 65,32 T130,22 T195,14 T260,4 L260,54 L0,54 Z"
                                        fill="url(#amberGrad)"
                                    />
                                    <path
                                        key={sede}
                                        d="M0,45 Q35,38 65,32 T130,22 T195,14 T260,4"
                                        fill="none"
                                        stroke="#fbbf24"
                                        strokeWidth="2.5"
                                        strokeLinecap="round"
                                        className="sparkline-path"
                                    />
                                    <circle cx="260" cy="4" r="4" fill="#fbbf24" />
                                </svg>
                            </div>

                            <div className={cn(tarjeta, 'flex flex-col justify-between space-y-4 p-5 sm:col-span-5')}>
                                <div className="flex items-center justify-between">
                                    <span className="text-xs text-zinc-400">Cocina (KDS)</span>
                                    <div className="flex h-8 w-8 items-center justify-center rounded-lg bg-orange-500/15 text-orange-400">
                                        <Flame className="h-4 w-4" />
                                    </div>
                                </div>
                                <div>
                                    <div className={cn(jakarta, 'text-2xl font-bold text-white')}>{datos.kdsTime}</div>
                                    <p className="mt-0.5 text-xs text-zinc-400">Tiempo promedio despacho</p>
                                </div>
                                <div className="h-1.5 w-full overflow-hidden rounded-full bg-white/10">
                                    <div
                                        className="h-full rounded-full bg-gradient-to-r from-amber-400 to-orange-500 transition-all duration-500"
                                        style={{ width: datos.kdsBar }}
                                    />
                                </div>
                            </div>

                            {[
                                {
                                    icon: Armchair,
                                    tono: 'bg-amber-500/15 text-amber-300',
                                    label: 'Ocupación de salón',
                                    valor: datos.tables,
                                    pill: datos.tablesPct,
                                    pillTono: 'bg-amber-500/10 text-amber-300',
                                },
                                {
                                    icon: PackageCheck,
                                    tono: 'bg-emerald-500/15 text-emerald-400',
                                    label: 'Inventario crítico',
                                    valor: datos.stock,
                                    pill: 'Óptimo',
                                    pillTono: 'bg-emerald-500/10 text-emerald-400',
                                },
                            ].map(({ icon: Icono, tono, label, valor, pill, pillTono }) => (
                                <div
                                    key={label}
                                    className={cn(tarjeta, 'flex items-center justify-between p-4 sm:col-span-6')}
                                >
                                    <div className="flex items-center gap-3">
                                        <div
                                            className={cn(
                                                'flex h-10 w-10 shrink-0 items-center justify-center rounded-xl',
                                                tono,
                                            )}
                                        >
                                            <Icono className="h-5 w-5" />
                                        </div>
                                        <div>
                                            <div className="text-xs text-zinc-400">{label}</div>
                                            <div className={cn(jakarta, 'text-sm font-bold text-white')}>{valor}</div>
                                        </div>
                                    </div>
                                    <span className={cn('rounded-lg px-2.5 py-1 text-xs font-semibold', pillTono)}>
                                        {pill}
                                    </span>
                                </div>
                            ))}
                        </div>
                    </div>

                    <div className="relative z-10 flex flex-wrap items-center justify-between gap-4 border-t border-white/10 pt-4 text-xs text-zinc-500">
                        <div className="flex items-center gap-2">
                            <span className="h-2 w-2 rounded-full bg-emerald-400" />
                            <span>Facturación electrónica SUNAT & POS</span>
                        </div>
                        <span>Lima, Perú</span>
                    </div>
                </div>

                <div
                    className={cn(
                        'pointer-events-none fixed bottom-5 left-1/2 z-50 -translate-x-1/2 transition-all duration-300',
                        toast ? 'translate-y-0 opacity-100' : 'translate-y-16 opacity-0',
                    )}
                >
                    <div className="flex items-center gap-2 rounded-full border border-zinc-700 bg-zinc-900 px-4 py-2.5 text-xs font-medium text-white shadow-xl">
                        <Sparkles className="h-3.5 w-3.5 text-amber-400" />
                        <span>{toast}</span>
                    </div>
                </div>
            </div>
        </>
    );
}

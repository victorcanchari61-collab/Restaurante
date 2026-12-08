import { Head, useForm } from '@inertiajs/react';
import { LogIn, UtensilsCrossed } from 'lucide-react';
import type { FormEvent } from 'react';
import { Alert, Button, Input } from '@/components/ui';

export default function Login({ status }: { status: string | null }) {
    const form = useForm({ email: '', password: '', remember: false });

    function submit(e: FormEvent) {
        e.preventDefault();
        form.post('/login', { onFinish: () => form.reset('password') });
    }

    return (
        <>
            <Head title="Iniciar sesión" />
            <div className="flex min-h-screen bg-night-900">
                <div className="relative hidden flex-1 flex-col justify-between overflow-hidden bg-gradient-to-br from-deep-900 via-deep-800 to-night-700 p-12 text-white lg:flex">
                    <div className="flex items-center gap-3">
                        <span className="sys-gradient flex h-10 w-10 items-center justify-center rounded-xl">
                            <UtensilsCrossed size={20} />
                        </span>
                        <span className="font-display text-xl font-extrabold">Restaurante</span>
                    </div>
                    <div className="max-w-md animate-[login-in_0.6s_ease-out]">
                        <h1 className="font-display text-[clamp(2.75rem,3.6vw,3.6rem)] leading-[1.08] font-extrabold tracking-[-0.015em]">
                            Toda tu cadena, <span className="text-wheat-200">en un solo lugar.</span>
                        </h1>
                        <p className="mt-4 text-white/70">
                            Sucursales, pedidos, cocina, caja e inventario con información consolidada para la
                            administración.
                        </p>
                    </div>
                    <p className="text-xs text-white/40">© {new Date().getFullYear()} Restaurante</p>
                </div>

                <div className="flex w-full items-center justify-center p-6 lg:max-w-xl">
                    <form
                        onSubmit={submit}
                        className="w-full max-w-sm animate-[login-in_0.6s_ease-out] space-y-5 rounded-2xl bg-white p-8 shadow-2xl"
                    >
                        <div>
                            <h2 className="font-display text-[1.75rem] leading-tight font-extrabold tracking-[-0.015em] text-warm-900">
                                Iniciar sesión
                            </h2>
                            <p className="mt-1 text-sm text-warm-500">Ingresa con tu correo y contraseña.</p>
                        </div>

                        {status && <Alert variant="info">{status}</Alert>}

                        <Input
                            label="Correo"
                            type="email"
                            autoComplete="username"
                            autoFocus
                            value={form.data.email}
                            onChange={(e: React.ChangeEvent<HTMLInputElement>) => form.setData('email', e.target.value)}
                            error={form.errors.email}
                        />
                        <Input
                            label="Contraseña"
                            type="password"
                            autoComplete="current-password"
                            value={form.data.password}
                            onChange={(e: React.ChangeEvent<HTMLInputElement>) => form.setData('password', e.target.value)}
                            error={form.errors.password}
                        />

                        <label className="flex items-center gap-2 text-sm text-warm-500">
                            <input
                                type="checkbox"
                                checked={form.data.remember}
                                onChange={(e) => form.setData('remember', e.target.checked)}
                                className="h-4 w-4 rounded border-gray-300 text-primary-600"
                            />
                            Recordarme
                        </label>

                        <Button type="submit" size="lg" loading={form.processing} className="w-full">
                            <LogIn className="h-4 w-4" />
                            Ingresar
                        </Button>
                    </form>
                </div>
            </div>
        </>
    );
}

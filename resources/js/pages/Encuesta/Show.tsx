import { Head, useForm } from '@inertiajs/react';
import { Clock, Heart, Star } from 'lucide-react';
import type { FormEvent } from 'react';
import { cn } from '@/components/ui/cn';
import CartaLayout from '@/layouts/CartaLayout';

type Estado = 'abierta' | 'respondida' | 'por_cobrar' | 'vencida';

interface Props {
    token: string;
    estado: Estado;
    sucursal: { nombre: string };
    mozo: string | null;
    puntaje: number | null;
}

const ASPECTOS = [
    { clave: 'comida', label: 'Comida' },
    { clave: 'atencion', label: 'Atención' },
    { clave: 'rapidez', label: 'Rapidez' },
    { clave: 'limpieza', label: 'Limpieza' },
] as const;

const TEXTOS = ['', 'Muy mala', 'Mala', 'Regular', 'Buena', '¡Excelente!'];

const CERRADA: Record<Exclude<Estado, 'abierta'>, { titulo: string; texto: string }> = {
    respondida: { titulo: '¡Gracias por tu opinión!', texto: 'Nos ayuda a atenderte mejor la próxima vez.' },
    por_cobrar: { titulo: 'Aún no puedes calificar', texto: 'La encuesta se abre cuando se cobra la cuenta.' },
    vencida: { titulo: 'Esta encuesta ya venció', texto: 'Gracias por visitarnos.' },
};

function Estrellas({
    valor,
    onChange,
    grande = false,
    label,
}: {
    valor: number;
    onChange: (v: number) => void;
    grande?: boolean;
    label: string;
}) {
    return (
        <div role="radiogroup" aria-label={label} className="flex gap-1">
            {[1, 2, 3, 4, 5].map((n) => (
                <button
                    key={n}
                    type="button"
                    role="radio"
                    aria-checked={valor === n}
                    aria-label={`${n} de 5`}
                    onClick={() => onChange(valor === n && !grande ? 0 : n)}
                    className="cursor-pointer p-0.5"
                >
                    <Star
                        className={cn(
                            grande ? 'h-10 w-10' : 'h-6 w-6',
                            n <= valor ? 'fill-amber-400 text-amber-400' : 'text-slate-300',
                        )}
                    />
                </button>
            ))}
        </div>
    );
}

export default function EncuestaShow({ token, estado, sucursal, mozo }: Props) {
    const form = useForm({
        puntaje: 0,
        comida: 0,
        atencion: 0,
        rapidez: 0,
        limpieza: 0,
        comentario: '',
        nombre: '',
        contacto: '',
    });
    const errores = form.errors as Record<string, string | undefined>;

    function enviar(e: FormEvent) {
        e.preventDefault();
        form.transform((d) => ({
            ...d,
            comida: d.comida || null,
            atencion: d.atencion || null,
            rapidez: d.rapidez || null,
            limpieza: d.limpieza || null,
        }));
        form.post(`/encuesta/${token}`, { preserveScroll: true });
    }

    return (
        <CartaLayout>
            <Head title={`Califica tu visita · ${sucursal.nombre}`} />

            <header className="bg-slate-950 px-5 pt-6 pb-5 text-white">
                <p className="text-xs text-slate-300">{sucursal.nombre}</p>
                <h1 className="mt-1 text-xl font-extrabold tracking-tight">¿Cómo te atendimos?</h1>
                {mozo && <p className="text-xs text-slate-400">Te atendió {mozo}</p>}
            </header>

            <main className="px-5 py-6">
                {estado !== 'abierta' ? (
                    <div className="flex flex-col items-center gap-3 py-10 text-center">
                        <span
                            className={cn(
                                'flex h-14 w-14 items-center justify-center rounded-full',
                                estado === 'respondida' ? 'bg-rose-50 text-rose-600' : 'bg-slate-100 text-slate-500',
                            )}
                        >
                            {estado === 'respondida' ? <Heart className="h-7 w-7" /> : <Clock className="h-7 w-7" />}
                        </span>
                        <p className="text-lg font-bold">{CERRADA[estado].titulo}</p>
                        <p className="text-sm text-slate-600">{CERRADA[estado].texto}</p>
                    </div>
                ) : (
                    <form onSubmit={enviar} className="space-y-6">
                        <section className="flex flex-col items-center gap-2 text-center">
                            <Estrellas
                                grande
                                label="Calificación general"
                                valor={form.data.puntaje}
                                onChange={(v) => form.setData('puntaje', v)}
                            />
                            <p className="h-5 text-sm font-semibold text-slate-700">{TEXTOS[form.data.puntaje]}</p>
                            {errores.puntaje && <p className="text-sm text-red-600">{errores.puntaje}</p>}
                        </section>

                        <section className="divide-y divide-slate-100 rounded-2xl border border-slate-100">
                            {ASPECTOS.map((a) => (
                                <div key={a.clave} className="flex items-center justify-between gap-3 px-4 py-2.5">
                                    <span className="text-sm font-medium">{a.label}</span>
                                    <Estrellas
                                        label={a.label}
                                        valor={form.data[a.clave]}
                                        onChange={(v) => form.setData(a.clave, v)}
                                    />
                                </div>
                            ))}
                        </section>

                        <label className="block">
                            <span className="mb-1 block text-sm font-bold">Comentario</span>
                            <textarea
                                rows={4}
                                maxLength={1000}
                                value={form.data.comentario}
                                onChange={(e) => form.setData('comentario', e.target.value)}
                                placeholder="Cuéntanos qué te gustó o qué podemos mejorar"
                                className="w-full rounded-2xl border border-slate-200 px-4 py-3 text-sm outline-none focus:border-slate-400"
                            />
                            {errores.comentario && <span className="text-sm text-red-600">{errores.comentario}</span>}
                        </label>

                        <div className="grid grid-cols-2 gap-3">
                            <label className="block">
                                <span className="mb-1 block text-xs font-semibold text-slate-600">
                                    Nombre (opcional)
                                </span>
                                <input
                                    maxLength={80}
                                    value={form.data.nombre}
                                    onChange={(e) => form.setData('nombre', e.target.value)}
                                    className="w-full rounded-xl border border-slate-200 px-3 py-2.5 text-sm outline-none focus:border-slate-400"
                                />
                            </label>
                            <label className="block">
                                <span className="mb-1 block text-xs font-semibold text-slate-600">
                                    Teléfono o correo (opcional)
                                </span>
                                <input
                                    maxLength={100}
                                    value={form.data.contacto}
                                    onChange={(e) => form.setData('contacto', e.target.value)}
                                    className="w-full rounded-xl border border-slate-200 px-3 py-2.5 text-sm outline-none focus:border-slate-400"
                                />
                            </label>
                        </div>

                        <button
                            type="submit"
                            disabled={form.processing || form.data.puntaje === 0}
                            className="w-full cursor-pointer rounded-2xl bg-rose-600 py-3.5 text-sm font-bold text-white disabled:cursor-not-allowed disabled:opacity-50"
                        >
                            Enviar
                        </button>
                    </form>
                )}
            </main>
        </CartaLayout>
    );
}

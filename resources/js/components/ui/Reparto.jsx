/**
 * En qué partes se divide un total: una barra por tramos y, debajo, cada parte
 * con su nombre, su cifra y su porcentaje (el color nunca va solo).
 *
 *   partes  — [{ nombre, valor, color }]
 *   formato — cómo se escribe cada cifra
 */
export default function Reparto({ titulo, partes, formato = String, cargando = false }) {
    const total = partes.reduce((suma, p) => suma + Math.max(0, p.valor), 0);
    const porcentaje = (valor) => (total > 0 ? Math.round((Math.max(0, valor) / total) * 100) : 0);
    const visibles = cargando ? [] : partes.filter((p) => p.valor > 0);

    return (
        // Cuando las tarjetas van arriba, el gráfico ocupa la fila entera.
        <figure className="col-span-full rounded-xl border border-edge bg-white p-3 shadow-sm">
            <figcaption className="mb-2.5 text-xs font-bold text-warm-900">{titulo}</figcaption>

            {/* 2px de separación entre tramos; sin datos queda la pista gris. */}
            <div
                role="img"
                aria-label={
                    visibles.length
                        ? visibles.map((p) => `${p.nombre}: ${porcentaje(p.valor)}%`).join(', ')
                        : 'Sin datos todavía'
                }
                className="flex h-2.5 gap-0.5 overflow-hidden rounded-full bg-slate-100"
            >
                {visibles.map((p) => (
                    <span
                        key={p.nombre}
                        title={`${p.nombre}: ${formato(p.valor)} (${porcentaje(p.valor)}%)`}
                        className="h-full min-w-1 transition-[flex-grow] duration-500"
                        style={{ flexGrow: p.valor, flexBasis: 0, backgroundColor: p.color }}
                    />
                ))}
            </div>

            {visibles.length === 0 ? (
                <p className="mt-2.5 text-xs text-warm-500">{cargando ? 'Cargando…' : 'Sin datos todavía'}</p>
            ) : (
                <ul className="mt-2.5 space-y-1.5">
                    {partes.map((p) => (
                        <li key={p.nombre} className="flex items-center gap-2 text-xs">
                            <span
                                aria-hidden="true"
                                className="h-2.5 w-2.5 shrink-0 rounded-[3px]"
                                style={{ backgroundColor: p.color }}
                            />
                            <span className="min-w-0 flex-1 truncate text-warm-500" title={p.nombre}>
                                {p.nombre}
                            </span>
                            <span className="shrink-0 font-semibold tabular-nums text-warm-900">
                                {formato(p.valor)}
                            </span>
                            <span className="w-9 shrink-0 text-right tabular-nums text-warm-500">
                                {porcentaje(p.valor)}%
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </figure>
    );
}

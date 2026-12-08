import { cn } from '@/components/ui/cn';

interface Props {
    /** Alto del ícono en píxeles; el nombre se ajusta a él. */
    size?: number;
    /** Muestra el nombre al lado (o debajo, con `vertical`). */
    conNombre?: boolean;
    vertical?: boolean;
    /** Para fondos oscuros fijos (el panel del login); en el tema oscuro se ajusta solo. */
    sobreOscuro?: boolean;
    /** Sin animación: el logo ya armado. */
    quieto?: boolean;
    className?: string;
}

/** La campana de servicio humeante de Platyum: el aro se traza, la campana cae y sale el vapor. */
export function LogoIcono({ size = 32, sobreOscuro, quieto, className }: Omit<Props, 'conNombre' | 'vertical'>) {
    return (
        <svg
            width={size}
            height={size}
            viewBox="0 0 300 300"
            role="img"
            aria-label="Platyum"
            className={cn('logo-platyum shrink-0', sobreOscuro && 'sobre-oscuro', quieto && 'quieto', className)}
        >
            <circle
                className="aro"
                cx="150"
                cy="150"
                r="130"
                pathLength="100"
                fill="none"
                stroke="#FF6B35"
                strokeWidth="12"
            />
            <g className="orbita" fill="#FFC857">
                <circle cx="150" cy="20" r="16" />
                <circle cx="263" cy="215" r="16" />
                <circle cx="37" cy="215" r="16" />
            </g>
            <g fill="none" stroke="#FFC857" strokeWidth="12" strokeLinecap="round">
                <path className="pieza vapor" d="M120 100q-12-14 0-28t0-26" />
                <path className="pieza vapor" style={{ animationDelay: '0.6s' }} d="M150 92q-12-14 0-28t0-26" />
                <path className="pieza vapor" style={{ animationDelay: '1.2s' }} d="M180 100q-12-14 0-28t0-26" />
            </g>
            <g className="pieza campana" fill="var(--logo-tinta)">
                <path d="M75 200a75 75 0 0 1 150 0z" />
                <circle cx="150" cy="120" r="10" />
                <rect x="60" y="210" width="180" height="14" rx="7" />
            </g>
        </svg>
    );
}

export default function Logo({ size = 32, conNombre = true, vertical, sobreOscuro, quieto, className }: Props) {
    return (
        <span
            className={cn(
                'logo-platyum inline-flex items-center',
                vertical ? 'flex-col gap-3' : 'gap-2',
                sobreOscuro && 'sobre-oscuro',
                quieto && 'quieto',
                className,
            )}
        >
            <LogoIcono size={size} sobreOscuro={sobreOscuro} quieto={quieto} />
            {conNombre && (
                <span
                    className="nombre font-['Sora'] leading-none font-extrabold tracking-tight text-[var(--logo-tinta)]"
                    style={{ fontSize: Math.round(size * (vertical ? 0.42 : 0.62)) }}
                >
                    platyum<span className="text-[#FF6B35]"> erp</span>
                </span>
            )}
        </span>
    );
}

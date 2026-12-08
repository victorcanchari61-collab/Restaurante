import { useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { ChevronDown, ChevronUp, Home } from 'lucide-react';
import { coincideRuta, gruposPara } from '../config/navigation';
import { useAuth } from '../lib/auth';
import { cn } from './ui';
import SubmenuFlotante from './SubmenuFlotante';
import { IconoModulo } from './iconos';

const BOTON_SUPERIOR =
    'flex shrink-0 cursor-pointer items-center rounded-lg px-3 py-1.5 text-[13px] font-semibold transition-colors';
const BOTON_INFERIOR =
    'flex shrink-0 cursor-pointer items-center rounded-full px-3 py-1.5 text-[13px] font-semibold transition-colors';
const ACTIVO_SUPERIOR = 'bg-primary-600/15 text-primary-700 shadow-[inset_0_-2px_0_var(--grad-start)]';
const ACTIVO_INFERIOR = 'bg-primary-600/15 text-primary-700 shadow-[inset_3px_0_0_var(--grad-start)]';
const INACTIVO = 'text-slate-500 hover:bg-primary-600/10 hover:text-primary-700';

/**
 * Barra de navegación horizontal: Inicio y un botón por módulo. Cada módulo
 * abre sus vistas en un panel flotante.
 *
 * `superior` va en la franja de arriba y muestra todos los nombres mientras
 * entren; si no, pasa a solo iconos y deja a la vista el nombre del módulo
 * activo. `inferior` es la píldora fija abajo: solo el módulo activo muestra
 * su nombre, los demás quedan como iconos.
 */
export default function BarraNavegacion({ colocacion = 'superior', active, onSelect }) {
    const { pathname } = useLocation();
    const navigate = useNavigate();
    const superior = colocacion === 'superior';
    const ruta = active ?? pathname;
    const ir = onSelect ?? ((to) => navigate(to));
    const [abierto, setAbierto] = useState(null);

    const { user } = useAuth();
    const grupos = useMemo(() => gruposPara(user), [user]);
    const grupoActivo = grupos.find((grupo) => grupo.items.some((item) => coincideRuta(ruta, item.to)));
    const grupoAbierto = grupos.find((grupo) => grupo.id === abierto?.id);

    // Al cambiar de vista se cierra el panel que hubiera abierto.
    useEffect(() => {
        setAbierto(null);
    }, [ruta]);

    // Arriba: ¿entran todos los nombres? Se mide la fila con los nombres a la
    // vista; si se desborda, pasa a iconos y recuerda cuánto medía completa.
    const visor = useRef(null);
    const fila = useRef(null);
    const anchoCompleto = useRef(0);
    const [compacta, setCompacta] = useState(false);

    useLayoutEffect(() => {
        if (!superior) return undefined;
        const caja = visor.current;
        const contenido = fila.current;
        if (!caja || !contenido) return undefined;

        const medir = () => {
            if (!compacta) {
                if (contenido.offsetWidth > caja.clientWidth + 1) {
                    anchoCompleto.current = contenido.offsetWidth;
                    setCompacta(true);
                }
            } else if (anchoCompleto.current && caja.clientWidth >= anchoCompleto.current) {
                setCompacta(false);
            }
        };

        medir();
        const observador = new ResizeObserver(medir);
        observador.observe(caja);
        observador.observe(contenido);
        return () => observador.disconnect();
    }, [superior, compacta, grupos.length]);

    const boton = superior ? BOTON_SUPERIOR : BOTON_INFERIOR;
    const activo = superior ? ACTIVO_SUPERIOR : ACTIVO_INFERIOR;
    const Flecha = superior ? ChevronDown : ChevronUp;

    return (
        <nav
            aria-label="Menú principal"
            className={cn(
                'pointer-events-none z-40 flex',
                superior ? 'relative min-w-0 flex-1 self-stretch' : 'fixed inset-x-0 bottom-0 justify-center px-3 pb-2',
            )}
        >
            <div
                ref={visor}
                // La tabla aparta su paginación de la barra fija de abajo.
                data-barra-inferior={superior ? undefined : true}
                className={cn(
                    'pointer-events-auto flex max-w-full items-center overflow-x-auto [scrollbar-width:none] [&::-webkit-scrollbar]:hidden',
                    superior ? 'min-w-0 flex-1' : 'rounded-full border border-slate-200 bg-white p-1 shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]',
                )}
            >
                <div ref={fila} className={cn('flex shrink-0 items-center', superior ? 'gap-0.5' : 'gap-1')}>
                    <button
                        type="button"
                        data-sys="brand"
                        onClick={() => {
                            setAbierto(null);
                            ir('/dashboard');
                        }}
                        aria-current={ruta === '/dashboard' ? 'page' : undefined}
                        className={cn(boton, 'gap-2', !superior && 'px-4', ruta === '/dashboard' ? activo : INACTIVO)}
                    >
                        <IconoModulo icon={Home} size={17} />
                        Inicio
                    </button>

                    {grupos.map((grupo) => {
                        const tieneActiva = grupo.id === grupoActivo?.id;
                        const desplegado = abierto?.id === grupo.id;
                        const conNombre = tieneActiva || desplegado || (superior && !compacta);

                        return (
                            <button
                                key={grupo.id}
                                type="button"
                                data-sys={grupo.sys}
                                aria-haspopup="menu"
                                aria-expanded={desplegado}
                                aria-label={grupo.label}
                                title={grupo.label}
                                onClick={(e) => {
                                    const ancla = e.currentTarget;
                                    setAbierto((previo) =>
                                        previo?.id === grupo.id ? null : { id: grupo.id, ancla },
                                    );
                                }}
                                className={cn(boton, 'group', tieneActiva || desplegado ? activo : INACTIVO)}
                            >
                                <IconoModulo icon={grupo.icon} sys={grupo.sys} size={17} className="shrink-0" />
                                {/* El nombre se ve siempre en el módulo activo (o el desplegado);
                                    arriba en todos si entran; si no, al pasar el mouse. */}
                                <span
                                    aria-hidden="true"
                                    className={cn(
                                        'grid transition-[grid-template-columns,opacity] duration-200 ease-out',
                                        conNombre
                                            ? 'grid-cols-[1fr] opacity-100'
                                            : 'grid-cols-[0fr] opacity-0 group-hover:grid-cols-[1fr] group-hover:opacity-100 group-focus-visible:grid-cols-[1fr] group-focus-visible:opacity-100',
                                    )}
                                >
                                    <span className="overflow-hidden whitespace-nowrap">
                                        <span className="block pl-2">{grupo.label}</span>
                                    </span>
                                </span>
                                {tieneActiva && (
                                    <Flecha
                                        size={14}
                                        className={cn(
                                            'ml-1.5 transition-transform duration-200',
                                            (superior ? desplegado : !desplegado) && 'rotate-180',
                                        )}
                                    />
                                )}
                            </button>
                        );
                    })}
                </div>
            </div>

            {grupoAbierto && abierto && (
                <SubmenuFlotante
                    group={grupoAbierto}
                    ancla={abierto.ancla}
                    activePath={ruta}
                    colocacion={superior ? 'abajo' : 'arriba'}
                    onSelect={(to) => {
                        setAbierto(null);
                        ir(to);
                    }}
                    onCerrar={() => setAbierto(null)}
                />
            )}
        </nav>
    );
}

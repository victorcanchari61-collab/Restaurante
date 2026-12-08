import { usePage } from '@inertiajs/react';
import { UtensilsCrossed } from 'lucide-react';
import { useEffect, useRef, useState } from 'react';
import {
    ChevronDown,
    ChevronLeft,
    ChevronRight,
    ChevronsLeft,
    ChevronsRight,
    EyeOff,
    Home,
    PanelLeft,
    PanelLeftClose,
    PanelLeftOpen,
    PanelRight,
    PanelRightClose,
    PanelRightOpen,
    X,
} from 'lucide-react';
import { coincideRuta, gruposPara, navGroups } from '../config/navigation';
import { useAuth } from '../lib/auth';
import SubmenuFlotante from './SubmenuFlotante';
import { useAccesosAlPasar } from './accesos/useAccesosAlPasar';
import { cn } from './ui';
import { IconoModulo } from './iconos';

/** Espera corta antes de desplegar al pasar el cursor: evita que se abra al cruzar el borde sin querer. */
const ESPERA_HOVER = 140;
/** Antes de replegarse: da tiempo a cruzar del menú a su panel de accesos. */
const ESPERA_SALIDA = 200;

/**
 * Menú lateral. Se puede contraer a iconos, desplegar al pasar el cursor,
 * cambiar de lado (izquierda/derecha) y ocultar. En móvil entra como panel
 * deslizante.
 */
export default function Sidebar({
    active,
    onSelect,
    collapsed,
    onToggleCollapsed,
    mobileOpen,
    onCloseMobile,
    oculto,
    onOcultar,
    lado,
    onLado,
}) {
    const derecha = lado === 'derecha';
    const { user } = useAuth();
    const grupos = gruposPara(user);
    // Con el menú abierto, pasar el mouse por una vista muestra al lado sus botones.
    const accesos = useAccesosAlPasar({ onAbrirVista: onSelect });

    // Contraído, el sider se despliega solo al pasar el cursor y vuelve a su
    // ancho de iconos al salir.
    const [desplegadoAlPasar, setDesplegadoAlPasar] = useState(false);
    const [escritorio, setEscritorio] = useState(
        () => typeof window !== 'undefined' && window.matchMedia('(min-width: 1024px)').matches,
    );
    const temporizador = useRef(undefined);
    const cancelarEspera = () => window.clearTimeout(temporizador.current);

    useEffect(() => () => window.clearTimeout(temporizador.current), []);

    useEffect(() => {
        const mq = window.matchMedia('(min-width: 1024px)');
        const cambio = () => {
            setEscritorio(mq.matches);
            if (!mq.matches) setDesplegadoAlPasar(false);
        };
        mq.addEventListener('change', cambio);
        return () => mq.removeEventListener('change', cambio);
    }, []);

    // `contraido` es lo que se ve: contraído de verdad o desplegado solo por el cursor.
    const contraido = escritorio && collapsed && !desplegadoAlPasar;

    // Empieza abierto el grupo que contiene la vista activa.
    const [open, setOpen] = useState(() => {
        const group = navGroups.find((g) => g.items.some((i) => coincideRuta(active, i.to)));
        return group ? [group.id] : [];
    });

    // Al navegar a otro módulo se abre su grupo (si el sider está desplegado).
    useEffect(() => {
        const group = navGroups.find((g) => g.items.some((i) => coincideRuta(active, i.to)));
        if (!group) return;
        setOpen((prev) => (prev.includes(group.id) ? prev : [...prev, group.id]));
    }, [active]);

    const entrar = () => {
        cancelarEspera();
        if (!collapsed || oculto || !escritorio) return;
        temporizador.current = window.setTimeout(() => setDesplegadoAlPasar(true), ESPERA_HOVER);
    };

    const salir = () => {
        cancelarEspera();
        temporizador.current = window.setTimeout(() => {
            setDesplegadoAlPasar(false);
            if (collapsed) setOpen([]);
        }, ESPERA_SALIDA);
    };

    // El tirador y el botón del pie fijan el estado: si el cursor lo desplegó,
    // al pulsar queda desplegado.
    const alternar = () => {
        cancelarEspera();
        setDesplegadoAlPasar(false);
        setOpen([]);
        onToggleCollapsed();
    };

    const toggleGroup = (id) =>
        setOpen((prev) => {
            if (prev.includes(id)) return prev.filter((g) => g !== id);
            // Expandido pueden quedar varios grupos abiertos; contraído no,
            // porque los paneles flotantes se montarían uno sobre otro.
            return contraido ? [id] : [...prev, id];
        });

    return (
        <>
            {mobileOpen && (
                <div
                    className="fixed inset-0 z-30 bg-black/35 backdrop-blur-[2px] lg:hidden"
                    onClick={onCloseMobile}
                    aria-hidden="true"
                />
            )}

            <aside
                aria-label="Menú principal"
                onMouseEnter={entrar}
                onMouseLeave={salir}
                className={cn(
                    'fixed inset-y-0 z-40 flex w-64 flex-col border-slate-200 bg-white transition-[width,transform] duration-200',
                    derecha ? 'right-0 border-l' : 'left-0 border-r',
                    contraido ? 'lg:w-[72px]' : 'lg:w-56',
                    mobileOpen ? 'translate-x-0' : derecha ? 'translate-x-full' : '-translate-x-full',
                    // Oculto se sale de pantalla deslizándose; la franja superior
                    // deja un botón para traerlo de vuelta.
                    oculto ? (derecha ? 'lg:translate-x-full' : 'lg:-translate-x-full') : 'lg:translate-x-0',
                    // La vista previa del cursor flota sobre el contenido: se separa con sombra.
                    desplegadoAlPasar && 'lg:shadow-[0_18px_45px_-18px_rgb(15_23_42/0.25)]',
                )}
            >
                {/* Tirador en el borde: contrae o expande sin buscar el pie. */}
                {!oculto && (
                    <button
                        type="button"
                        onClick={alternar}
                        aria-label={collapsed ? 'Expandir menú' : 'Contraer menú'}
                        title={collapsed ? 'Fijar menú expandido' : 'Contraer menú'}
                        className={cn(
                            'absolute top-1/2 z-50 hidden size-6 -translate-y-1/2 cursor-pointer items-center justify-center',
                            'rounded-full border border-slate-200 bg-white text-slate-500 shadow-sm transition-colors',
                            'hover:border-slate-300 hover:text-slate-900 lg:flex',
                            derecha ? '-left-3' : '-right-3',
                        )}
                    >
                        {collapsed ? (
                            derecha ? (
                                <ChevronLeft size={14} />
                            ) : (
                                <ChevronRight size={14} />
                            )
                        ) : derecha ? (
                            <ChevronRight size={14} />
                        ) : (
                            <ChevronLeft size={14} />
                        )}
                    </button>
                )}

                {/* Cabecera: logo o botón para desplegar. */}
                <div
                    className={cn(
                        'flex h-16 shrink-0 items-center border-b border-slate-200 px-3',
                        contraido ? 'justify-center' : 'justify-between',
                    )}
                >
                    {contraido ? (
                        <button
                            type="button"
                            onClick={alternar}
                            aria-label="Desplegar menú"
                            title="Desplegar menú"
                            className="rounded-md p-1.5 text-slate-500 transition hover:bg-slate-50 hover:text-slate-900"
                        >
                            {derecha ? <ChevronsLeft size={20} /> : <ChevronsRight size={20} />}
                        </button>
                    ) : (
                        <Marca />
                    )}

                    <button
                        type="button"
                        onClick={onCloseMobile}
                        aria-label="Cerrar menú"
                        className="rounded-md p-1 text-slate-500 hover:bg-slate-50 lg:hidden"
                    >
                        <X size={18} />
                    </button>
                </div>

                {/* Navegación */}
                <nav onMouseLeave={accesos.salir} className="flex-1 space-y-1 overflow-x-hidden overflow-y-auto p-2">
                    <div data-sys="brand">
                        <NavButton
                            icon={<IconoModulo icon={Home} size={18} />}
                            label="Inicio"
                            active={active === '/dashboard'}
                            collapsed={contraido}
                            lado={lado}
                            onClick={() => onSelect('/dashboard')}
                        />
                    </div>

                    {grupos.map((group) => (
                        <NavGroupBlock
                            key={group.id}
                            group={group}
                            active={active}
                            collapsed={contraido}
                            lado={lado}
                            open={open.includes(group.id)}
                            onToggle={() => toggleGroup(group.id)}
                            onSelect={onSelect}
                            accesos={accesos}
                        />
                    ))}
                    {accesos.panel}
                </nav>

                {/* Pie: contraer, cambiar de lado y ocultar. */}
                <div
                    className={cn(
                        'hidden shrink-0 gap-1 border-t border-slate-200 p-2 lg:flex',
                        contraido && 'flex-col',
                    )}
                >
                    <button
                        type="button"
                        onClick={alternar}
                        aria-label={collapsed ? 'Expandir menú' : 'Contraer menú'}
                        title={collapsed ? 'Fijar expandido' : 'Contraer'}
                        className={cn(
                            'flex flex-1 cursor-pointer items-center gap-2 rounded-lg px-3 py-2 text-sm',
                            'text-slate-500 transition-colors hover:bg-slate-50 hover:text-slate-900',
                            contraido && 'justify-center px-0',
                        )}
                    >
                        {collapsed ? (
                            derecha ? (
                                <PanelRightOpen size={18} />
                            ) : (
                                <PanelLeftOpen size={18} />
                            )
                        ) : derecha ? (
                            <PanelRightClose size={18} />
                        ) : (
                            <PanelLeftClose size={18} />
                        )}
                        {!contraido && <span>{collapsed ? 'Expandir' : 'Contraer'}</span>}
                    </button>

                    <button
                        type="button"
                        onClick={() => {
                            cancelarEspera();
                            setDesplegadoAlPasar(false);
                            onLado(derecha ? 'izquierda' : 'derecha');
                        }}
                        aria-label={derecha ? 'Mover menú a la izquierda' : 'Mover menú a la derecha'}
                        title={derecha ? 'Mover a la izquierda' : 'Mover a la derecha'}
                        className="flex cursor-pointer items-center justify-center rounded-lg px-3 py-2 text-slate-500 transition-colors hover:bg-slate-50 hover:text-slate-900"
                    >
                        {derecha ? <PanelLeft size={18} /> : <PanelRight size={18} />}
                    </button>

                    <button
                        type="button"
                        onClick={() => {
                            cancelarEspera();
                            setDesplegadoAlPasar(false);
                            onOcultar();
                        }}
                        aria-label="Ocultar menú"
                        title="Ocultar menú"
                        className="flex cursor-pointer items-center justify-center rounded-lg px-3 py-2 text-slate-500 transition-colors hover:bg-slate-50 hover:text-slate-900"
                    >
                        <EyeOff size={18} />
                    </button>
                </div>
            </aside>
        </>
    );
}

function NavGroupBlock({ group, active, collapsed, lado, open, onToggle, onSelect, accesos }) {
    const hasActive = group.items.some((item) => coincideRuta(active, item.to));
    const GroupIcon = group.icon;
    const derecha = lado === 'derecha';

    // Botón desde el que se abre el panel flotante cuando el sider está contraído.
    const [ancla, setAncla] = useState(null);

    if (collapsed) {
        return (
            <div data-sys={group.sys}>
                <NavButton
                    icon={<IconoModulo icon={GroupIcon} sys={group.sys} size={18} />}
                    label={group.label}
                    active={hasActive}
                    collapsed
                    lado={lado}
                    onClick={(e) => {
                        setAncla(e.currentTarget);
                        onToggle();
                    }}
                />

                {open && ancla && (
                    <SubmenuFlotante
                        group={group}
                        ancla={ancla}
                        activePath={active}
                        colocacion="derecha"
                        lado={lado}
                        onSelect={(to) => {
                            onSelect(to);
                            onToggle();
                        }}
                        onCerrar={onToggle}
                    />
                )}
            </div>
        );
    }

    return (
        <div data-sys={group.sys}>
            <button
                type="button"
                onClick={onToggle}
                aria-expanded={open}
                className={cn(
                    'flex w-full cursor-pointer items-center gap-2.5 rounded-lg px-3 py-2 text-sm font-semibold transition-colors',
                    hasActive ? 'text-primary-700' : 'text-slate-500 hover:bg-slate-50 hover:text-slate-900',
                )}
            >
                <IconoModulo icon={GroupIcon} sys={group.sys} size={18} className="shrink-0" />
                <span className="flex-1 truncate text-left">
                    <span className="text-grad">{group.label}</span>
                </span>
                <ChevronDown
                    size={15}
                    className={cn('shrink-0 transition-transform duration-200', open && 'rotate-180')}
                />
            </button>

            <div
                className={cn(
                    'grid transition-[grid-template-rows] duration-200',
                    open ? 'grid-rows-[1fr]' : 'grid-rows-[0fr]',
                )}
            >
                <div className="overflow-hidden">
                    <div
                        className={cn(
                            'mt-1 space-y-0.5 border-slate-200',
                            derecha ? 'mr-4 border-r pr-2' : 'ml-4 border-l pl-2',
                        )}
                    >
                        {group.items.map((item) => (
                            <NavButton
                                key={item.to}
                                icon={<IconoModulo icon={item.icon} sys={group.sys} size={16} />}
                                label={item.label}
                                active={coincideRuta(active, item.to)}
                                collapsed={false}
                                lado={lado}
                                onClick={() => onSelect(item.to)}
                                onMouseEnter={(e) => {
                                    const menu = e.currentTarget.closest('aside').getBoundingClientRect();
                                    accesos.entrar(item, group.sys, e.currentTarget.getBoundingClientRect(), menu);
                                }}
                                conAccesos={accesos.tieneAccesos(item.to)}
                                small
                            />
                        ))}
                    </div>
                </div>
            </div>
        </div>
    );
}

function NavButton({
    icon,
    label,
    active,
    collapsed,
    lado = 'izquierda',
    onClick,
    onMouseEnter,
    conAccesos = false,
    small = false,
}) {
    const derecha = lado === 'derecha';

    return (
        <button
            type="button"
            onClick={onClick}
            onMouseEnter={onMouseEnter}
            title={collapsed ? label : undefined}
            aria-current={active ? 'page' : undefined}
            className={cn(
                'group relative flex w-full cursor-pointer items-center gap-2.5 rounded-lg transition-colors',
                small ? 'px-2.5 py-1.5 text-[13px]' : 'px-3 py-2 text-sm font-medium',
                collapsed && 'justify-center px-0',
                active
                    ? 'bg-primary-600/10 font-semibold text-primary-700'
                    : 'text-slate-500 hover:bg-slate-50 hover:text-slate-900',
            )}
        >
            {active && (
                <span
                    className={cn(
                        'absolute top-1/2 h-5 w-1 -translate-y-1/2 bg-primary-600',
                        derecha ? '-right-2 rounded-l-full' : '-left-2 rounded-r-full',
                    )}
                />
            )}
            <span className={cn('shrink-0', active && 'text-primary-600')}>{icon}</span>
            {!collapsed && <span className="flex-1 truncate text-left">{label}</span>}
            {conAccesos && !collapsed && (
                <ChevronRight size={13} aria-hidden="true" className="shrink-0 opacity-0 group-hover:opacity-70" />
            )}
        </button>
    );
}

/** El nombre del sistema con su logo, arriba del menú. */
function Marca() {
    const { props } = usePage();
    return (
        <span className="flex items-center gap-2">
            <span className="sys-gradient flex h-8 w-8 items-center justify-center rounded-lg text-white">
                <UtensilsCrossed size={16} />
            </span>
            <span className="font-display text-lg font-extrabold text-grad">{props.name}</span>
        </span>
    );
}

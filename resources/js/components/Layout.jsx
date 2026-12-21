import { useCallback, useContext, useEffect, useState } from 'react';
import { useLocation, useNavigate } from '../lib/rutas';
import { ChevronDown, FileText, LayoutDashboard, PanelLeftOpen, PanelRightOpen } from 'lucide-react';
import { claveDeRuta, resolverRuta, sistemaDeRuta } from '../config/navigation';
import { useAuth } from '../lib/auth';
import { useAutoOcultar, useFormatoNavegacion, useLadoNavegacion, usePosicionPestanas } from '../lib/formatoNavegacion';
import { VistaEnFondoContexto } from './accesos/contextos';
import Alertas from './Alertas';
import BuscadorVistas from './BuscadorVistas';
import NavegacionMovil from './NavegacionMovil';
import { CabeceraContexto } from './PageHeader';
import BarraNavegacion from './BarraNavegacion';
import { DegradadosIconos, IconoModulo } from './iconos';
import { BarraPestanas, CajonPestanas, ColumnaPestanas, usePestanasTrabajo } from './pestanas';
import Sidebar from './Sidebar';
import UserMenu from './UserMenu';
import { cn } from './ui';

const COLLAPSE_STORAGE = 'sidebar_collapsed';

/** Lo que la barra de pestañas necesita saber de una vista. */
function datosPestana(clave) {
    if (clave === '/dashboard') {
        return { clave, etiqueta: 'Dashboard', titulo: 'Dashboard', icono: LayoutDashboard, sys: 'brand' };
    }

    const { group, item } = resolverRuta(clave);
    if (item) {
        return {
            clave,
            etiqueta: item.label,
            titulo: group ? `${group.label} › ${item.label}` : item.label,
            icono: item.icon,
            sys: group?.sys ?? 'brand',
        };
    }

    const nombre = clave.split('/').filter(Boolean).pop() ?? 'Vista';
    return {
        clave,
        etiqueta: nombre.charAt(0).toUpperCase() + nombre.slice(1).replace(/-/g, ' '),
        titulo: clave,
        icono: FileText,
        sys: 'brand',
    };
}

export default function Layout({ children }) {
    // Una vista montada en el fondo (acceso rápido del menú) solo aporta su contenido y sus ventanas.
    const enFondo = useContext(VistaEnFondoContexto);
    return enFondo ? children : <Estructura>{children}</Estructura>;
}

/**
 * Estructura de la aplicación: la navegación (menú lateral, barra inferior o
 * barra superior), la franja con las pestañas, la cuenta y las alertas, y el
 * área de trabajo.
 */
function Estructura({ children }) {
    const { pathname } = useLocation();
    const navigate = useNavigate();
    const { user } = useAuth();
    const claveUsuario = user?.id ?? 'anon';

    const [formato, setFormato] = useFormatoNavegacion(`restaurante.navegacion.${claveUsuario}`);
    const [lado, setLado] = useLadoNavegacion(`restaurante.lado.${claveUsuario}`);
    const [ocultarBarra, setOcultarBarra] = useAutoOcultar(`restaurante.ocultar-barra.${claveUsuario}`);
    const [posPestanas, setPosPestanas] = usePosicionPestanas(`restaurante.pestanas-posicion.${claveUsuario}`);
    const [ocultarPestanas, setOcultarPestanas] = useAutoOcultar(`restaurante.ocultar-pestanas.${claveUsuario}`, true);

    const [collapsed, setCollapsed] = useState(() => {
        try {
            return localStorage.getItem(COLLAPSE_STORAGE) === '1';
        } catch {
            return false;
        }
    });
    const [mobileOpen, setMobileOpen] = useState(false);
    // En el celular las pestañas viven en un cajón que sale por la izquierda.
    const [cajon, setCajon] = useState(false);
    const cerrarCajon = useCallback(() => setCajon(false), []);
    const [oculto, setOculto] = useState(false);
    // Cuántas cabeceras de la vista muestran la cuenta: con alguna, el Layout no necesita su propia franja.
    const [cabecerasConCuenta, setCabecerasConCuenta] = useState(0);
    const registrarCabecera = useCallback(() => {
        setCabecerasConCuenta((n) => n + 1);
        return () => setCabecerasConCuenta((n) => n - 1);
    }, []);

    // El color del módulo abierto. También en <body>: las ventanas y menús se pintan allí.
    const sys = sistemaDeRuta(pathname);
    useEffect(() => {
        document.body.dataset.sys = sys;
        return () => {
            delete document.body.dataset.sys;
        };
    }, [sys]);

    const lateral = formato === 'lateral';
    const barra = formato === 'barra';
    // En el celular la navegación es la barra de abajo (NavegacionMovil): arriba
    // queda una sola franja, sea cual sea el formato elegido.
    const esMovil = useEsMovil();
    const superior = formato === 'superior' && !esMovil;
    const derecha = lado === 'derecha';
    // Con la barra inferior las pestañas pueden ir en una columna flotante a un costado (solo en pantallas grandes).
    const columna = barra && !esMovil && posPestanas !== 'arriba';

    // Las pestañas abiertas se recuerdan por usuario; la URL manda al llegar a una vista.
    const pestanas = usePestanasTrabajo({
        claveRuta: claveDeRuta(pathname),
        onNavegar: (clave) => navigate(clave, { replace: true }),
        claveGuardado: `restaurante.pestanas.${claveUsuario}`,
        maximo: 12,
        inicio: '/dashboard',
    });

    // Al cambiar de vista se cierra el panel deslizante del móvil.
    useEffect(() => {
        setMobileOpen(false);
        setCajon(false);
    }, [pathname]);

    // El sider oculto solo tiene sentido en el formato lateral.
    useEffect(() => {
        if (!lateral) {
            setOculto(false);
            setMobileOpen(false);
        }
    }, [lateral]);

    const alternarCollapsed = () => {
        setCollapsed((prev) => {
            const next = !prev;
            try {
                localStorage.setItem(COLLAPSE_STORAGE, next ? '1' : '0');
            } catch {
                /* ignorar */
            }
            return next;
        });
    };

    // Entrar a una vista desde el menú abre su pestaña (o enfoca la que ya la tiene).
    const abrir = (to) => {
        const clave = claveDeRuta(to);
        if (pestanas.claves.includes(clave) || pestanas.caben) pestanas.abrir(clave, to);
        navigate(to);
        setMobileOpen(false);
    };

    const listaPestanas = pestanas.claves.map(datosPestana);
    const pestanaActiva = listaPestanas.find((p) => p.clave === pestanas.activa) ?? listaPestanas[0];

    const opcionesDe = (clave) => {
        const en = pestanas.claves.indexOf(clave);
        return [
            {
                etiqueta: 'Cerrar pestaña',
                onElegir: () => pestanas.cerrar(clave),
                desactivada: pestanas.claves.length <= 1,
            },
            {
                etiqueta: 'Cerrar las demás',
                onElegir: () => pestanas.cerrarOtras(clave),
                desactivada: pestanas.claves.length <= 1,
            },
            {
                etiqueta: columna ? 'Cerrar las de abajo' : 'Cerrar las de la derecha',
                onElegir: () => pestanas.cerrarDerecha(clave),
                desactivada: en === pestanas.claves.length - 1,
            },
        ];
    };

    const margen = lateral
        ? derecha
            ? cn('lg:pl-0', oculto ? 'lg:pr-0' : collapsed ? 'lg:pr-[72px]' : 'lg:pr-56')
            : cn('lg:pr-0', oculto ? 'lg:pl-0' : collapsed ? 'lg:pl-[72px]' : 'lg:pl-56')
        : // La columna de pestañas flota encima del contenido: no lo empuja.
          '';

    const barraPestanas = (
        <BarraPestanas
            pestanas={listaPestanas}
            activa={pestanas.activa}
            onElegir={(clave) => navigate(clave, { replace: true })}
            onCerrar={pestanas.cerrar}
            onMover={pestanas.mover}
            opcionesDe={opcionesDe}
        />
    );

    const cuenta = (
        <>
            <BuscadorVistas onIr={abrir} />
            <Alertas onIr={abrir} />
            <UserMenu
                formato={formato}
                onFormato={setFormato}
                lado={lado}
                onLado={setLado}
                ocultarBarra={ocultarBarra}
                onOcultarBarra={setOcultarBarra}
                posPestanas={posPestanas}
                onPosPestanas={setPosPestanas}
                ocultarPestanas={ocultarPestanas}
                onOcultarPestanas={setOcultarPestanas}
                onIr={abrir}
            />
        </>
    );

    const cabecera = { cuenta: columna ? cuenta : null, registrar: registrarCabecera };

    /** Trae de vuelta el menú oculto: sale del lado donde estaba. */
    const mostrarMenu = (
        <button
            type="button"
            onClick={() => setOculto(false)}
            aria-label="Mostrar menú"
            title="Mostrar menú"
            className="hidden cursor-pointer rounded-lg p-1 text-slate-500 transition-colors hover:bg-white hover:text-slate-900 lg:block"
        >
            {derecha ? <PanelRightOpen size={20} /> : <PanelLeftOpen size={20} />}
        </button>
    );

    return (
        <div data-sys={sys} className="min-h-screen bg-cream">
            <DegradadosIconos />
            {lateral && (
                <Sidebar
                    active={pathname}
                    onSelect={abrir}
                    collapsed={collapsed}
                    onToggleCollapsed={alternarCollapsed}
                    mobileOpen={mobileOpen}
                    onCloseMobile={() => setMobileOpen(false)}
                    oculto={oculto}
                    onOcultar={() => setOculto(true)}
                    lado={lado}
                    onLado={setLado}
                />
            )}

            {/* En el celular manda la navegación móvil; la barra inferior queda para pantallas grandes. */}
            {barra && (
                <div className="hidden lg:block">
                    <BarraNavegacion
                        colocacion="inferior"
                        active={pathname}
                        onSelect={abrir}
                        autoOcultar={ocultarBarra}
                    />
                </div>
            )}
            <NavegacionMovil ruta={pathname} onIr={abrir} />
            {esMovil && (
                <CajonPestanas
                    abierto={cajon}
                    onAbrir={() => setCajon(true)}
                    onCerrarCajon={cerrarCajon}
                    pestanas={listaPestanas}
                    activa={pestanas.activa}
                    onElegir={(clave) => navigate(clave, { replace: true })}
                    onCerrar={pestanas.cerrar}
                    onCerrarOtras={pestanas.cerrarOtras}
                />
            )}
            {columna && (
                <ColumnaPestanas
                    pestanas={listaPestanas}
                    activa={pestanas.activa}
                    onElegir={(clave) => navigate(clave, { replace: true })}
                    onCerrar={pestanas.cerrar}
                    onMover={pestanas.mover}
                    opcionesDe={opcionesDe}
                    lado={posPestanas}
                    autoOcultar={ocultarPestanas}
                />
            )}

            <div className={cn('flex min-h-screen flex-col transition-[padding] duration-200', margen)}>
                {/* Con la barra arriba: una fila blanca con los módulos y la cuenta, y debajo
                    las pestañas, pegadas al contenido (la activa se funde con la página). */}
                {superior ? (
                    <header className="sticky top-0 z-30">
                        <div className="flex h-11 items-center gap-3 border-b border-slate-200 bg-white px-3 sm:px-5">
                            <BarraNavegacion colocacion="superior" active={pathname} onSelect={abrir} />
                            <div className="flex shrink-0 items-center gap-2">{cuenta}</div>
                        </div>
                        <div className="bg-slate-300/60 pl-1 pr-3 pt-1 backdrop-blur sm:pr-5">{barraPestanas}</div>
                    </header>
                ) : columna ? (
                    /* Las pestañas van en la columna: arriba solo queda la cuenta, y si la vista
                       la pone en su propia cabecera, ni eso. */
                    cabecerasConCuenta === 0 && (
                        <header className="sticky top-0 z-30 flex justify-end gap-2 bg-cream/80 px-3 py-1.5 backdrop-blur sm:px-5">
                            {cuenta}
                        </header>
                    )
                ) : esMovil ? (
                    /* En el celular no hay franja de pestañas: un botón con la vista actual abre el
                       cajón (que también sale deslizando el dedo desde el borde izquierdo). */
                    <header className="sticky top-0 z-30 flex items-center gap-2 bg-slate-300/60 px-3 py-1.5 backdrop-blur">
                        {pestanaActiva && (
                            <button
                                type="button"
                                onClick={() => setCajon(true)}
                                aria-label="Ver pestañas abiertas"
                                data-sys={pestanaActiva.sys}
                                className="flex min-w-0 cursor-pointer items-center gap-2 rounded-full bg-white py-1.5 pl-2.5 pr-2 text-xs font-semibold text-primary-700 shadow-sm"
                            >
                                <IconoModulo
                                    icon={pestanaActiva.icono}
                                    sys={pestanaActiva.sys}
                                    size={15}
                                    className="shrink-0"
                                />
                                <span className="truncate">
                                    <span className="text-grad">{pestanaActiva.etiqueta}</span>
                                </span>
                                {listaPestanas.length > 1 && (
                                    <span className="rounded-full bg-slate-100 px-1.5 text-[10px] text-slate-500">
                                        {listaPestanas.length}
                                    </span>
                                )}
                                <ChevronDown size={14} className="shrink-0 -rotate-90 text-slate-400" aria-hidden />
                            </button>
                        )}
                        <div className="ml-auto flex shrink-0 items-center gap-2">{cuenta}</div>
                    </header>
                ) : (
                    /* Una sola franja: las pestañas a la izquierda; la cuenta y la campana a la derecha. */
                    <header className="sticky top-0 z-30 bg-slate-300/60 pl-1 pr-3 pt-1 backdrop-blur sm:pr-5">
                        <div className="flex items-end gap-2">
                            {lateral && (
                                <div className="mb-0.5 flex shrink-0 items-center">
                                    {oculto && !derecha && mostrarMenu}
                                </div>
                            )}

                            <div className="min-w-0 flex-1">{barraPestanas}</div>

                            <div className="mb-0.5 flex shrink-0 items-center gap-2">
                                {lateral && oculto && derecha && mostrarMenu}
                                {cuenta}
                            </div>
                        </div>
                    </header>
                )}

                <main
                    data-vista={claveDeRuta(pathname)}
                    className={cn(
                        'flex-1 px-4 pt-3 sm:px-6',
                        'pb-20',
                        barra && !ocultarBarra ? 'lg:pb-[3.75rem]' : 'lg:pb-4',
                    )}
                >
                    <CabeceraContexto.Provider value={cabecera}>{children}</CabeceraContexto.Provider>
                </main>
            </div>
        </div>
    );
}

/** Si la pantalla es de celular o tableta (por debajo de lg). */
function useEsMovil() {
    const consulta = '(max-width: 1023px)';
    const [movil, setMovil] = useState(() => window.matchMedia(consulta).matches);

    useEffect(() => {
        const mq = window.matchMedia(consulta);
        const cambio = () => setMovil(mq.matches);
        mq.addEventListener('change', cambio);
        return () => mq.removeEventListener('change', cambio);
    }, []);

    return movil;
}

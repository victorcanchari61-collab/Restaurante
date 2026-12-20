import { useCallback, useContext, useEffect, useLayoutEffect, useMemo, useRef, useState } from 'react';
import { ArrowDown, ArrowUp, ChevronsUpDown, GripVertical, Inbox, Search, X } from 'lucide-react';
import useDebounce from '../../hooks/useDebounce';
import { cn } from './cn';
import Spinner from './Spinner';
import { FiltroTarjetaContexto } from './filtroTarjeta';
import { BotonColumnas, BotonFiltros, BuscadorColumna } from './datatable/Herramientas';
import Paginacion from './datatable/Paginacion';
import { useAltoLlenaPantalla } from './datatable/useAltoLlenaPantalla';
import { anchoEnPx, comoTexto, comparar, valorDeBusqueda, valorDeOrden } from './datatable/utilidades';

/** Ancho de la columna "#". */
const ANCHO_NUMERO = 46;
/** Ancho de la columna de acciones: el declarado, sin bajar de lo que ocupa su título. */
const ANCHO_ACCIONES = 120;
const ANCHO_MINIMO_ACCIONES = 100;
/** Lo mínimo que mide una columna sin ancho propio. */
const MINIMO_COLUMNA = 130;
/** Filas por página hasta medir cuántas entran en el alto de la tabla. */
const FILAS_POR_PAGINA = 20;
/** Aunque la pantalla sea baja, una página no trae menos que esto. */
const MINIMO_FILAS = 5;

/** Las columnas de número que declara una vista: la tabla pone la suya en su lugar. */
const esColumnaId = (col) => col.label === '#' || (col.key === 'id' && col.label === 'ID');

/**
 * Tabla de listado: columnas que se mueven, ensanchan y ocultan, orden y
 * búsqueda por columna, buscador general y paginación. Los listados llenan la
 * pantalla y se pasa de página también con la rueda. En el celular cada fila es
 * una tarjeta.
 */
export default function DataTable({
    columns,
    rows = [],
    keyField = 'id',
    searchable = true,
    searchPlaceholder = 'Buscar...',
    /** false quita el botón de filtros. */
    filterable = true,
    /**
     * Filtros de lista: [{ key, label, opciones: [{ value, label }], coincide(row, valor) }].
     * Las demás columnas se filtran por texto.
     */
    filtros = [],
    /** Filtros de la página (fechas, estado) que van arriba en el panel de filtros. */
    filtrosExtra = null,
    /** Cuántos de esos filtros están puestos, para el contador del botón. */
    filtrosExtraActivos = 0,
    /** Los vuelve a su valor de siempre al tocar Restablecer. */
    onRestablecerFiltrosExtra = null,
    /** Avisa de los filtros aplicados ({ key: valor }), para resúmenes fuera de la tabla. */
    onFiltrosChange = null,
    toggleableColumns = true,
    loading = false,
    emptyMessage = 'No hay registros para mostrar',
    onRowClick = null,
    /** (row) => string — clases extra por fila, p. ej. para marcar la seleccionada. */
    rowClassName = null,
    maxHeight = '60vh',
    /** Alto fijo: la tabla lo mantiene aunque haya pocas filas. */
    height = null,
    /** Columna "#" con el Id del registro. Por defecto, en los listados. */
    numbered,
    /** Pagina en el cliente. Por defecto sí, salvo en tablas de alto fijo. */
    paginated,
    /** Filas por página; sin él, las que entran en el alto de la tabla, sin barra de scroll. */
    pageSize,
}) {
    /** El filtro de la tarjeta elegida al costado de la tabla, si la hay. */
    const tarjeta = useContext(FiltroTarjetaContexto);
    const [search, setSearch] = useState('');
    const busqueda = useDebounce(search, 300);
    const [porColumna, setPorColumna] = useState({});
    const [aplicados, setAplicados] = useState({});
    const [buscando, setBuscando] = useState(null); // { key, ancla }
    const [ocultas, setOcultas] = useState([]);
    const [ordenColumnas, setOrdenColumnas] = useState([]);
    const [orden, setOrden] = useState({ key: null, dir: 'asc' });
    const [anchos, setAnchos] = useState({});
    const [redimensionando, setRedimensionando] = useState(null);
    const [arrastrada, setArrastrada] = useState(null);
    const [destino, setDestino] = useState(null);
    const [page, setPage] = useState(1);
    const [caben, setCaben] = useState(FILAS_POR_PAGINA);

    const paginado = paginated ?? !height;
    const conFiltros = filterable && (searchable || filtros.length > 0 || filtrosExtra !== null);
    const conBarra = searchable || conFiltros || toggleableColumns;
    const numerar = numbered ?? (columns.some(esColumnaId) || (paginado && searchable));
    const columnaAcciones = columns.find((c) => c.type === 'actions');

    // Con la columna "#" propia, la de id que declare la vista sobra.
    const columnasDatos = useMemo(
        () => columns.filter((c) => c.type !== 'actions' && !(numerar && esColumnaId(c))),
        [columns, numerar],
    );

    // Orden elegido arrastrando cabeceras; las columnas nuevas van al final.
    const columnasOrdenadas = useMemo(() => {
        const lugar = (col) => {
            const i = ordenColumnas.indexOf(col.key);
            return i === -1 ? ordenColumnas.length : i;
        };
        return [...columnasDatos].sort((a, b) => lugar(a) - lugar(b));
    }, [columnasDatos, ordenColumnas]);

    const visibles = useMemo(
        () => columnasOrdenadas.filter((c) => !ocultas.includes(c.key)),
        [columnasOrdenadas, ocultas],
    );

    // Los de lista primero; después, por texto, las columnas que no tienen uno propio.
    const campos = [
        ...filtros,
        ...columnasDatos.filter(
            (c) =>
                c.searchable !== false &&
                c.key !== 'id' &&
                !filtros.some((f) => f.key === c.key || f.label === c.label),
        ),
    ];

    const aplicarFiltros = (valores) => {
        setAplicados(valores);
        onFiltrosChange?.(valores);
    };

    // Sin useMemo: los filtros llegan como funciones nuevas en cada render de la vista.
    const pasaFiltros = (fila) =>
        Object.entries(aplicados).every(([key, valor]) => {
            const propio = filtros.find((f) => f.key === key);
            if (propio) return propio.coincide(fila, valor);
            const col = columnasDatos.find((c) => c.key === key);
            return !col || comoTexto(valorDeBusqueda(fila, col)).includes(comoTexto(valor.trim()));
        });

    const buscadas = useMemo(() => {
        let resultado = rows;
        const termino = comoTexto(busqueda.trim());
        if (termino) {
            resultado = resultado.filter((fila) =>
                visibles.some(
                    (col) => col.searchable !== false && comoTexto(valorDeBusqueda(fila, col)).includes(termino),
                ),
            );
        }
        for (const [key, texto] of Object.entries(porColumna)) {
            const col = columnasDatos.find((c) => c.key === key);
            if (!col || !texto.trim()) continue;
            resultado = resultado.filter((fila) =>
                comoTexto(valorDeBusqueda(fila, col)).includes(comoTexto(texto.trim())),
            );
        }
        return resultado;
    }, [rows, busqueda, porColumna, visibles, columnasDatos]);

    const sinTarjeta = Object.keys(aplicados).length ? buscadas.filter(pasaFiltros) : buscadas;
    const filtradas = tarjeta ? sinTarjeta.filter(tarjeta.coincide) : sinTarjeta;

    const ordenadas = useMemo(() => {
        if (!orden.key) return filtradas;
        // La columna "#" ordena por el Id aunque no esté declarada.
        const col = columns.find((c) => c.key === orden.key) ?? { key: orden.key };
        const factor = orden.dir === 'asc' ? 1 : -1;
        return [...filtradas].sort((a, b) => factor * comparar(valorDeOrden(a, col), valorDeOrden(b, col)));
    }, [filtradas, orden, columns]);

    const porPagina = pageSize ?? caben;
    const total = ordenadas.length;
    const totalPaginas = Math.max(1, Math.ceil(total / porPagina));
    const paginaActual = Math.min(page, totalPaginas);
    const desde = paginado ? (paginaActual - 1) * porPagina : 0;
    const filas = paginado ? ordenadas.slice(desde, desde + porPagina) : ordenadas;

    /** El Id del registro; si la fila no lo tiene numérico, su posición. */
    const numeroDe = (fila, i) => (typeof fila[keyField] === 'number' ? fila[keyField] : desde + i + 1);

    const cabeceraRef = useRef(null);
    const cuerpoRef = useRef(null);
    const pieRef = useRef(null);
    /** Al retroceder con la rueda se cae al final de la página anterior. */
    const irAlFondo = useRef(false);
    const ultimoSalto = useRef(0);

    // Al buscar o reordenar se vuelve a la primera página.
    useEffect(() => {
        irAlFondo.current = false;
        setPage(1);
    }, [busqueda, porColumna, aplicados, orden, tarjeta?.etiqueta]);

    useEffect(() => {
        const el = cuerpoRef.current;
        if (el) el.scrollTop = irAlFondo.current ? el.scrollHeight : 0;
    }, [paginaActual]);

    const irAPagina = (n) => {
        irAlFondo.current = false;
        setPage(Math.min(totalPaginas, Math.max(1, n)));
    };

    // Al fondo se avanza y al tope se retrocede; un salto por gesto.
    const alRodar = (e) => {
        if (!paginado || performance.now() - ultimoSalto.current < 500) return;
        const el = e.currentTarget;
        const sinDesborde = el.scrollHeight <= el.clientHeight + 4;
        const alFondo = sinDesborde || el.scrollTop + el.clientHeight >= el.scrollHeight - 4;
        const alTope = sinDesborde || el.scrollTop <= 4;
        const paso = e.deltaY > 0 && alFondo ? 1 : e.deltaY < 0 && alTope ? -1 : 0;
        const siguiente = paginaActual + paso;
        if (!paso || siguiente < 1 || siguiente > totalPaginas) return;
        ultimoSalto.current = performance.now();
        irAlFondo.current = paso === -1;
        setPage(siguiente);
    };

    const alturaFija = paginado && conBarra && !height;
    const { alto, pieBajado } = useAltoLlenaPantalla({
        activo: alturaFija,
        cuerpo: cuerpoRef,
        pie: pieRef,
        filas: filas.length,
        paginas: totalPaginas,
    });

    // La página trae las filas que entran en el alto de la tabla, así no aparece la barra de scroll.
    // No todas miden lo mismo: si una página se desborda se achica, y no vuelve a crecer mientras
    // no cambie el alto o la cantidad de registros (si no, oscilaría entre dos tamaños).
    const tope = useRef({ clave: '', filas: Infinity });
    useLayoutEffect(() => {
        const el = cuerpoRef.current;
        if (pageSize || !alturaFija || !alto || !el) return;
        const altos = [...el.querySelectorAll('tr[data-fila]')].map((f) => f.getBoundingClientRect().height);
        if (altos.length === 0 || altos[0] === 0) return;

        const clave = [alto, total].join('|');
        if (tope.current.clave !== clave) tope.current = { clave, filas: Infinity };

        let libre = el.clientHeight + 1;
        let entran = 0;
        while (entran < altos.length && altos[entran] <= libre) libre -= altos[entran++];

        if (entran < altos.length) tope.current.filas = Math.min(tope.current.filas, entran);
        // La última página viene incompleta: con ella no se sabe cuántas más entrarían.
        else if (altos.length < caben) return;
        else entran += Math.floor(libre / Math.min(...altos));

        const nuevas = Math.max(MINIMO_FILAS, Math.min(entran, tope.current.filas));
        if (nuevas !== caben) setCaben(nuevas);
    });

    // La cabecera va fuera del área con scroll: se le descuenta el ancho de la barra.
    const [anchoBarra, setAnchoBarra] = useState(0);
    const [sombra, setSombra] = useState(false);

    const medirSombra = useCallback((el) => {
        setSombra(el.scrollWidth - el.clientWidth - el.scrollLeft > 1);
    }, []);

    useEffect(() => {
        const el = cuerpoRef.current;
        if (!el) return undefined;
        const medir = () => {
            setAnchoBarra(el.offsetWidth - el.clientWidth);
            medirSombra(el);
        };
        medir();
        const observador = new ResizeObserver(medir);
        observador.observe(el);
        if (el.firstElementChild) observador.observe(el.firstElementChild);
        return () => observador.disconnect();
    }, [medirSombra]);

    const anchoDe = (col) => anchos[col.key] ?? anchoEnPx(col.width);
    const anchoAcciones = columnaAcciones
        ? Math.max(ANCHO_MINIMO_ACCIONES, anchoEnPx(columnaAcciones.width) ?? ANCHO_ACCIONES)
        : 0;
    const reservado = anchoAcciones + (numerar ? ANCHO_NUMERO : 0);
    const fijo = visibles.reduce((suma, col) => suma + (anchoDe(col) ?? 0), 0);
    const sueltas = visibles.filter((col) => anchoDe(col) === null).length;
    const anchoMinimo = visibles.reduce((suma, col) => suma + (anchoDe(col) ?? MINIMO_COLUMNA), reservado);
    const automatico = `calc((100% - ${fijo + reservado}px) / ${Math.max(1, sueltas)})`;

    const colgroup = (
        <colgroup>
            {numerar && <col style={{ width: ANCHO_NUMERO }} />}
            {visibles.map((col) => (
                <col key={col.key} style={{ width: anchoDe(col) ?? automatico }} />
            ))}
            {columnaAcciones && <col style={{ width: anchoAcciones }} />}
        </colgroup>
    );

    const alternarOrden = (key) =>
        setOrden((previo) => {
            if (previo.key !== key) return { key, dir: 'asc' };
            return previo.dir === 'asc' ? { key, dir: 'desc' } : { key: null, dir: 'asc' };
        });

    const soltar = (key) => {
        if (arrastrada && arrastrada !== key) {
            const claves = columnasOrdenadas.map((c) => c.key).filter((k) => k !== arrastrada);
            claves.splice(claves.indexOf(key), 0, arrastrada);
            setOrdenColumnas(claves);
        }
        setArrastrada(null);
        setDestino(null);
    };

    const empezarRedimension = (e, key) => {
        e.preventDefault();
        e.stopPropagation();
        const th = e.currentTarget.closest('th');
        const x0 = e.clientX;
        const ancho0 = th.getBoundingClientRect().width;
        setRedimensionando(key);
        document.body.style.userSelect = 'none';
        document.body.style.cursor = 'col-resize';

        const mover = (ev) => setAnchos((previo) => ({ ...previo, [key]: Math.max(70, ancho0 + ev.clientX - x0) }));
        const fin = () => {
            setRedimensionando(null);
            document.body.style.userSelect = '';
            document.body.style.cursor = '';
            document.removeEventListener('mousemove', mover);
            document.removeEventListener('mouseup', fin);
        };
        document.addEventListener('mousemove', mover);
        document.addEventListener('mouseup', fin);
    };

    const cerrarBuscador = useCallback(() => setBuscando(null), []);
    /** Tocar un botón o un desplegable de la fila no cuenta como tocar la fila. */
    const alTocarFila = (e, fila) => {
        if (e.target.closest('button, a, input, select, textarea, label')) return;
        onRowClick(fila);
    };
    const columnaBuscada = buscando && columnasDatos.find((c) => c.key === buscando.key);
    const chips = Object.entries(porColumna).filter(([, texto]) => texto.trim());

    const pintar = (fila, col) => (col.render ? col.render(fila) : fila[col.key]);
    const pintarAcciones = (fila) =>
        columnaAcciones.render ? columnaAcciones.render(fila) : columnaAcciones.actions?.(fila);

    const vacio = (
        <>
            <Inbox size={30} className="mx-auto mb-2 text-slate-300" />
            <p className="text-sm font-medium text-slate-500">{emptyMessage}</p>
            {rows.length > 0 && (
                <p className="mt-1 text-xs text-slate-400">Prueba con otra búsqueda o quita los filtros.</p>
            )}
        </>
    );

    return (
        <div>
            {conBarra && (
                <div className="mb-2 flex flex-wrap items-center justify-end gap-2">
                    {(tarjeta || chips.length > 0 || Object.keys(aplicados).length > 0) && (
                        <div className="order-last flex w-full min-w-0 flex-wrap items-center gap-1.5 sm:order-none sm:w-auto sm:flex-1">
                            {tarjeta && (
                                <span className="inline-flex items-center gap-1.5 rounded-full border border-primary-600/30 bg-primary-600/10 py-1 pl-2.5 pr-1.5 text-[11px] text-primary-700">
                                    <b>{tarjeta.etiqueta}</b>
                                    {tarjeta.aviso && <span className="opacity-70">{tarjeta.aviso}</span>}
                                    <button
                                        type="button"
                                        onClick={tarjeta.quitar}
                                        aria-label="Quitar filtro"
                                        className="cursor-pointer rounded-full p-0.5 hover:bg-primary-600/20"
                                    >
                                        <X size={11} />
                                    </button>
                                </span>
                            )}

                            {Object.entries(aplicados).map(([key, valor]) => {
                                const campo = campos.find((c) => c.key === key);
                                return (
                                    <span
                                        key={`filtro-${key}`}
                                        className="inline-flex items-center gap-1.5 rounded-full border border-primary-600/30 bg-primary-600/10 py-1 pl-2.5 pr-1.5 text-[11px] text-primary-700"
                                    >
                                        <span className="font-medium">{campo?.label}</span>
                                        <span className="opacity-70">
                                            {campo?.opciones ? 'es igual a' : 'contiene'}
                                        </span>
                                        <b>{campo?.opciones?.find((o) => o.value === valor)?.label ?? valor}</b>
                                        <button
                                            type="button"
                                            onClick={() => {
                                                const resto = { ...aplicados };
                                                delete resto[key];
                                                aplicarFiltros(resto);
                                            }}
                                            aria-label="Quitar filtro"
                                            className="cursor-pointer rounded-full p-0.5 hover:bg-primary-600/20"
                                        >
                                            <X size={11} />
                                        </button>
                                    </span>
                                );
                            })}

                            {chips.map(([key, texto]) => (
                                <span
                                    key={key}
                                    className="inline-flex items-center gap-1.5 rounded-full border border-slate-200 bg-white py-1 pl-2.5 pr-1.5 text-[11px] text-slate-600"
                                >
                                    <Search size={10} />
                                    <span className="font-medium">
                                        {columnasDatos.find((c) => c.key === key)?.label}
                                    </span>
                                    <span>{texto}</span>
                                    <button
                                        type="button"
                                        onClick={() => setPorColumna((previo) => ({ ...previo, [key]: '' }))}
                                        aria-label="Quitar búsqueda de columna"
                                        className="cursor-pointer rounded-full p-0.5 hover:bg-slate-100"
                                    >
                                        <X size={11} />
                                    </button>
                                </span>
                            ))}

                            <button
                                type="button"
                                onClick={() => {
                                    aplicarFiltros({});
                                    setPorColumna({});
                                    tarjeta?.quitar();
                                }}
                                className="ml-1 cursor-pointer text-[11px] font-medium text-slate-500 hover:text-slate-800"
                            >
                                Limpiar todo
                            </button>
                        </div>
                    )}

                    {searchable && (
                        <div className="relative min-w-0 flex-1 sm:max-w-xs sm:flex-none sm:basis-80">
                            <Search
                                size={15}
                                className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-primary-600"
                            />
                            <input
                                value={search}
                                onChange={(e) => setSearch(e.target.value)}
                                placeholder={searchPlaceholder}
                                aria-label={searchPlaceholder}
                                className="w-full rounded-lg border border-primary-600/55 bg-white py-2 pl-9 pr-8 text-sm text-slate-900 outline-none placeholder:text-slate-400 focus:border-primary-600"
                            />
                            {search && (
                                <button
                                    type="button"
                                    onClick={() => setSearch('')}
                                    aria-label="Limpiar búsqueda"
                                    className="absolute right-2.5 top-1/2 -translate-y-1/2 cursor-pointer text-slate-400 hover:text-slate-700"
                                >
                                    <X size={14} />
                                </button>
                            )}
                        </div>
                    )}

                    {(conFiltros || toggleableColumns) && (
                        <div className="flex items-center gap-2">
                            {conFiltros && (
                                <BotonFiltros
                                    campos={campos}
                                    aplicados={aplicados}
                                    onAplicar={aplicarFiltros}
                                    extra={filtrosExtra}
                                    extraActivos={filtrosExtraActivos}
                                    onRestablecerExtra={onRestablecerFiltrosExtra}
                                />
                            )}
                            {toggleableColumns && (
                                <BotonColumnas
                                    columnas={columnasOrdenadas}
                                    ocultas={ocultas}
                                    onAlternar={(key) =>
                                        setOcultas((previo) =>
                                            previo.includes(key) ? previo.filter((k) => k !== key) : [...previo, key],
                                        )
                                    }
                                    onTodas={() => setOcultas([])}
                                />
                            )}
                        </div>
                    )}
                </div>
            )}

            {/* Escritorio */}
            <div className="hidden overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-slate-200 md:block">
                <div className="relative">
                    <div ref={cabeceraRef} className="sys-gradient overflow-hidden">
                        <table
                            className="table-fixed border-collapse text-sm"
                            style={{ width: `calc(100% - ${anchoBarra}px)`, minWidth: anchoMinimo }}
                        >
                            {colgroup}
                            <thead>
                                <tr className="text-white">
                                    {numerar && (
                                        <th scope="col" className="px-2 py-1">
                                            <button
                                                type="button"
                                                onClick={() => alternarOrden(keyField)}
                                                aria-label="Ordenar por número"
                                                className="w-full cursor-pointer text-center text-[11px] font-semibold tracking-wider"
                                            >
                                                #
                                            </button>
                                        </th>
                                    )}
                                    {visibles.map((col) => {
                                        const ordenada = orden.key === col.key;
                                        return (
                                            <th
                                                key={col.key}
                                                scope="col"
                                                draggable={redimensionando === null}
                                                onDragStart={() => setArrastrada(col.key)}
                                                onDragEnd={() => {
                                                    setArrastrada(null);
                                                    setDestino(null);
                                                }}
                                                onDragOver={(e) => {
                                                    e.preventDefault();
                                                    setDestino(col.key);
                                                }}
                                                onDrop={() => soltar(col.key)}
                                                className={cn(
                                                    'group relative overflow-hidden px-3 py-1',
                                                    arrastrada === col.key && 'opacity-40',
                                                    arrastrada && destino === col.key && 'bg-white/15',
                                                    col.headerClassName,
                                                )}
                                            >
                                                {/* Los controles aparecen al pasar el mouse; los que están en uso, siempre. */}
                                                <div
                                                    className={cn(
                                                        'flex min-w-0 items-center gap-1',
                                                        col.align === 'right' && 'justify-end',
                                                    )}
                                                >
                                                    <GripVertical
                                                        size={13}
                                                        aria-hidden="true"
                                                        className="hidden shrink-0 cursor-grab opacity-40 group-hover:inline-block"
                                                    />
                                                    <span className="min-w-0 truncate text-[11px] font-semibold uppercase tracking-wider">
                                                        {col.label}
                                                    </span>
                                                    {col.sortable !== false && (
                                                        <button
                                                            type="button"
                                                            onClick={() => alternarOrden(col.key)}
                                                            aria-label={`Ordenar por ${col.label}`}
                                                            className={cn(
                                                                'shrink-0 cursor-pointer rounded p-0.5 hover:opacity-100',
                                                                ordenada
                                                                    ? 'opacity-100'
                                                                    : 'hidden opacity-50 group-hover:block',
                                                            )}
                                                        >
                                                            {!ordenada ? (
                                                                <ChevronsUpDown size={13} />
                                                            ) : orden.dir === 'asc' ? (
                                                                <ArrowUp size={13} />
                                                            ) : (
                                                                <ArrowDown size={13} />
                                                            )}
                                                        </button>
                                                    )}
                                                    {col.searchable !== false && (
                                                        <button
                                                            type="button"
                                                            onClick={(e) =>
                                                                setBuscando({
                                                                    key: col.key,
                                                                    ancla: e.currentTarget.closest('th'),
                                                                })
                                                            }
                                                            aria-label={`Buscar en ${col.label}`}
                                                            className={cn(
                                                                'shrink-0 cursor-pointer rounded p-0.5 hover:opacity-100',
                                                                porColumna[col.key]?.trim()
                                                                    ? 'opacity-100'
                                                                    : 'hidden opacity-50 group-hover:block',
                                                            )}
                                                        >
                                                            <Search size={13} />
                                                        </button>
                                                    )}
                                                </div>

                                                {/* Tirador para ensanchar; doble clic vuelve al ancho original. */}
                                                <span
                                                    role="separator"
                                                    aria-orientation="vertical"
                                                    aria-label={`Redimensionar ${col.label}`}
                                                    onMouseDown={(e) => empezarRedimension(e, col.key)}
                                                    onDoubleClick={() =>
                                                        setAnchos((previo) => {
                                                            const siguiente = { ...previo };
                                                            delete siguiente[col.key];
                                                            return siguiente;
                                                        })
                                                    }
                                                    onDragStart={(e) => e.preventDefault()}
                                                    className="absolute right-0 top-0 z-10 flex h-full w-2 cursor-col-resize items-center justify-center after:h-1/2 after:w-0.5 after:rounded-full after:bg-white after:opacity-40 hover:after:opacity-100"
                                                />
                                            </th>
                                        );
                                    })}
                                    {columnaAcciones && (
                                        <th
                                            scope="col"
                                            style={{ right: anchoBarra }}
                                            className={cn(
                                                'sticky z-20 whitespace-nowrap bg-(--grad-end) px-3 py-1 text-center text-[11px] font-semibold uppercase tracking-wider',
                                                sombra && 'shadow-[-6px_0_8px_-4px_rgba(0,0,0,0.35)]',
                                            )}
                                        >
                                            Acciones
                                        </th>
                                    )}
                                </tr>
                            </thead>
                        </table>
                    </div>
                    {/* Tapa el hueco de la barra vertical para que no asome la columna de atrás. */}
                    {anchoBarra > 0 && (
                        <div
                            aria-hidden="true"
                            className="pointer-events-none absolute inset-y-0 right-0 z-30 bg-(--grad-end)"
                            style={{ width: anchoBarra }}
                        />
                    )}
                </div>

                <div
                    ref={cuerpoRef}
                    onScroll={(e) => {
                        if (cabeceraRef.current) cabeceraRef.current.scrollLeft = e.currentTarget.scrollLeft;
                        medirSombra(e.currentTarget);
                    }}
                    onWheel={alRodar}
                    className={cn('overflow-auto', alturaFija && 'min-h-[140px]')}
                    style={
                        alturaFija
                            ? { height: alto ?? undefined, maxHeight: alto === null ? '55vh' : undefined }
                            : { height: height ?? undefined, maxHeight: paginado ? undefined : (height ?? maxHeight) }
                    }
                >
                    <table
                        className={cn(
                            'w-full table-fixed border-collapse text-[13px]',
                            // Sin filas, el aviso queda en el medio del espacio.
                            (loading || filas.length === 0) && (alturaFija || height) && 'h-full',
                        )}
                        style={{ minWidth: anchoMinimo }}
                    >
                        {colgroup}
                        <tbody>
                            {loading || filas.length === 0 ? (
                                <tr>
                                    <td
                                        colSpan={Math.max(
                                            1,
                                            visibles.length + (numerar ? 1 : 0) + (columnaAcciones ? 1 : 0),
                                        )}
                                        className="px-4 py-12 text-center"
                                    >
                                        {loading ? (
                                            <div className="flex justify-center">
                                                <Spinner size="lg" className="text-primary-600" />
                                            </div>
                                        ) : (
                                            vacio
                                        )}
                                    </td>
                                </tr>
                            ) : (
                                filas.map((fila, i) => (
                                    <tr
                                        key={fila[keyField] ?? i}
                                        data-fila
                                        onClick={onRowClick ? (e) => alTocarFila(e, fila) : undefined}
                                        className={cn(
                                            'group/fila border-b border-slate-100 transition-colors last:border-b-0',
                                            // Fondo opaco: la celda fija de acciones lo hereda.
                                            rowClassName?.(fila) || 'bg-white hover:bg-primary-50',
                                            onRowClick && 'cursor-pointer',
                                        )}
                                    >
                                        {numerar && (
                                            <td className="px-2 py-0.5 text-center text-xs font-semibold tabular-nums text-primary-700">
                                                {numeroDe(fila, i)}
                                            </td>
                                        )}
                                        {visibles.map((col) => (
                                            <td
                                                key={col.key}
                                                className={cn(
                                                    'truncate px-3 py-0.5 text-slate-700',
                                                    col.align === 'right' && 'text-right tabular-nums',
                                                )}
                                            >
                                                {pintar(fila, col)}
                                            </td>
                                        ))}
                                        {columnaAcciones && (
                                            <td
                                                className={cn(
                                                    'sticky right-0 z-10 whitespace-nowrap bg-inherit px-3 py-0.5',
                                                    sombra && 'shadow-[-6px_0_8px_-4px_rgba(0,0,0,0.12)]',
                                                )}
                                            >
                                                <div
                                                    className="flex items-center justify-center gap-1.5"
                                                    onClick={(e) => e.stopPropagation()}
                                                >
                                                    {pintarAcciones(fila)}
                                                </div>
                                            </td>
                                        )}
                                    </tr>
                                ))
                            )}
                        </tbody>
                    </table>
                </div>
            </div>

            {/* Celular: cada fila es una tarjeta y crece con la página. */}
            <div className="space-y-2 md:hidden">
                {loading ? (
                    <div className="flex justify-center py-12">
                        <Spinner size="lg" className="text-primary-600" />
                    </div>
                ) : filas.length === 0 ? (
                    <div className="rounded-xl bg-white px-4 py-10 text-center ring-1 ring-slate-200">{vacio}</div>
                ) : (
                    filas.map((fila, i) => {
                        const titulo = visibles.find((c) => c.mobileTitle) ?? visibles[0];
                        const resto = visibles.filter((c) => c !== titulo);
                        return (
                            <div
                                key={fila[keyField] ?? i}
                                onClick={onRowClick ? (e) => alTocarFila(e, fila) : undefined}
                                className={cn(
                                    'relative overflow-hidden rounded-xl p-3 shadow-sm ring-1 ring-slate-200',
                                    rowClassName?.(fila) || 'bg-white',
                                    onRowClick && 'cursor-pointer',
                                )}
                            >
                                {numerar && (
                                    <span className="absolute left-0 top-0 grid h-6 min-w-6 place-items-center rounded-br-lg bg-primary-600 px-1.5 text-[11px] font-bold tabular-nums text-white">
                                        {numeroDe(fila, i)}
                                    </span>
                                )}
                                {titulo && (
                                    <div
                                        className={cn(
                                            'mb-2.5 min-w-0 text-sm font-semibold text-slate-900',
                                            numerar && 'pl-6',
                                        )}
                                    >
                                        {pintar(fila, titulo)}
                                    </div>
                                )}
                                {columnaAcciones && (
                                    <div
                                        className="mb-2.5 flex flex-wrap items-center gap-1.5"
                                        onClick={(e) => e.stopPropagation()}
                                    >
                                        {pintarAcciones(fila)}
                                    </div>
                                )}
                                <dl className="space-y-1.5">
                                    {resto.map((col) => {
                                        const valor = pintar(fila, col);
                                        return (
                                            <div key={col.key} className="flex items-center justify-between gap-3">
                                                <dt className="shrink-0 text-xs text-slate-500">{col.label}</dt>
                                                <dd className="min-w-0 truncate text-right text-xs text-slate-800">
                                                    {valor === null || valor === undefined || valor === '' ? (
                                                        <span className="text-slate-300">—</span>
                                                    ) : (
                                                        valor
                                                    )}
                                                </dd>
                                            </div>
                                        );
                                    })}
                                </dl>
                            </div>
                        );
                    })
                )}
            </div>

            {columnaBuscada && (
                <BuscadorColumna
                    columna={columnaBuscada}
                    ancla={buscando.ancla}
                    valor={porColumna[columnaBuscada.key] ?? ''}
                    onCambiar={(texto) => setPorColumna((previo) => ({ ...previo, [columnaBuscada.key]: texto }))}
                    onCerrar={cerrarBuscador}
                />
            )}

            {/* Solo los botones de página, y solo si hay más de una. */}
            {paginado && !loading && totalPaginas > 1 && (
                <div
                    ref={pieRef}
                    className="mt-3 flex justify-center md:justify-end"
                    style={pieBajado > 0 ? { marginBottom: -pieBajado } : undefined}
                >
                    <Paginacion pagina={paginaActual} total={totalPaginas} onIr={irAPagina} />
                </div>
            )}
        </div>
    );
}

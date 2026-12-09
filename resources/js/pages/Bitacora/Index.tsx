import { Head, router } from '@inertiajs/react';
import { Ban, Eye, ScrollText, ShieldAlert, ShieldCheck, Trash2 } from 'lucide-react';
import { useState, type ChangeEvent, type ReactNode } from 'react';
import PageHeader from '@/components/PageHeader';
import { Badge, ConResumen, DataTable, Input, Modal, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import AppLayout from '@/layouts/AppLayout';

interface Registro {
    id: number;
    modulo: string;
    accion: string;
    ruta: string | null;
    metodo: string;
    uri: string;
    path: string;
    parametros: Record<string, string> | null;
    entrada: Record<string, unknown> | null;
    canal: 'web' | 'api';
    ip: string | null;
    agente: string | null;
    estado: number;
    created_at: string;
    user?: { id: number; name: string } | null;
    sucursal?: { id: number; nombre: string } | null;
}

interface Filtros {
    desde: string;
    hasta: string;
    usuario_id: number;
    sucursal_id: number;
    modulo: string;
    accion: string;
}

interface Props {
    registros: Registro[];
    filtros: Filtros;
    usuarios: { id: number; nombre: string }[];
    sucursales: { id: number; nombre: string }[];
    modulos: string[];
    acciones: string[];
    limite: number;
}

const ROJAS = ['anular', 'eliminar', 'dar de baja'];
const AMBAR = ['editar', 'cambiar estado'];

const tonoDe = (accion: string) =>
    ROJAS.includes(accion) ? 'red' : AMBAR.includes(accion) ? 'amber' : accion === 'crear' ? 'green' : 'blue';
const mayuscula = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
const nombreModulo = (m: string) => mayuscula(m.replaceAll('-', ' '));
const fechaHora = (s: string) =>
    new Date(s).toLocaleString('es-PE', {
        day: '2-digit',
        month: '2-digit',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
        second: '2-digit',
    });
const hoy = () => new Date().toLocaleDateString('en-CA', { timeZone: 'America/Lima' });
const haceUnaSemana = () => {
    const d = new Date(`${hoy()}T12:00:00`);
    d.setDate(d.getDate() - 6);
    return d.toLocaleDateString('en-CA');
};

function AccionBadge({ r }: { r: Registro }) {
    return (
        <span className="inline-flex items-center gap-1 whitespace-nowrap">
            <Badge variant={tonoDe(r.accion)}>{mayuscula(r.accion)}</Badge>
            {r.estado === 403 && <Badge variant="gray">Denegado</Badge>}
        </span>
    );
}

function Dato({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div>
            <dt className="text-xs text-warm-500">{label}</dt>
            <dd className="text-sm break-words text-warm-900">{children || '—'}</dd>
        </div>
    );
}

export default function BitacoraIndex({ registros, filtros, usuarios, sucursales, modulos, acciones, limite }: Props) {
    const [f, setF] = useState(filtros);
    const [viendo, setViendo] = useState<Registro | null>(null);

    const filtrosPuestos =
        (f.desde !== haceUnaSemana() || f.hasta !== hoy() ? 1 : 0) +
        (f.usuario_id ? 1 : 0) +
        (f.sucursal_id && sucursales.length > 1 ? 1 : 0) +
        (f.modulo ? 1 : 0) +
        (f.accion ? 1 : 0);

    function buscar(cambios: Partial<Filtros>) {
        const siguientes = { ...f, ...cambios };
        setF(siguientes);
        const query = Object.fromEntries(Object.entries(siguientes).filter(([, v]) => v !== '' && v !== 0));
        router.get('/bitacora', query, { preserveState: true, preserveScroll: true });
    }

    const total = registros.length;
    const tarjeta = (label: string, icono: unknown, tono: string, filtro: (r: Registro) => boolean) => {
        const n = registros.filter(filtro).length;
        return { label, valor: n, icono, tono, filtro, parte: total ? n / total : 0 };
    };
    const cifras = {
        tarjetas: [
            { label: 'Registros', valor: total, icono: ScrollText, tono: 'modulo', todas: true },
            tarjeta('Anulaciones', Ban, 'rojo', (r) => r.accion === 'anular'),
            tarjeta('Eliminaciones', Trash2, 'rojo', (r) => r.accion === 'eliminar'),
            tarjeta('Sin permiso', ShieldAlert, 'ambar', (r) => r.estado === 403),
        ],
    };

    const columnas = [
        {
            key: 'created_at',
            label: 'Fecha y hora',
            render: (r: Registro) => (
                <span className="inline-flex items-center gap-2 whitespace-nowrap text-warm-900">
                    <ShieldCheck className="h-4 w-4 shrink-0 text-primary-600" />
                    {fechaHora(r.created_at)}
                </span>
            ),
        },
        {
            key: 'user',
            label: 'Usuario',
            getSearchValue: (r: Registro) => r.user?.name ?? '',
            render: (r: Registro) => <span className="whitespace-nowrap">{r.user?.name ?? '—'}</span>,
        },
        {
            key: 'sucursal',
            label: 'Sucursal',
            getSearchValue: (r: Registro) => r.sucursal?.nombre ?? '',
            render: (r: Registro) => <span className="whitespace-nowrap">{r.sucursal?.nombre ?? '—'}</span>,
        },
        {
            key: 'modulo',
            label: 'Módulo',
            getSearchValue: (r: Registro) => nombreModulo(r.modulo),
            render: (r: Registro) => <span className="whitespace-nowrap">{nombreModulo(r.modulo)}</span>,
        },
        {
            key: 'accion',
            label: 'Acción',
            getSearchValue: (r: Registro) => r.accion + (r.estado === 403 ? ' denegado' : ''),
            render: (r: Registro) => <AccionBadge r={r} />,
        },
        {
            key: 'path',
            label: 'Recurso',
            render: (r: Registro) => <span className="font-mono text-xs whitespace-nowrap">{r.path}</span>,
        },
        {
            key: 'canal',
            label: 'Canal',
            getSearchValue: (r: Registro) => (r.canal === 'api' ? 'App' : 'Web'),
            render: (r: Registro) => (r.canal === 'api' ? 'App' : 'Web'),
        },
        {
            key: 'ip',
            label: 'IP',
            render: (r: Registro) => <span className="font-mono text-xs whitespace-nowrap">{r.ip ?? '—'}</span>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (r: Registro) => (
                <button
                    aria-label="Ver detalle"
                    title="Ver detalle"
                    onClick={() => setViendo(r)}
                    className={claseAccion('ver')}
                >
                    <Eye className="h-4 w-4" />
                </button>
            ),
        },
    ];

    return (
        <AppLayout title="Bitácora">
            <Head title="Bitácora" />
            <PageHeader
                title="Bitácora"
                actions={total >= limite && <Badge variant="amber">Últimos {limite} del periodo</Badge>}
            />

            <ConResumen cifras={cifras}>
                <DataTable
                    columns={columnas}
                    rows={registros}
                    searchPlaceholder="Buscar por usuario, módulo, acción o sucursal..."
                    filtrosExtraActivos={filtrosPuestos}
                    onRestablecerFiltrosExtra={() =>
                        buscar({
                            desde: haceUnaSemana(),
                            hasta: hoy(),
                            usuario_id: 0,
                            sucursal_id: 0,
                            modulo: '',
                            accion: '',
                        })
                    }
                    filtrosExtra={
                        <>
                            <div className="grid grid-cols-2 gap-2">
                                <Input
                                    label="Desde"
                                    type="date"
                                    value={f.desde}
                                    max={f.hasta}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ desde: e.target.value })}
                                />
                                <Input
                                    label="Hasta"
                                    type="date"
                                    value={f.hasta}
                                    min={f.desde}
                                    onChange={(e: ChangeEvent<HTMLInputElement>) => buscar({ hasta: e.target.value })}
                                />
                            </div>
                            <Select
                                label="Usuario"
                                value={f.usuario_id}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                    buscar({ usuario_id: Number(e.target.value) })
                                }
                                options={[
                                    { value: 0, label: 'Todos' },
                                    ...usuarios.map((u) => ({ value: u.id, label: u.nombre })),
                                ]}
                            />
                            {sucursales.length > 1 && (
                                <Select
                                    label="Sucursal"
                                    value={f.sucursal_id}
                                    onChange={(e: ChangeEvent<HTMLSelectElement>) =>
                                        buscar({ sucursal_id: Number(e.target.value) })
                                    }
                                    options={[
                                        { value: 0, label: 'Todas' },
                                        ...sucursales.map((s) => ({ value: s.id, label: s.nombre })),
                                    ]}
                                />
                            )}
                            <Select
                                label="Módulo"
                                value={f.modulo}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ modulo: e.target.value })}
                                options={[
                                    { value: '', label: 'Todos' },
                                    ...modulos.map((m) => ({ value: m, label: nombreModulo(m) })),
                                ]}
                            />
                            <Select
                                label="Acción"
                                value={f.accion}
                                onChange={(e: ChangeEvent<HTMLSelectElement>) => buscar({ accion: e.target.value })}
                                options={[
                                    { value: '', label: 'Todas' },
                                    ...acciones.map((a) => ({ value: a, label: mayuscula(a) })),
                                ]}
                            />
                        </>
                    }
                />
            </ConResumen>

            <Modal open={viendo !== null} onClose={() => setViendo(null)} title="Detalle del registro" size="2xl">
                {viendo && (
                    <div className="space-y-4">
                        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-3">
                            <Dato label="Fecha y hora">{fechaHora(viendo.created_at)}</Dato>
                            <Dato label="Usuario">{viendo.user?.name}</Dato>
                            <Dato label="Sucursal">{viendo.sucursal?.nombre}</Dato>
                            <Dato label="Módulo">{nombreModulo(viendo.modulo)}</Dato>
                            <Dato label="Acción">
                                <AccionBadge r={viendo} />
                            </Dato>
                            <Dato label="Canal">{viendo.canal === 'api' ? 'App' : 'Web'}</Dato>
                            <Dato label="Recurso">
                                <span className="font-mono text-xs">
                                    {viendo.metodo} {viendo.path}
                                </span>
                            </Dato>
                            <Dato label="Ruta">
                                <span className="font-mono text-xs">{viendo.ruta}</span>
                            </Dato>
                            <Dato label="IP">{viendo.ip}</Dato>
                        </dl>
                        <Dato label="Navegador">
                            <span className="text-xs">{viendo.agente}</span>
                        </Dato>
                        {viendo.parametros && (
                            <Dato label="Identificadores">
                                <span className="font-mono text-xs">
                                    {Object.entries(viendo.parametros)
                                        .map(([k, v]) => `${k} #${v}`)
                                        .join(' · ')}
                                </span>
                            </Dato>
                        )}
                        <div>
                            <p className="mb-1 text-xs text-warm-500">Datos enviados</p>
                            <pre className="max-h-80 overflow-auto rounded-lg bg-warm-50 p-3 font-mono text-xs text-warm-800">
                                {viendo.entrada ? JSON.stringify(viendo.entrada, null, 2) : 'Sin datos'}
                            </pre>
                        </div>
                    </div>
                )}
            </Modal>
        </AppLayout>
    );
}

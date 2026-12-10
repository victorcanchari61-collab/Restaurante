import { Head, router, useForm } from '@inertiajs/react';
import {
    ArrowDownLeft,
    ArrowLeftRight,
    ArrowUpRight,
    Ban,
    Edit,
    Landmark,
    PiggyBank,
    Plus,
    Smartphone,
    Trash2,
    Vault,
    Wallet,
} from 'lucide-react';
import { useState, type ChangeEvent, type FormEvent } from 'react';
import PageHeader, { CreateButton } from '@/components/PageHeader';
import { Badge, Button, ConResumen, DataTable, Input, Modal, SearchSelect, Select } from '@/components/ui';
import { claseAccion } from '@/components/ui/acciones';
import { cn } from '@/components/ui/cn';
import AppLayout from '@/layouts/AppLayout';
import { soles } from '@/lib/compras';
import { usePermisos } from '@/lib/permisos';

interface Cuenta {
    id: number;
    nombre: string;
    tipo: string;
    banco: string | null;
    numero: string | null;
    cci: string | null;
    titular: string | null;
    saldo_inicial: string;
    activo: boolean;
    saldo: string;
}

interface Movimiento {
    id: number;
    cuenta_id: number;
    tipo: 'ingreso' | 'egreso';
    origen: string;
    monto: string;
    fecha: string;
    concepto: string;
    operacion: string | null;
    estado: 'vigente' | 'anulado';
    user?: { name: string } | null;
}

interface Medio {
    id: number;
    sucursal_id: number;
    metodo: string;
    nombre: string;
    cuenta_id: number;
    activo: boolean;
    cuenta?: { nombre: string };
}

interface Props {
    cuentas: Cuenta[];
    movimientos: Movimiento[];
    sucursales: { id: number; nombre: string }[];
    medios: Medio[];
    metodos: string[];
    tipos: string[];
    hoy: string;
}

const TIPOS: Record<string, string> = { banco: 'Banco', otro: 'Otro', boveda: 'Bóveda' };
const METODOS: Record<string, string> = {
    yape: 'Yape',
    plin: 'Plin',
    tarjeta: 'Tarjeta (POS)',
    transferencia: 'Transferencia',
};
const ORIGENES: Record<string, string> = {
    manual: 'Manual',
    transferencia: 'Transferencia',
    deposito: 'Depósito de caja',
    venta: 'Venta',
    nota: 'Nota de crédito/débito',
    compra: 'Pago de compra',
    gasto: 'Gasto',
    detraccion: 'Detracción',
    cierre: 'Cierre de caja',
    apertura: 'Apertura de caja',
};
const COLORES = ['#2a78d6', '#eb6834', '#1baf7a', '#eda100', '#7c3aed', '#94a3b8'];
const corta = (s: string) => `${s.slice(8, 10)}/${s.slice(5, 7)}/${s.slice(0, 4)}`;
type Ventana = 'cuenta' | 'movimiento' | 'transferencia' | 'deposito' | 'medios' | 'medio' | null;

export default function BancosIndex({ cuentas, movimientos, sucursales, medios, metodos, tipos, hoy }: Props) {
    const puede = usePermisos();
    const [elegida, setElegida] = useState(0);
    const [ventana, setVentana] = useState<Ventana>(null);
    const [editando, setEditando] = useState<Cuenta | null>(null);
    const [anulando, setAnulando] = useState<Movimiento | null>(null);
    const [eliminando, setEliminando] = useState<Cuenta | null>(null);
    const [errorEliminar, setErrorEliminar] = useState<string | null>(null);
    const [medioEditando, setMedioEditando] = useState<Medio | null>(null);
    const activas = cuentas.filter((c) => c.activo);
    const primera = elegida || activas[0]?.id || '';

    const vacia = {
        nombre: '',
        tipo: 'banco',
        banco: '',
        numero: '',
        cci: '',
        titular: '',
        saldo_inicial: '0',
        activo: true,
    };
    const cuenta = useForm(vacia);
    const mov = useForm({
        cuenta_id: primera as number | '',
        tipo: 'ingreso',
        monto: '',
        fecha: hoy,
        concepto: '',
        operacion: '',
    });
    const trans = useForm({
        origen_id: primera as number | '',
        destino_id: '' as number | '',
        monto: '',
        fecha: hoy,
        concepto: '',
        operacion: '',
    });
    const dep = useForm({
        cuenta_id: primera as number | '',
        sucursal_id: sucursales[0]?.id ?? '',
        monto: '',
        concepto: '',
        operacion: '',
    });
    const medio = useForm({
        sucursal_id: sucursales[0]?.id ?? 0,
        metodo: metodos[0] ?? 'yape',
        nombre: '',
        cuenta_id: primera as number | '',
        activo: true,
    });
    const opciones = { preserveScroll: true, onSuccess: () => setVentana(null) };

    function abrirCuenta(c: Cuenta | null) {
        setEditando(c);
        cuenta.clearErrors();
        cuenta.setData(
            c
                ? {
                      nombre: c.nombre,
                      tipo: c.tipo,
                      banco: c.banco ?? '',
                      numero: c.numero ?? '',
                      cci: c.cci ?? '',
                      titular: c.titular ?? '',
                      saldo_inicial: c.saldo_inicial,
                      activo: c.activo,
                  }
                : vacia,
        );
        setVentana('cuenta');
    }

    function nombreNuevo(sucursalId: number, metodo: string) {
        const hay = medios.filter((x) => x.sucursal_id === sucursalId && x.metodo === metodo).length;
        const base = METODOS[metodo] ?? metodo;
        return hay ? `${base} ${hay + 1}` : base;
    }

    function abrirMedio(m: Medio | null, sucursalId: number, metodo: string) {
        setMedioEditando(m);
        medio.clearErrors();
        medio.setData({
            sucursal_id: m?.sucursal_id ?? sucursalId,
            metodo: m?.metodo ?? metodo,
            nombre: m?.nombre ?? nombreNuevo(sucursalId, metodo),
            cuenta_id: m?.cuenta_id ?? primera,
            activo: m?.activo ?? true,
        });
        setVentana('medio');
    }

    function guardarMedio(e: FormEvent) {
        e.preventDefault();
        const volver = { preserveScroll: true, onSuccess: () => setVentana('medios') };
        if (medioEditando) medio.put(`/medios-cobro/${medioEditando.id}`, volver);
        else medio.post('/medios-cobro', volver);
    }

    function abrir(v: Ventana) {
        mov.setData((d) => ({ ...d, cuenta_id: primera, monto: '', concepto: '', operacion: '' }));
        trans.setData((d) => ({ ...d, origen_id: primera, destino_id: '', monto: '', concepto: '', operacion: '' }));
        dep.setData((d) => ({ ...d, cuenta_id: primera, monto: '', concepto: '', operacion: '' }));
        mov.clearErrors();
        trans.clearErrors();
        dep.clearErrors();
        setVentana(v);
    }

    function guardarCuenta(e: FormEvent) {
        e.preventDefault();
        cuenta.transform((d) => ({
            ...d,
            banco: d.banco || null,
            numero: d.numero || null,
            cci: d.cci || null,
            titular: d.titular || null,
        }));
        if (editando) cuenta.put(`/bancos/${editando.id}`, opciones);
        else cuenta.post('/bancos', opciones);
    }

    const filas = elegida ? movimientos.filter((m) => m.cuenta_id === elegida) : movimientos;
    const vigentes = filas.filter((m) => m.estado === 'vigente');
    const mes = hoy.slice(0, 7);
    const sumar = (tipo: string) =>
        vigentes.filter((m) => m.tipo === tipo && m.fecha.startsWith(mes)).reduce((t, m) => t + Number(m.monto), 0);
    const totalCuentas = (elegida ? cuentas.filter((c) => c.id === elegida) : activas).reduce(
        (t, c) => t + Number(c.saldo),
        0,
    );
    const n = filas.length;
    const tarjeta = (
        label: string,
        valor: string,
        icono: unknown,
        tono: string,
        filtro: (m: Movimiento) => boolean,
    ) => ({
        label,
        valor,
        icono,
        tono,
        filtro,
        parte: n ? filas.filter(filtro).length / n : 0,
    });
    const cifras = {
        tarjetas: [
            {
                label: elegida ? 'Saldo de la cuenta' : 'Saldo en cuentas',
                valor: soles(totalCuentas),
                icono: PiggyBank,
                tono: 'modulo',
                todas: true,
            },
            tarjeta(
                'Entró este mes',
                soles(sumar('ingreso')),
                ArrowDownLeft,
                'verde',
                (m) => m.estado === 'vigente' && m.tipo === 'ingreso' && m.fecha.startsWith(mes),
            ),
            tarjeta(
                'Salió este mes',
                soles(sumar('egreso')),
                ArrowUpRight,
                'rojo',
                (m) => m.estado === 'vigente' && m.tipo === 'egreso' && m.fecha.startsWith(mes),
            ),
            tarjeta(
                'Anulados',
                String(filas.filter((m) => m.estado === 'anulado').length),
                Ban,
                'neutro',
                (m) => m.estado === 'anulado',
            ),
        ],
        reparto: {
            titulo: 'Saldo por cuenta',
            formato: soles,
            partes: activas.map((c, i) => ({
                nombre: c.nombre,
                valor: Number(c.saldo),
                color: COLORES[i % COLORES.length],
            })),
        },
    };

    const nombreCuenta = (id: number) => cuentas.find((c) => c.id === id)?.nombre ?? '—';
    const anulable = (m: Movimiento) =>
        m.estado === 'vigente' && !['compra', 'gasto', 'detraccion', 'cierre', 'apertura'].includes(m.origen);
    const mediosDe = (cuentaId: number) => medios.filter((m) => m.cuenta_id === cuentaId && m.activo);
    const columnas = [
        {
            key: 'fecha',
            label: 'Fecha',
            render: (m: Movimiento) => <span className="whitespace-nowrap">{corta(m.fecha)}</span>,
        },
        ...(elegida ? [] : [{ key: 'cuenta', label: 'Cuenta', render: (m: Movimiento) => nombreCuenta(m.cuenta_id) }]),
        {
            key: 'concepto',
            label: 'Concepto',
            render: (m: Movimiento) => (
                <span className={cn('whitespace-nowrap', m.estado === 'anulado' && 'line-through opacity-60')}>
                    {m.concepto}
                </span>
            ),
        },
        {
            key: 'operacion',
            label: 'N° operación',
            render: (m: Movimiento) => <span className="font-mono text-xs">{m.operacion ?? '—'}</span>,
        },
        {
            key: 'origen',
            label: 'Origen',
            getSearchValue: (m: Movimiento) => ORIGENES[m.origen] ?? m.origen,
            render: (m: Movimiento) => <Badge variant="gray">{ORIGENES[m.origen] ?? m.origen}</Badge>,
        },
        {
            key: 'monto',
            label: 'Monto',
            align: 'right',
            getSortValue: (m: Movimiento) => (m.tipo === 'ingreso' ? 1 : -1) * Number(m.monto),
            render: (m: Movimiento) => (
                <span
                    className={cn(
                        'font-semibold whitespace-nowrap',
                        m.tipo === 'ingreso' ? 'text-emerald-700' : 'text-rose-700',
                    )}
                >
                    {m.tipo === 'ingreso' ? '+' : '−'} {soles(m.monto)}
                </span>
            ),
        },
        {
            key: 'estado',
            label: 'Estado',
            render: (m: Movimiento) =>
                m.estado === 'anulado' ? <Badge variant="gray">Anulado</Badge> : <Badge variant="green">Vigente</Badge>,
        },
        {
            type: 'actions',
            width: '80px',
            key: 'actions',
            label: 'Acciones',
            actions: (m: Movimiento) =>
                anulable(m) &&
                puede('cuenta.movimiento') && (
                    <button
                        aria-label="Anular"
                        title="Anular"
                        onClick={() => setAnulando(m)}
                        className={claseAccion('anular')}
                    >
                        <Ban className="h-4 w-4" />
                    </button>
                ),
        },
    ];

    const selCuenta = (
        value: number | '',
        onChange: (v: number | '') => void,
        label: string,
        error?: string,
        conBovedas = true,
    ) => (
        <Select
            label={label}
            icon={null}
            value={value}
            error={error}
            onChange={(e: ChangeEvent<HTMLSelectElement>) => onChange(e.target.value ? Number(e.target.value) : '')}
            options={[
                { value: '', label: 'Elige…' },
                ...activas
                    .filter((c) => conBovedas || c.tipo !== 'boveda')
                    .map((c) => ({ value: c.id, label: c.nombre })),
            ]}
        />
    );

    return (
        <AppLayout title="Bancos">
            <Head title="Bancos" />
            <PageHeader
                title="Bancos"
                actions={
                    <div className="flex flex-wrap items-center gap-2">
                        {puede('cuenta.movimiento') && activas.length > 0 && (
                            <>
                                <Button variant="secondary" onClick={() => abrir('movimiento')}>
                                    <Plus className="h-4 w-4" /> Movimiento
                                </Button>
                                {activas.length > 1 && (
                                    <Button variant="secondary" onClick={() => abrir('transferencia')}>
                                        <ArrowLeftRight className="h-4 w-4" /> Transferencia
                                    </Button>
                                )}
                                <Button variant="secondary" onClick={() => abrir('deposito')}>
                                    <Wallet className="h-4 w-4" /> Depósito de caja
                                </Button>
                            </>
                        )}
                        <Button variant="secondary" onClick={() => setVentana('medios')}>
                            <Smartphone className="h-4 w-4" /> Medios de cobro
                        </Button>
                        {puede('cuenta.create') && (
                            <CreateButton onClick={() => abrirCuenta(null)}>Nueva cuenta</CreateButton>
                        )}
                    </div>
                }
            />

            <div className="mb-4 flex gap-2 overflow-x-auto pb-1">
                <button
                    type="button"
                    onClick={() => setElegida(0)}
                    className={cn(
                        'shrink-0 cursor-pointer rounded-xl border px-4 py-2.5 text-left text-sm transition',
                        elegida === 0
                            ? 'border-primary-600 bg-primary-50 ring-2 ring-primary-600/15'
                            : 'border-slate-200 bg-white hover:border-slate-300',
                    )}
                >
                    <p className="font-semibold text-warm-900">Todas</p>
                    <p className="text-xs text-warm-500">{activas.length} cuentas activas</p>
                </button>
                {cuentas.map((c) => (
                    <div
                        key={c.id}
                        className={cn(
                            'group relative shrink-0 rounded-xl border bg-white transition',
                            elegida === c.id
                                ? 'border-primary-600 ring-2 ring-primary-600/15'
                                : 'border-slate-200 hover:border-slate-300',
                            !c.activo && 'opacity-60',
                        )}
                    >
                        <button
                            type="button"
                            onClick={() => setElegida(c.id)}
                            className="block cursor-pointer px-4 py-2.5 pr-16 text-left"
                        >
                            <p className="flex items-center gap-1.5 font-semibold text-warm-900">
                                {c.tipo === 'boveda' ? (
                                    <Vault className="h-3.5 w-3.5 text-warm-500" />
                                ) : (
                                    <Landmark className="h-3.5 w-3.5 text-warm-500" />
                                )}{' '}
                                {c.nombre}
                            </p>
                            <p className="text-xs text-warm-500">
                                {c.banco ?? TIPOS[c.tipo]} {c.numero && `· ${c.numero}`}
                            </p>
                            <p className="mt-1 font-display text-lg font-bold text-warm-900">{soles(c.saldo)}</p>
                            {mediosDe(c.id).length > 0 && (
                                <p className="mt-0.5 flex items-center gap-1 text-xs text-warm-500">
                                    <Smartphone className="h-3 w-3" />
                                    {[...new Set(mediosDe(c.id).map((m) => METODOS[m.metodo] ?? m.metodo))].join(' · ')}
                                </p>
                            )}
                        </button>
                        <div className="absolute top-2 right-2 flex gap-1">
                            {puede('cuenta.edit') && c.tipo !== 'boveda' && (
                                <button
                                    aria-label="Editar"
                                    title="Editar"
                                    onClick={() => abrirCuenta(c)}
                                    className={claseAccion('editar')}
                                >
                                    <Edit className="h-3.5 w-3.5" />
                                </button>
                            )}
                            {puede('cuenta.delete') && c.tipo !== 'boveda' && (
                                <button
                                    aria-label="Eliminar"
                                    title="Eliminar"
                                    onClick={() => {
                                        setErrorEliminar(null);
                                        setEliminando(c);
                                    }}
                                    className={claseAccion('eliminar')}
                                >
                                    <Trash2 className="h-3.5 w-3.5" />
                                </button>
                            )}
                        </div>
                    </div>
                ))}
            </div>

            <ConResumen cifras={cifras}>
                <DataTable columns={columnas} rows={filas} searchPlaceholder="Buscar movimientos..." />
            </ConResumen>

            <Modal
                open={ventana === 'cuenta'}
                onClose={() => setVentana(null)}
                title={editando ? 'Editar cuenta' : 'Nueva cuenta'}
                size="lg"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setVentana(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-cuenta" loading={cuenta.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-cuenta" onSubmit={guardarCuenta} className="grid grid-cols-2 gap-3">
                    <Input
                        label="Nombre"
                        placeholder="BCP soles, Interbank…"
                        autoFocus
                        value={cuenta.data.nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('nombre', e.target.value)}
                        error={cuenta.errors.nombre}
                    />
                    <Select
                        label="Tipo"
                        icon={null}
                        value={cuenta.data.tipo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => cuenta.setData('tipo', e.target.value)}
                        error={cuenta.errors.tipo}
                        options={tipos.map((t) => ({ value: t, label: TIPOS[t] ?? t }))}
                    />
                    <Input
                        label="Banco"
                        opcional
                        value={cuenta.data.banco}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('banco', e.target.value)}
                        error={cuenta.errors.banco}
                    />
                    <Input
                        label="Número"
                        opcional
                        value={cuenta.data.numero}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('numero', e.target.value)}
                        error={cuenta.errors.numero}
                    />
                    <Input
                        label="CCI"
                        opcional
                        value={cuenta.data.cci}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('cci', e.target.value)}
                        error={cuenta.errors.cci}
                    />
                    <Input
                        label="Titular"
                        opcional
                        value={cuenta.data.titular}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('titular', e.target.value)}
                        error={cuenta.errors.titular}
                    />
                    <Input
                        label="Saldo inicial"
                        type="number"
                        step="0.01"
                        value={cuenta.data.saldo_inicial}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => cuenta.setData('saldo_inicial', e.target.value)}
                        error={cuenta.errors.saldo_inicial}
                    />
                    <label className="mt-6 flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={cuenta.data.activo}
                            onChange={(e) => cuenta.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Cuenta activa
                    </label>
                </form>
            </Modal>

            <Modal
                open={ventana === 'movimiento'}
                onClose={() => setVentana(null)}
                title="Movimiento"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setVentana(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-mov" loading={mov.processing}>
                            Registrar
                        </Button>
                    </>
                }
            >
                <form
                    id="form-mov"
                    onSubmit={(e) => {
                        e.preventDefault();
                        mov.post(`/bancos/${mov.data.cuenta_id}/movimientos`, opciones);
                    }}
                    className="grid grid-cols-2 gap-3"
                >
                    {selCuenta(mov.data.cuenta_id, (v) => mov.setData('cuenta_id', v), 'Cuenta')}
                    <Select
                        label="Tipo"
                        icon={null}
                        value={mov.data.tipo}
                        onChange={(e: ChangeEvent<HTMLSelectElement>) => mov.setData('tipo', e.target.value)}
                        options={[
                            { value: 'ingreso', label: 'Entrada' },
                            { value: 'egreso', label: 'Salida' },
                        ]}
                    />
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={mov.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => mov.setData('monto', e.target.value)}
                        error={mov.errors.monto}
                    />
                    <Input
                        label="Fecha"
                        type="date"
                        max={hoy}
                        value={mov.data.fecha}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => mov.setData('fecha', e.target.value)}
                        error={mov.errors.fecha}
                    />
                    <div className="col-span-2">
                        <Input
                            label="Concepto"
                            placeholder="Comisión, intereses, cobro por transferencia…"
                            value={mov.data.concepto}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => mov.setData('concepto', e.target.value)}
                            error={mov.errors.concepto}
                        />
                    </div>
                    <Input
                        label="N° de operación"
                        maxLength={40}
                        value={mov.data.operacion}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => mov.setData('operacion', e.target.value)}
                        error={mov.errors.operacion}
                    />
                </form>
            </Modal>

            <Modal
                open={ventana === 'transferencia'}
                onClose={() => setVentana(null)}
                title="Transferencia entre cuentas"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setVentana(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-trans" loading={trans.processing}>
                            Transferir
                        </Button>
                    </>
                }
            >
                <form
                    id="form-trans"
                    onSubmit={(e) => {
                        e.preventDefault();
                        trans.transform((d) => ({ ...d, concepto: d.concepto || null }));
                        trans.post('/transferencias', opciones);
                    }}
                    className="grid grid-cols-2 gap-3"
                >
                    {selCuenta(
                        trans.data.origen_id,
                        (v) => trans.setData('origen_id', v),
                        'Desde',
                        trans.errors.origen_id,
                    )}
                    {selCuenta(
                        trans.data.destino_id,
                        (v) => trans.setData('destino_id', v),
                        'Hacia',
                        trans.errors.destino_id,
                    )}
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={trans.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => trans.setData('monto', e.target.value)}
                        error={trans.errors.monto}
                    />
                    <Input
                        label="Fecha"
                        type="date"
                        max={hoy}
                        value={trans.data.fecha}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => trans.setData('fecha', e.target.value)}
                        error={trans.errors.fecha}
                    />
                    <Input
                        label="N° de operación"
                        maxLength={40}
                        value={trans.data.operacion}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => trans.setData('operacion', e.target.value)}
                        error={trans.errors.operacion}
                    />
                    <Input
                        label="Concepto"
                        opcional
                        value={trans.data.concepto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => trans.setData('concepto', e.target.value)}
                        error={trans.errors.concepto}
                    />
                </form>
            </Modal>

            <Modal
                open={ventana === 'deposito'}
                onClose={() => setVentana(null)}
                title="Depósito de caja"
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setVentana(null)}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-dep" loading={dep.processing}>
                            Depositar
                        </Button>
                    </>
                }
            >
                <form
                    id="form-dep"
                    onSubmit={(e) => {
                        e.preventDefault();
                        dep.transform((d) => ({ ...d, concepto: d.concepto || null }));
                        dep.post(`/bancos/${dep.data.cuenta_id}/depositos`, opciones);
                    }}
                    className="grid grid-cols-2 gap-3"
                >
                    <SearchSelect
                        label="De la caja de"
                        icon={null}
                        clearable={false}
                        value={dep.data.sucursal_id}
                        onChange={(id: number) => dep.setData('sucursal_id', id)}
                        error={dep.errors.sucursal_id}
                        options={sucursales.map((s) => ({ value: s.id, label: s.nombre }))}
                    />
                    {selCuenta(dep.data.cuenta_id, (v) => dep.setData('cuenta_id', v), 'A la cuenta')}
                    <Input
                        label="Monto"
                        type="number"
                        step="0.01"
                        min="0"
                        value={dep.data.monto}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => dep.setData('monto', e.target.value)}
                        error={dep.errors.monto}
                    />
                    <Input
                        label="N° de operación"
                        maxLength={40}
                        value={dep.data.operacion}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => dep.setData('operacion', e.target.value)}
                        error={dep.errors.operacion}
                    />
                    <div className="col-span-2">
                        <Input
                            label="Concepto"
                            opcional
                            value={dep.data.concepto}
                            onChange={(e: ChangeEvent<HTMLInputElement>) => dep.setData('concepto', e.target.value)}
                            error={dep.errors.concepto}
                        />
                    </div>
                </form>
            </Modal>

            <Modal
                open={ventana === 'medios'}
                onClose={() => setVentana(null)}
                title="Medios de cobro"
                size="2xl"
                footer={
                    <Button variant="secondary" onClick={() => setVentana(null)}>
                        Cerrar
                    </Button>
                }
            >
                <div className="space-y-5">
                    {sucursales.map((s) => (
                        <div key={s.id}>
                            {sucursales.length > 1 && (
                                <h3 className="mb-2 text-sm font-bold text-slate-800">{s.nombre}</h3>
                            )}
                            <div className="divide-y divide-slate-100 rounded-xl border border-slate-200">
                                {metodos.map((metodo) => {
                                    const lista = medios.filter((x) => x.sucursal_id === s.id && x.metodo === metodo);
                                    return (
                                        <div key={metodo} className="flex gap-3 px-3 py-2.5 text-sm">
                                            <span className="w-32 shrink-0 pt-1 font-semibold text-slate-900">
                                                {METODOS[metodo] ?? metodo}
                                            </span>
                                            <div className="flex-1 space-y-1.5">
                                                {lista.length === 0 && (
                                                    <p className="pt-1 text-slate-500">Sin cuenta: no entra al banco</p>
                                                )}
                                                {lista.map((m) => (
                                                    <div key={m.id} className="flex items-center gap-2">
                                                        <span className={cn('flex-1', !m.activo && 'opacity-60')}>
                                                            {m.nombre} → <strong>{m.cuenta?.nombre}</strong>
                                                            {!m.activo && (
                                                                <Badge variant="gray" className="ml-2">
                                                                    Inactivo
                                                                </Badge>
                                                            )}
                                                        </span>
                                                        {puede('cuenta.edit') && (
                                                            <button
                                                                aria-label="Editar"
                                                                title="Editar"
                                                                onClick={() => abrirMedio(m, s.id, metodo)}
                                                                className={claseAccion('editar')}
                                                            >
                                                                <Edit className="h-4 w-4" />
                                                            </button>
                                                        )}
                                                        {puede('cuenta.delete') && (
                                                            <button
                                                                aria-label="Quitar"
                                                                title="Quitar"
                                                                onClick={() =>
                                                                    router.delete(`/medios-cobro/${m.id}`, {
                                                                        preserveScroll: true,
                                                                    })
                                                                }
                                                                className={claseAccion('eliminar')}
                                                            >
                                                                <Trash2 className="h-4 w-4" />
                                                            </button>
                                                        )}
                                                    </div>
                                                ))}
                                            </div>
                                            {puede('cuenta.create') && activas.length > 0 && (
                                                <Button
                                                    size="sm"
                                                    variant="secondary"
                                                    className="self-start"
                                                    onClick={() => abrirMedio(null, s.id, metodo)}
                                                >
                                                    <Plus className="h-4 w-4" /> Agregar
                                                </Button>
                                            )}
                                        </div>
                                    );
                                })}
                            </div>
                        </div>
                    ))}
                </div>
            </Modal>

            <Modal
                open={ventana === 'medio'}
                onClose={() => setVentana('medios')}
                title={`${METODOS[medio.data.metodo] ?? medio.data.metodo} · ${sucursales.find((s) => s.id === medio.data.sucursal_id)?.nombre ?? ''}`}
                size="md"
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setVentana('medios')}>
                            Cancelar
                        </Button>
                        <Button type="submit" form="form-medio" loading={medio.processing}>
                            Guardar
                        </Button>
                    </>
                }
            >
                <form id="form-medio" onSubmit={guardarMedio} className="grid gap-3">
                    <Input
                        label="Nombre"
                        placeholder="Yape 987 654 321"
                        value={medio.data.nombre}
                        onChange={(e: ChangeEvent<HTMLInputElement>) => medio.setData('nombre', e.target.value)}
                        error={medio.errors.nombre ?? medio.errors.metodo ?? medio.errors.sucursal_id}
                    />
                    {selCuenta(
                        medio.data.cuenta_id,
                        (v) => medio.setData('cuenta_id', v),
                        'Cae en la cuenta',
                        medio.errors.cuenta_id,
                        false,
                    )}
                    <label className="flex items-center gap-2 text-sm text-gray-700">
                        <input
                            type="checkbox"
                            checked={medio.data.activo}
                            onChange={(e) => medio.setData('activo', e.target.checked)}
                            className="h-4 w-4 rounded border-gray-300 accent-primary-600"
                        />
                        Activo
                    </label>
                </form>
            </Modal>

            <Modal
                open={anulando !== null}
                onClose={() => setAnulando(null)}
                title="Anular movimiento"
                size="sm"
                mensaje={
                    anulando?.origen === 'transferencia'
                        ? `¿Anular "${anulando.concepto}"? También se anula su otro lado.`
                        : anulando?.origen === 'deposito'
                          ? `¿Anular "${anulando.concepto}"? El efectivo vuelve a la caja si sigue abierta.`
                          : `¿Anular "${anulando?.concepto}"?`
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setAnulando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                anulando &&
                                router.post(
                                    `/banco-movimientos/${anulando.id}/anulacion`,
                                    {},
                                    { preserveScroll: true, onSuccess: () => setAnulando(null) },
                                )
                            }
                        >
                            Anular
                        </Button>
                    </>
                }
            />

            <Modal
                open={eliminando !== null}
                onClose={() => setEliminando(null)}
                title="Eliminar cuenta"
                size="sm"
                mensaje={
                    <>
                        ¿Eliminar "{eliminando?.nombre}"?
                        {errorEliminar && <span className="mt-2 block text-red-600">{errorEliminar}</span>}
                    </>
                }
                footer={
                    <>
                        <Button variant="secondary" onClick={() => setEliminando(null)}>
                            Cancelar
                        </Button>
                        <Button
                            variant="danger"
                            onClick={() =>
                                eliminando &&
                                router.delete(`/bancos/${eliminando.id}`, {
                                    preserveScroll: true,
                                    onSuccess: () => setEliminando(null),
                                    onError: (e) => setErrorEliminar(e.cuenta ?? 'No se pudo eliminar.'),
                                })
                            }
                        >
                            Eliminar
                        </Button>
                    </>
                }
            />
        </AppLayout>
    );
}

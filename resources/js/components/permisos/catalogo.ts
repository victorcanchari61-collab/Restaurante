export interface Pantalla {
    clave: string;
    nombre: string;
    modulo: string;
    acciones: string[];
}

export interface Accion {
    clave: string;
    nombre: string;
}

export interface Rol {
    id: number;
    name: string;
    descripcion: string | null;
    users_count?: number;
    permissions?: { id: number; name: string }[];
}

export interface Horario {
    permiso: string;
    role_id: number;
    desde: string | null;
    hasta: string | null;
}

export interface UsuarioConRoles {
    id: number;
    name: string;
    email: string;
    activo: boolean;
    roles?: { id: number; name: string }[];
}

export type Alcance = 'una_vez' | 'temporal' | 'permanente';

export interface PermisoSuelto {
    id: number;
    user_id: number;
    permiso: string;
    alcance: Alcance;
    expira_en: string | null;
    usos: number;
    motivo: string | null;
    revocado: boolean;
    created_at: string;
    otorgante?: { id: number; name: string };
}

export interface Solicitud {
    id: number;
    user_id: number;
    permiso: string;
    motivo: string | null;
    estado: 'pendiente' | 'aprobada' | 'rechazada';
    respuesta: string | null;
    created_at: string;
    user?: { id: number; name: string };
}

export const SUPER_ADMIN = 'Super Admin';
export const VER = 'list';

export const ALCANCES: { clave: Alcance; nombre: string; ayuda: string }[] = [
    { clave: 'una_vez', nombre: 'Una vez', ayuda: 'Se gasta al usarlo una vez. Si la operación falla, no se gasta.' },
    {
        clave: 'temporal',
        nombre: 'Hasta una hora',
        ayuda: 'Vale hasta la hora que elijas (por ejemplo, hasta el cierre) y deja de valer solo.',
    },
    { clave: 'permanente', nombre: 'Permanente', ayuda: 'No vence. Si varias personas lo necesitan, ponlo en el rol.' },
];

export const permiso = (pantalla: string, accion: string) => `${pantalla}.${accion}`;

/** "mesa.edit" → "Mesas · Editar". */
export function nombrePermiso(catalogo: Pantalla[], acciones: Accion[], p: string) {
    const corte = p.lastIndexOf('.');
    const pantalla = catalogo.find((s) => s.clave === p.slice(0, corte));
    const accion = acciones.find((a) => a.clave === p.slice(corte + 1));
    return `${pantalla?.nombre ?? p.slice(0, corte)} · ${accion?.nombre ?? p.slice(corte + 1)}`;
}

/** "20:00" → "8:00 p. m." */
export function horaBonita(hhmm: string) {
    const [h, m] = hhmm.split(':').map(Number);
    const d = new Date();
    d.setHours(h, m, 0, 0);
    return d.toLocaleTimeString('es-PE', { hour: 'numeric', minute: '2-digit', hour12: true });
}

export function fechaHora(iso: string) {
    return new Date(iso).toLocaleString('es-PE', { dateStyle: 'short', timeStyle: 'short' });
}

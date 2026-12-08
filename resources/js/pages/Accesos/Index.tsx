import { Head } from '@inertiajs/react';
import { Clock, Inbox, ShieldPlus, Users } from 'lucide-react';
import { useState } from 'react';
import PageHeader from '@/components/PageHeader';
import {
    SUPER_ADMIN,
    type Accion,
    type Horario,
    type Pantalla,
    type PermisoSuelto,
    type Rol,
    type Solicitud,
    type UsuarioConRoles,
} from '@/components/permisos/catalogo';
import Horarios from '@/components/permisos/Horarios';
import PorPersona from '@/components/permisos/PorPersona';
import PorRol from '@/components/permisos/PorRol';
import Solicitudes from '@/components/permisos/Solicitudes';
import { Tabs } from '@/components/ui';
import AppLayout from '@/layouts/AppLayout';
import { usePermisos } from '@/lib/permisos';

type Pestana = 'rol' | 'persona' | 'horarios' | 'solicitudes';

interface Props {
    roles: Rol[];
    catalogo: Pantalla[];
    acciones: Accion[];
    horarios: Horario[];
    usuarios: UsuarioConRoles[];
    sueltos: PermisoSuelto[];
    vigentes: Record<number, boolean>;
    solicitudes: Solicitud[];
}

const TITULOS: Record<Pestana, string> = {
    rol: 'Accesos por rol',
    persona: 'Permisos por persona',
    horarios: 'Horarios por rol',
    solicitudes: 'Solicitudes de permiso',
};

function inicial() {
    const q = new URLSearchParams(window.location.search);
    const tab = q.get('tab');
    return {
        pestana: (['rol', 'persona', 'horarios', 'solicitudes'].includes(tab ?? '') ? tab : 'rol') as Pestana,
        rol: Number(q.get('rol')) || undefined,
    };
}

export default function Index(props: Props) {
    const puede = usePermisos();
    const editable = puede('acceso.edit');
    const [pestana, setPestana] = useState<Pestana>(() => inicial().pestana);
    const [rolId, setRolId] = useState<number | undefined>(() => {
        const pedido = inicial().rol;
        return (
            props.roles.find((r) => r.id === pedido) ??
            props.roles.find((r) => r.name !== SUPER_ADMIN) ??
            props.roles[0]
        )?.id;
    });
    const pendientes = props.solicitudes.filter((s) => s.estado === 'pendiente').length;

    function ir(siguiente: { pestana?: Pestana; rol?: number }) {
        const p = siguiente.pestana ?? pestana;
        const r = siguiente.rol ?? rolId;
        if (siguiente.pestana) setPestana(siguiente.pestana);
        if (siguiente.rol) setRolId(siguiente.rol);
        window.history.replaceState(window.history.state, '', `/accesos?tab=${p}${r ? `&rol=${r}` : ''}`);
    }

    return (
        <AppLayout title="Accesos">
            <Head title="Accesos" />
            <PageHeader title={TITULOS[pestana]} />

            <div className="space-y-4">
                <Tabs
                    value={pestana}
                    onChange={(key: Pestana) => ir({ pestana: key })}
                    items={[
                        { key: 'rol', label: 'Por rol', icon: Users },
                        { key: 'persona', label: 'Por persona', icon: ShieldPlus },
                        { key: 'horarios', label: 'Horarios', icon: Clock },
                        { key: 'solicitudes', label: 'Solicitudes', icon: Inbox, badge: pendientes || undefined },
                    ]}
                />

                {pestana === 'rol' && (
                    <PorRol
                        key={rolId}
                        roles={props.roles}
                        catalogo={props.catalogo}
                        acciones={props.acciones}
                        rolId={rolId}
                        onRol={(id) => ir({ rol: id })}
                        editable={editable}
                    />
                )}
                {pestana === 'persona' && (
                    <PorPersona
                        usuarios={props.usuarios}
                        roles={props.roles}
                        sueltos={props.sueltos}
                        vigentes={props.vigentes}
                        catalogo={props.catalogo}
                        acciones={props.acciones}
                        editable={editable}
                    />
                )}
                {pestana === 'horarios' && (
                    <Horarios
                        roles={props.roles}
                        horarios={props.horarios}
                        catalogo={props.catalogo}
                        acciones={props.acciones}
                        rolId={rolId}
                        onRol={(id) => ir({ rol: id })}
                        editable={editable}
                    />
                )}
                {pestana === 'solicitudes' && (
                    <Solicitudes
                        solicitudes={props.solicitudes}
                        catalogo={props.catalogo}
                        acciones={props.acciones}
                        editable={editable}
                    />
                )}
            </div>
        </AppLayout>
    );
}

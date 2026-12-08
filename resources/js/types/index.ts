export interface User {
    id: number;
    name: string;
    email: string;
    username: string | null;
    sucursal_id: number | null;
    activo: boolean;
}

export interface SharedProps {
    name: string;
    status: string | null;
    auth: {
        user: User | null;
        permissions: string[];
    };
    [key: string]: unknown;
}

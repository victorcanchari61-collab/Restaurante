import type {
    ButtonHTMLAttributes,
    ComponentType,
    ForwardRefExoticComponent,
    InputHTMLAttributes,
    ReactNode,
    RefAttributes,
    SelectHTMLAttributes,
} from 'react';

type Children = { className?: string; children?: ReactNode };

export const Button: ComponentType<
    ButtonHTMLAttributes<HTMLButtonElement> & {
        variant?: 'primary' | 'secondary' | 'danger' | 'success' | 'ghost';
        size?: 'sm' | 'md' | 'lg';
        loading?: boolean;
    }
>;

export const Input: ForwardRefExoticComponent<
    InputHTMLAttributes<HTMLInputElement> & {
        label?: ReactNode;
        icon?: ComponentType<{ className?: string }> | null;
        error?: string;
        opcional?: boolean;
    } & RefAttributes<HTMLInputElement>
>;

export const Select: ComponentType<
    SelectHTMLAttributes<HTMLSelectElement> & {
        label?: ReactNode;
        error?: string;
        opcional?: boolean;
        [key: string]: unknown;
    }
>;
export const SearchSelect: ComponentType<Record<string, unknown>>;
export const Card: ComponentType<Children & { title?: ReactNode; actions?: ReactNode }>;
export const Alert: ComponentType<Children & { variant?: 'error' | 'success' | 'warning' | 'info' }>;
export const Spinner: ComponentType<{ size?: 'sm' | 'md' | 'lg'; className?: string }>;
export const Badge: ComponentType<Children & { variant?: 'gray' | 'green' | 'red' | 'amber' | 'blue' }>;
export const DataTable: ComponentType<Record<string, unknown>>;
export const Modal: ComponentType<{
    open: boolean;
    onClose: () => void;
    title: string;
    mensaje?: ReactNode;
    footer?: ReactNode;
    size?: 'sm' | 'md' | 'lg' | 'xl' | '2xl' | '3xl';
    lado?: 'centro' | 'derecha';
    children?: ReactNode;
}>;
export const LineCards: ComponentType<Record<string, unknown>>;
export const DetalleSheet: ComponentType<Record<string, unknown>>;
export const Tabs: ComponentType<Record<string, unknown>>;
export const PestanasModal: ComponentType<Record<string, unknown>>;
export const Seccion: ComponentType<Children & Record<string, unknown>>;
export const ConResumen: ComponentType<Record<string, unknown>>;
export const TarjetaResumen: ComponentType<Record<string, unknown>>;
export const Reparto: ComponentType<Record<string, unknown>>;
export const Table: ComponentType<Children>;
export const THead: ComponentType<Children>;
export const TBody: ComponentType<Children>;
export const TR: ComponentType<Children>;
export const TH: ComponentType<Children>;
export const TD: ComponentType<Children>;
export const TableEmpty: ComponentType<{ colSpan: number; message?: string }>;
export function cn(...classes: unknown[]): string;

import type { ButtonHTMLAttributes, Context, ReactNode } from 'react';

export const CabeceraContexto: Context<{ cuenta: ReactNode; registrar: () => () => void } | null>;
export function CuentaEnCabecera(props: { className?: string }): ReactNode;

export default function PageHeader(props: { title: ReactNode; actions?: ReactNode }): ReactNode;
export function CreateButton(props: ButtonHTMLAttributes<HTMLButtonElement> & { children?: ReactNode }): ReactNode;

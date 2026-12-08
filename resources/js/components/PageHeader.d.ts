import type { ButtonHTMLAttributes, ReactNode } from 'react';

export default function PageHeader(props: { title: ReactNode; actions?: ReactNode }): ReactNode;
export function CreateButton(props: ButtonHTMLAttributes<HTMLButtonElement> & { children?: ReactNode }): ReactNode;

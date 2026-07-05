import {ButtonHTMLAttributes, ReactNode} from 'react';
import {cx} from '../../lib/cx';

export type ButtonVariant = 'primary' | 'ghost' | 'danger';

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: ButtonVariant;
    icon?: ReactNode;
}

export function Button({variant = 'ghost', icon, children, className, ...rest}: ButtonProps) {
    return (
        <button className={cx('btn', `btn-${variant}`, className)} {...rest}>
            {icon}
            {children}
        </button>
    );
}

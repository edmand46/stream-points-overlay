import {ButtonHTMLAttributes, ReactNode} from 'react';
import {cx} from '../../lib/cx';

export interface IconButtonProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, 'aria-label'> {
    icon: ReactNode;
    /** Required: an icon-only button must always have an accessible name. */
    'aria-label': string;
    variant?: 'ghost' | 'danger';
}

export function IconButton({icon, variant = 'ghost', className, ...rest}: IconButtonProps) {
    return (
        <button className={cx('btn', 'btn-icon', `btn-${variant}`, className)} {...rest}>
            {icon}
        </button>
    );
}

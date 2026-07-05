import {ReactNode} from 'react';
import {cx} from '../../lib/cx';

export interface CardProps {
    icon?: ReactNode;
    title?: ReactNode;
    kicker?: string;
    subtitle?: ReactNode;
    action?: ReactNode;
    className?: string;
    /** Drop the border/background/shadow/padding, keep the header layout — for panels living inside a Modal body. */
    bare?: boolean;
    children?: ReactNode;
}

/**
 * Generic bordered panel. Pass `icon` for a small inline PanelTitle-style header
 * (used inside editor sections / setup cards), or `kicker` for the larger
 * eyebrow+h2 header (used for top-level workspace panels).
 */
export function Card({icon, title, kicker, subtitle, action, className, bare, children}: CardProps) {
    const hasHeader = Boolean(icon || title || kicker);
    return (
        <div className={cx(bare ? 'card-section' : 'card', className)}>
            {hasHeader && (
                <div className="card-head">
                    <div className="card-head-text">
                        {kicker && <span className="kicker">{kicker}</span>}
                        {title && (
                            icon ? (
                                <div className="card-title">
                                    <span className="card-icon">{icon}</span>
                                    <span>{title}</span>
                                </div>
                            ) : (
                                <h2>{title}</h2>
                            )
                        )}
                        {subtitle && <p className="card-subtitle">{subtitle}</p>}
                    </div>
                    {action && <div className="card-head-action">{action}</div>}
                </div>
            )}
            {children}
        </div>
    );
}

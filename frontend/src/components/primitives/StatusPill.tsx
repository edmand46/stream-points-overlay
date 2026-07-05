import {cx} from '../../lib/cx';

export function StatusPill({label, ok}: { label: string; ok: boolean }) {
    return (
        <span className={cx('status-pill', ok ? 'is-ok' : 'is-off')}>
            <span className="status-dot" aria-hidden="true"/>
            {label}
            <span className="sr-only">{ok ? ' connected' : ' not connected'}</span>
        </span>
    );
}

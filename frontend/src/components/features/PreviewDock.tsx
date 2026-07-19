import {ReactNode} from 'react';
import {ShieldCheck, Sparkles, Volume2} from 'lucide-react';
import {cx} from '../../lib/cx';
import {domain} from '../../../wailsjs/go/models';

function formatDuration(ms: number) {
    return `${(ms / 1000).toFixed(ms % 1000 === 0 ? 0 : 1)}s`;
}

function Stat({icon, label, value}: { icon: ReactNode; label: string; value: string }) {
    return (
        <div className="stat">
            {icon}
            <span>{label}</span>
            <strong>{value}</strong>
        </div>
    );
}

/**
 * The iframe-of-the-real-overlay preview, reused in two mutually-exclusive
 * spots (grid dock vs edit modal) via `variant` — never both mounted at once,
 * since each websocket-connected instance would otherwise double-play sound.
 */
export function PreviewDock({variant, overlayUrl, lastAlert}: {
    variant: 'dock' | 'modal';
    overlayUrl: string;
    lastAlert: domain.AlertEvent | null;
}) {
    const style = lastAlert?.style;
    return (
        <section className={cx('preview-dock', `preview-dock--${variant}`, variant === 'dock' && 'card')}>
            <div className="dock-frame">
                <div className="obs-frame">
                    <iframe title="OBS overlay preview" src={overlayUrl} className="overlay-frame"/>
                </div>
            </div>
            <div className="dock-meta">
                <span className="kicker">Live Preview</span>
                <h2>{lastAlert ? (lastAlert.rewardTitle || 'Default alert') : 'No alert played yet'}</h2>
                {lastAlert && <p>Triggered by {lastAlert.userLogin}</p>}
            </div>
            {style && (
                <div className="dock-stats preview-stats">
                    <Stat icon={<ShieldCheck size={15}/>} label="Duration" value={formatDuration(style.durationMs)}/>
                    <Stat icon={<Volume2 size={15}/>} label="Volume" value={`${Math.round((style.volume || 0) * 100)}%`}/>
                    <Stat icon={<Sparkles size={15}/>} label="Confetti" value={style.confettiEnabled ? style.confettiMode : 'off'}/>
                </div>
            )}
        </section>
    );
}

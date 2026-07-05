import {Copy, Power, SlidersHorizontal} from 'lucide-react';
import {Button} from '../primitives/Button';
import {IconButton} from '../primitives/IconButton';
import {StatusPill} from '../primitives/StatusPill';

export function CommandBar({message, lastError, twitchConnected, eventSubConnected, overlayReady, onCopyOverlayURL, onOpenSettings, onQuit}: {
    message: string;
    lastError?: string;
    twitchConnected: boolean;
    eventSubConnected: boolean;
    overlayReady: boolean;
    onCopyOverlayURL: () => void;
    onOpenSettings: () => void;
    onQuit: () => void;
}) {
    return (
        <header className="command-bar">
            <div className="brand-block">
                <span className="kicker">Creator Studio</span>
                <h1>StreamPoints Overlay</h1>
                <p aria-live="polite" aria-atomic="true">{message || lastError || 'Ready to shape channel point alerts.'}</p>
            </div>

            <div className="command-actions">
                <div className="health-row" aria-label="Connection status">
                    <StatusPill label="Twitch" ok={twitchConnected}/>
                    <StatusPill label="EventSub" ok={eventSubConnected}/>
                    <StatusPill label="Overlay" ok={overlayReady}/>
                </div>
                <Button icon={<Copy size={17}/>} title="Copy OBS URL" onClick={onCopyOverlayURL}>Copy OBS URL</Button>
                <IconButton icon={<SlidersHorizontal size={17}/>} aria-label="Open settings" title="Settings" onClick={onOpenSettings}/>
                <IconButton icon={<Power size={17}/>} aria-label="Quit StreamPoints Overlay" variant="danger" title="Quit" onClick={onQuit}/>
            </div>
        </header>
    );
}

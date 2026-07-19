import {SlidersHorizontal} from 'lucide-react';
import {Modal} from '../primitives/Modal';
import {TwitchAuthPanel} from './TwitchAuthPanel';
import {OverlayPanel} from './OverlayPanel';
import {UpdatePanel} from './UpdatePanel';
import {domain} from '../../../wailsjs/go/models';

export function SettingsModal({
    open, onClose,
    clientId, onClientIdChange, onSaveClientId, onConnect, authMessage, twitchConnected, onDisconnect,
    overlayUrl, port, onPortChange, onApplyPort, onOpenOverlay, onRevealDataDir,
    update, version, includePrerelease, onTogglePrerelease, onCheckUpdates, onInstallUpdate,
    busy
}: {
    open: boolean;
    onClose: () => void;
    clientId: string;
    onClientIdChange: (value: string) => void;
    onSaveClientId: () => void;
    onConnect: () => void;
    authMessage: string;
    twitchConnected: boolean;
    onDisconnect: () => void;
    overlayUrl: string;
    port: number;
    onPortChange: (value: number) => void;
    onApplyPort: () => void;
    onOpenOverlay: () => void;
    onRevealDataDir: () => void;
    update: domain.UpdateResult | null;
    version: string;
    includePrerelease: boolean;
    onTogglePrerelease: (enabled: boolean) => void;
    onCheckUpdates: () => void;
    onInstallUpdate: () => void;
    busy: boolean;
}) {
    return (
        <Modal open={open} onClose={onClose} title="Settings" icon={<SlidersHorizontal size={18}/>} className="modal--settings">
            <TwitchAuthPanel
                clientId={clientId}
                onClientIdChange={onClientIdChange}
                onSave={onSaveClientId}
                onConnect={onConnect}
                authMessage={authMessage}
                connected={twitchConnected}
                onDisconnect={onDisconnect}
                busy={busy}
            />
            <OverlayPanel
                overlayUrl={overlayUrl}
                port={port}
                onPortChange={onPortChange}
                onApply={onApplyPort}
                onOpenOverlay={onOpenOverlay}
                onRevealDataDir={onRevealDataDir}
                busy={busy}
            />
            <UpdatePanel
                update={update}
                version={version}
                includePrerelease={includePrerelease}
                onTogglePrerelease={onTogglePrerelease}
                onCheck={onCheckUpdates}
                onInstall={onInstallUpdate}
                busy={busy}
            />
        </Modal>
    );
}

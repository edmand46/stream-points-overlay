import {LogOut, RadioTower, Save} from 'lucide-react';
import {Card} from '../primitives/Card';
import {Button} from '../primitives/Button';

export function TwitchAuthPanel({clientId, onClientIdChange, onSave, onConnect, authMessage, connected, onDisconnect, busy}: {
    clientId: string;
    onClientIdChange: (value: string) => void;
    onSave: () => void;
    onConnect: () => void;
    authMessage: string;
    connected: boolean;
    onDisconnect: () => void;
    busy: boolean;
}) {
    return (
        <Card bare icon={<RadioTower size={18}/>} title="Twitch">
            <div className="control-row">
                <input
                    value={clientId}
                    aria-label="Twitch Client ID"
                    placeholder="Twitch Client ID"
                    onChange={(e) => onClientIdChange(e.target.value)}
                />
                <Button icon={<Save size={16}/>} onClick={onSave} disabled={busy}>Save</Button>
                <Button variant="primary" icon={<RadioTower size={16}/>} onClick={onConnect} disabled={busy}>Connect</Button>
            </div>
            <div className="helper-line">
                <p className="helper">{authMessage || 'Connect with the Twitch device code flow.'}</p>
                <Button icon={<LogOut size={15}/>} onClick={onDisconnect} disabled={busy || !connected}>Disconnect</Button>
            </div>
        </Card>
    );
}

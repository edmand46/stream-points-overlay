import {Download, ExternalLink, RefreshCw} from 'lucide-react';
import {Card} from '../primitives/Card';
import {Button} from '../primitives/Button';
import {Toggle} from '../primitives/Toggle';
import {domain} from '../../../wailsjs/go/models';

export function UpdatePanel({update, version, includePrerelease, onTogglePrerelease, onCheck, onInstall, busy}: {
    update: domain.UpdateResult | null;
    version: string;
    includePrerelease: boolean;
    onTogglePrerelease: (enabled: boolean) => void;
    onCheck: () => void;
    onInstall: () => void;
    busy: boolean;
}) {
    return (
        <Card bare icon={<Download size={18}/>} title="Updates">
            <p className="helper">{update?.message || `Version ${version}`}</p>
            <div className="actions">
                <Toggle label="Prereleases" checked={includePrerelease} onChange={onTogglePrerelease}/>
                <Button icon={<RefreshCw size={16}/>} onClick={onCheck} disabled={busy}>Check</Button>
                {update?.available && update.installerUrl && (
                    <Button icon={<Download size={16}/>} onClick={onInstall} disabled={busy}>Install</Button>
                )}
                {update?.available && update.url && (
                    <Button icon={<ExternalLink size={16}/>} onClick={() => window.open(update.url, '_blank')}>View release</Button>
                )}
            </div>
        </Card>
    );
}

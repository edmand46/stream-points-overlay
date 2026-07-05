import {Bell, ExternalLink, FolderOpen, Link, Save} from 'lucide-react';
import {Card} from '../primitives/Card';
import {Button} from '../primitives/Button';

export function OverlayPanel({overlayUrl, port, onPortChange, onApply, onOpenOverlay, onRevealDataDir, busy}: {
    overlayUrl: string;
    port: number;
    onPortChange: (value: number) => void;
    onApply: () => void;
    onOpenOverlay: () => void;
    onRevealDataDir: () => void;
    busy: boolean;
}) {
    return (
        <Card bare icon={<Bell size={18}/>} title="OBS">
            <div className="url-pill">
                <Link size={15}/>
                <span>{overlayUrl}</span>
            </div>
            <div className="control-row">
                <input
                    className="port-input"
                    type="number"
                    aria-label="Overlay port"
                    min={1024}
                    max={65535}
                    value={port}
                    onChange={(e) => onPortChange(Number(e.target.value))}
                />
                <Button icon={<Save size={16}/>} onClick={onApply} disabled={busy}>Apply</Button>
                <Button icon={<ExternalLink size={16}/>} onClick={onOpenOverlay}>Open</Button>
                <Button icon={<FolderOpen size={16}/>} onClick={onRevealDataDir}>Data</Button>
            </div>
        </Card>
    );
}

import {ReactNode} from 'react';
import {Trash2} from 'lucide-react';
import {Button} from '../primitives/Button';
import {IconButton} from '../primitives/IconButton';
import {domain} from '../../../wailsjs/go/models';

export function AssetSlot({icon, label, asset, fallback, onImport, onClear, disabled}: {
    icon: ReactNode;
    label: string;
    asset?: domain.Asset;
    fallback: string;
    onImport: () => void;
    onClear: () => void;
    disabled: boolean;
}) {
    return (
        <div className="asset-slot">
            <div className="asset-icon">{icon}</div>
            <div className="asset-copy" title={asset?.name || fallback}>
                <strong>{label}</strong>
                <span>{asset?.name || fallback}</span>
            </div>
            <Button onClick={onImport} disabled={disabled}>{asset ? 'Replace' : 'Import'}</Button>
            <IconButton icon={<Trash2 size={15}/>} aria-label={`Clear ${label.toLowerCase()}`} title="Clear asset" onClick={onClear} disabled={!asset || disabled}/>
        </div>
    );
}

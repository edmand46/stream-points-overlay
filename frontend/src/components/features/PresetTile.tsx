import {Pencil, Settings, Sparkles} from 'lucide-react';
import {IconButton} from '../primitives/IconButton';
import {domain} from '../../../wailsjs/go/models';

export function PresetTile({id, title, cost, imageUrl, style, customized, onTest, onEdit, busy}: {
    id: string;
    title: string;
    cost?: number;
    imageUrl?: string;
    style: domain.AlertStyle;
    customized: boolean;
    onTest: (id: string) => void;
    onEdit: (id: string) => void;
    busy: boolean;
}) {
    const isDefault = id === 'default';
    return (
        <div className="tile" role="group" aria-label={title}>
            <button
                type="button"
                className="tile-surface"
                onClick={() => onTest(id)}
                disabled={busy}
                aria-label={`Test ${title} alert`}
            >
                <span className="tile-media">
                    {imageUrl ? <img src={imageUrl} alt=""/> : isDefault ? <Settings size={26}/> : <Sparkles size={26}/>}
                </span>
                <strong className="tile-title">{title}</strong>
                <span className="tile-meta">{isDefault ? 'Base style' : `${cost} pts`}</span>
                <span className="tile-swatches" aria-hidden="true">
                    <i className="tile-swatch" style={{background: style.backgroundColor}}/>
                    <i className="tile-swatch" style={{background: style.accentColor}}/>
                    <i className="tile-swatch" style={{background: style.textColor}}/>
                </span>
            </button>
            <IconButton
                icon={<Pencil size={14}/>}
                aria-label={`Edit ${title} style`}
                className="tile-edit"
                onClick={(e) => {
                    e.stopPropagation();
                    onEdit(id);
                }}
            />
            {customized && <span className="tile-badge">Customized</span>}
        </div>
    );
}

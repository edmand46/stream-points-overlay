import {Image, Music, Play, Sparkles, Volume2, Wand2} from 'lucide-react';
import {Card} from '../primitives/Card';
import {ColorField} from '../primitives/ColorField';
import {Toggle} from '../primitives/Toggle';
import {AssetSlot} from './AssetSlot';
import {domain} from '../../../wailsjs/go/models';
import {Field} from '../../hooks/useAppState';

function formatDuration(ms: number) {
    return `${(ms / 1000).toFixed(ms % 1000 === 0 ? 0 : 1)}s`;
}

export function StyleBuilder({style, imageAsset, audioAsset, onUpdateStyle, onImportAsset, onClearAsset, busy}: {
    style: domain.AlertStyle;
    imageAsset?: domain.Asset;
    audioAsset?: domain.Asset;
    onUpdateStyle: (field: Field, value: string | number | boolean) => void;
    onImportAsset: (kind: 'image' | 'sound') => void;
    onClearAsset: (field: 'imageAssetId' | 'soundAssetId') => void;
    busy: boolean;
}) {
    return (
        <div className="editor-fields">
            <Card icon={<Wand2 size={18}/>} title="Content" className="editor-section">
                <label className="field wide">
                    Alert template
                    <input value={style.titleTemplate || ''} onChange={(e) => onUpdateStyle('titleTemplate', e.target.value)}/>
                </label>
                <p className="field-hint">Tokens: <code>{'{user}'}</code> <code>{'{reward}'}</code> <code>{'{cost}'}</code></p>
            </Card>

            <Card icon={<Sparkles size={18}/>} title="Visual" className="editor-section">
                <div className="swatch-grid">
                    <ColorField label="Background" value={style.backgroundColor || '#1a1a22'} onChange={(value) => onUpdateStyle('backgroundColor', value)}/>
                    <ColorField label="Text" value={style.textColor || '#ffffff'} onChange={(value) => onUpdateStyle('textColor', value)}/>
                    <ColorField label="Accent" value={style.accentColor || '#9146ff'} onChange={(value) => onUpdateStyle('accentColor', value)}/>
                </div>
            </Card>

            <div className="two-up">
                <Card icon={<Play size={18}/>} title="Motion" className="editor-section">
                    <div className="control-grid">
                        <label className="field">
                            Duration <span>{formatDuration(style.durationMs)}</span>
                            <input type="range" min={1500} max={20000} step={250} value={style.durationMs} onChange={(e) => onUpdateStyle('durationMs', Number(e.target.value))}/>
                        </label>
                        <label className="field">
                            Animation
                            <select value={style.animation || 'pop'} onChange={(e) => onUpdateStyle('animation', e.target.value)}>
                                <option value="pop">Pop</option>
                                <option value="slide">Slide</option>
                                <option value="snap">Snap</option>
                            </select>
                        </label>
                    </div>
                </Card>
                <Card icon={<Volume2 size={18}/>} title="Sound & Confetti" className="editor-section">
                    <div className="control-grid">
                        <label className="field">
                            Volume <span>{Math.round((style.volume || 0) * 100)}%</span>
                            <input type="range" min={0} max={1} step={0.05} value={style.volume} onChange={(e) => onUpdateStyle('volume', Number(e.target.value))}/>
                        </label>
                        <label className="field">
                            Confetti
                            <select value={style.confettiMode || 'user'} onChange={(e) => onUpdateStyle('confettiMode', e.target.value)}>
                                <option value="user">User color</option>
                                <option value="accent">Accent</option>
                            </select>
                        </label>
                        <Toggle label="Show confetti" checked={style.confettiEnabled} onChange={(v) => onUpdateStyle('confettiEnabled', v)}/>
                    </div>
                </Card>
            </div>

            <Card icon={<Image size={18}/>} title="Assets" className="editor-section">
                <div className="asset-grid">
                    <AssetSlot icon={<Image size={18}/>} label="Alert image" asset={imageAsset} fallback="Uses Twitch reward image" onImport={() => onImportAsset('image')} onClear={() => onClearAsset('imageAssetId')} disabled={busy}/>
                    <AssetSlot icon={<Music size={18}/>} label="Alert sound" asset={audioAsset} fallback="No custom sound" onImport={() => onImportAsset('sound')} onClear={() => onClearAsset('soundAssetId')} disabled={busy}/>
                </div>
            </Card>
        </div>
    );
}

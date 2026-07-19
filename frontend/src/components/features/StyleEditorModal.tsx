import {Play, Save, Wand2} from 'lucide-react';
import {Modal} from '../primitives/Modal';
import {Button} from '../primitives/Button';
import {StyleBuilder} from './StyleBuilder';
import {PreviewDock} from './PreviewDock';
import {domain} from '../../../wailsjs/go/models';
import {Field} from '../../hooks/useAppState';

export function StyleEditorModal({open, title, style, imageAsset, audioAsset, overlayUrl, lastAlert, onUpdateStyle, onImportAsset, onClearAsset, onTest, onSave, onClose, busy, isDirty}: {
    open: boolean;
    title: string;
    style: domain.AlertStyle | null;
    imageAsset?: domain.Asset;
    audioAsset?: domain.Asset;
    overlayUrl: string;
    lastAlert: domain.AlertEvent | null;
    onUpdateStyle: (field: Field, value: string | number | boolean) => void;
    onImportAsset: (kind: 'image' | 'sound') => void;
    onClearAsset: (field: 'imageAssetId' | 'soundAssetId') => void;
    onTest: () => void;
    onSave: () => void;
    onClose: () => void;
    busy: boolean;
    isDirty: boolean;
}) {
    return (
        <Modal open={open} onClose={onClose} title={title} icon={<Wand2 size={18}/>} className="modal--editor">
            {open && style && (
                <>
                    <div className="editor-modal-body">
                        <StyleBuilder
                            style={style}
                            imageAsset={imageAsset}
                            audioAsset={audioAsset}
                            onUpdateStyle={onUpdateStyle}
                            onImportAsset={onImportAsset}
                            onClearAsset={onClearAsset}
                            busy={busy}
                        />
                        <div className="editor-modal-preview">
                            <Button variant="primary" icon={<Play size={16}/>} onClick={onTest} disabled={busy}>Test alert</Button>
                            <PreviewDock variant="modal" overlayUrl={overlayUrl} lastAlert={lastAlert}/>
                        </div>
                    </div>
                    <div className="editor-modal-footer">
                        <Button variant={isDirty ? 'primary' : 'ghost'} icon={<Save size={16}/>} onClick={onSave} disabled={busy || !isDirty}>
                            {isDirty ? 'Save changes' : 'Saved'}
                        </Button>
                    </div>
                </>
            )}
        </Modal>
    );
}

import {Check, Clipboard, ExternalLink, RadioTower} from 'lucide-react';
import {Modal} from '../primitives/Modal';
import {Button} from '../primitives/Button';
import {domain} from '../../../wailsjs/go/models';

export function DeviceAuthModal({device, onClose, onOpenVerification, onCopyDeviceCode, onPollAuth, busy}: {
    device: domain.DeviceAuthSession | null;
    onClose: () => void;
    onOpenVerification: () => void;
    onCopyDeviceCode: () => void;
    onPollAuth: () => void;
    busy: boolean;
}) {
    return (
        <Modal open={device !== null} onClose={onClose} title="Connect Twitch" icon={<RadioTower size={18}/>} className="modal--device-auth">
            {device && (
                <div className="verification-card">
                    <span>Enter this code on Twitch</span>
                    <strong>{device.userCode}</strong>
                    <div className="actions">
                        <Button icon={<ExternalLink size={15}/>} onClick={onOpenVerification}>Open Twitch</Button>
                        <Button icon={<Clipboard size={15}/>} onClick={onCopyDeviceCode}>Copy</Button>
                        <Button variant="primary" icon={<Check size={15}/>} onClick={onPollAuth} disabled={busy}>Poll</Button>
                    </div>
                </div>
            )}
        </Modal>
    );
}

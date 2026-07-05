import {ReactNode, useEffect, useId, useRef} from 'react';
import {X} from 'lucide-react';
import {IconButton} from './IconButton';
import {cx} from '../../lib/cx';

export interface ModalProps {
    open: boolean;
    onClose: () => void;
    title: string;
    icon?: ReactNode;
    className?: string;
    children?: ReactNode;
}

/**
 * Built on the native <dialog> element: showModal()/close() give us focus
 * capture-and-restore, Esc-to-close, and top-layer stacking for free, so
 * multiple Modals can be open at once (each a sibling <dialog>, never nested)
 * without any hand-rolled focus trap or portal.
 */
export function Modal({open, onClose, title, icon, className, children}: ModalProps) {
    const ref = useRef<HTMLDialogElement>(null);
    const titleId = useId();

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;
        if (open && !dialog.open) dialog.showModal();
        else if (!open && dialog.open) dialog.close();
    }, [open]);

    useEffect(() => {
        const dialog = ref.current;
        if (!dialog) return;
        const handleClose = () => onClose();
        dialog.addEventListener('close', handleClose);
        return () => dialog.removeEventListener('close', handleClose);
    }, [onClose]);

    return (
        <dialog
            ref={ref}
            className={cx('modal', className)}
            aria-labelledby={titleId}
            onClick={(e) => {
                if (e.target === ref.current) onClose();
            }}
        >
            <div className="modal-card">
                <div className="modal-head">
                    <div className="modal-title">
                        {icon}
                        <h2 id={titleId}>{title}</h2>
                    </div>
                    <IconButton icon={<X size={18}/>} aria-label={`Close ${title}`} onClick={onClose}/>
                </div>
                <div className="modal-content">{children}</div>
            </div>
        </dialog>
    );
}

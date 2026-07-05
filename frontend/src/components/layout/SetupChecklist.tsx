import {Check, ChevronRight} from 'lucide-react';
import {cx} from '../../lib/cx';

export interface SetupStep {
    label: string;
    done: boolean;
}

export function SetupChecklist({steps, onOpenSettings}: { steps: SetupStep[]; onOpenSettings: () => void }) {
    if (steps.every((step) => step.done)) return null;

    return (
        <button className="setup-banner" onClick={onOpenSettings} aria-label="Finish setup — open settings">
            <span className="kicker">Finish setup</span>
            <div className="checklist">
                {steps.map((step) => (
                    <span key={step.label} className={cx('step', step.done && 'is-done')}>
                        {step.done ? <Check size={14}/> : <i className="step-dot" aria-hidden="true"/>}
                        {step.label}
                    </span>
                ))}
            </div>
            <ChevronRight size={16} aria-hidden="true"/>
        </button>
    );
}

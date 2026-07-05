export function Toggle({label, checked, onChange, disabled}: {
    label: string;
    checked: boolean;
    onChange: (value: boolean) => void;
    disabled?: boolean;
}) {
    return (
        <label className="toggle">
            <input type="checkbox" checked={checked} disabled={disabled} onChange={(e) => onChange(e.target.checked)}/>
            <span>{label}</span>
        </label>
    );
}

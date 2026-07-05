import {useEffect, useState} from 'react';
import {cx} from '../../lib/cx';

const HEX_PATTERN = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i;

export function ColorField({label, value, onChange}: {
    label: string;
    value: string;
    onChange: (value: string) => void;
}) {
    const [text, setText] = useState(value);

    useEffect(() => setText(value), [value]);

    const valid = HEX_PATTERN.test(text);

    function handleTextChange(next: string) {
        setText(next);
        if (HEX_PATTERN.test(next)) onChange(next);
    }

    return (
        <label className="color-field">
            <span className="field-label">{label}</span>
            <div className={cx('color-field-control', !valid && 'is-invalid')}>
                <input
                    type="color"
                    aria-label={`${label} color swatch`}
                    value={valid ? text : value}
                    onChange={(e) => handleTextChange(e.target.value)}
                />
                <input
                    type="text"
                    className="color-field-hex"
                    aria-label={`${label} hex value`}
                    value={text}
                    spellCheck={false}
                    maxLength={7}
                    onChange={(e) => handleTextChange(e.target.value)}
                />
            </div>
        </label>
    );
}

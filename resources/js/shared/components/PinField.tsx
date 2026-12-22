import { useRef } from 'react';
import type { ClipboardEvent, KeyboardEvent } from 'react';

const PIN_LENGTH = 6;

type PinFieldProps = {
    value: string;
    onChange: (value: string) => void;
    disabled?: boolean;
    autoFocus?: boolean;
    describedBy?: string;
};

export default function PinField({ value, onChange, disabled = false, autoFocus = false, describedBy }: PinFieldProps) {
    const inputs = useRef<Array<HTMLInputElement | null>>([]);
    const digits = value.padEnd(PIN_LENGTH, ' ').slice(0, PIN_LENGTH).split('');

    function focusAt(index: number) {
        inputs.current[Math.max(0, Math.min(PIN_LENGTH - 1, index))]?.focus();
    }

    function writeDigit(index: number, raw: string) {
        const digit = raw.replace(/\D/g, '').slice(-1);
        const next = digits.map((current) => (current === ' ' ? '' : current));

        next[index] = digit;
        onChange(next.join('').slice(0, PIN_LENGTH));

        if (digit !== '') {
            focusAt(index + 1);
        }
    }

    function handleKeydown(index: number, event: KeyboardEvent<HTMLInputElement>) {
        if (event.key === 'Backspace' && digits[index] === ' ') {
            focusAt(index - 1);
        }
        if (event.key === 'ArrowLeft') {
            focusAt(index - 1);
        }
        if (event.key === 'ArrowRight') {
            focusAt(index + 1);
        }
    }

    function handlePaste(event: ClipboardEvent<HTMLInputElement>) {
        const pasted = event.clipboardData.getData('text').replace(/\D/g, '').slice(0, PIN_LENGTH);

        if (pasted === '') {
            return;
        }

        event.preventDefault();
        onChange(pasted);
        focusAt(pasted.length);
    }

    return (
        <div aria-describedby={describedBy} className="flex items-center gap-2.5">
            {Array.from({ length: PIN_LENGTH }, (_, index) => (
                <input
                    aria-label={`Digit PIN ${index + 1}`}
                    autoFocus={autoFocus && index === 0}
                    className="w-11 h-12 rounded-lg border border-outline-variant bg-surface-container-lowest text-center font-headline-sm text-headline-sm text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 disabled:opacity-60"
                    disabled={disabled}
                    inputMode="numeric"
                    key={index}
                    maxLength={1}
                    ref={(element) => {
                        inputs.current[index] = element;
                    }}
                    type="password"
                    value={digits[index] === ' ' ? '' : digits[index]}
                    onChange={(event) => writeDigit(index, event.target.value)}
                    onFocus={(event) => event.target.select()}
                    onKeyDown={(event) => handleKeydown(index, event)}
                    onPaste={handlePaste}
                />
            ))}
        </div>
    );
}

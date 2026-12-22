const keys = ['1', '2', '3', '4', '5', '6', '7', '8', '9'];

type PinKeypadProps = {
    disabled?: boolean;
    onDigit: (digit: string) => void;
    onBackspace: () => void;
    onSubmit: () => void;
};

export default function PinKeypad({ disabled = false, onDigit, onBackspace, onSubmit }: PinKeypadProps) {
    const digitClass =
        'h-14 rounded-lg bg-surface-container-low/70 border border-outline-variant/60 font-headline-sm text-headline-sm text-on-surface hover:bg-primary-fixed/40 hover:border-primary-fixed-dim active:scale-95 transition-all duration-150 flex items-center justify-center disabled:opacity-60 disabled:active:scale-100';

    return (
        <div aria-label="Papan Tombol PIN" className="w-full grid grid-cols-3 gap-3" role="group">
            {keys.map((key) => (
                <button className={digitClass} disabled={disabled} key={key} type="button" onClick={() => onDigit(key)}>
                    {key}
                </button>
            ))}
            <button
                aria-label="Hapus"
                className="h-14 rounded-lg bg-surface-container-low/40 border border-outline-variant/50 text-on-surface-variant hover:bg-primary-fixed/40 hover:text-on-surface active:scale-95 transition-all duration-150 flex items-center justify-center disabled:opacity-60 disabled:active:scale-100"
                disabled={disabled}
                title="Hapus"
                type="button"
                onClick={onBackspace}
            >
                <span className="material-symbols-outlined text-[22px]">backspace</span>
            </button>
            <button className={digitClass} disabled={disabled} type="button" onClick={() => onDigit('0')}>
                0
            </button>
            <button
                aria-label="Masuk"
                className="h-14 rounded-lg bg-primary-container text-on-primary hover:bg-primary active:scale-95 transition-all duration-150 flex items-center justify-center shadow-sm disabled:opacity-60 disabled:active:scale-100"
                disabled={disabled}
                title="Masuk"
                type="button"
                onClick={onSubmit}
            >
                <span className="material-symbols-outlined text-[24px]">check</span>
            </button>
        </div>
    );
}

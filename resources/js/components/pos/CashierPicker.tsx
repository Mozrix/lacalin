import type { TerminalCashier } from '@/shared/lib/types';

type CashierPickerProps = {
    cashiers: TerminalCashier[];
    selectedId: string | null;
    disabled?: boolean;
    onSelect: (cashierId: string) => void;
};

function initials(fullName: string): string {
    return fullName
        .split(' ')
        .filter((part) => part !== '')
        .slice(0, 2)
        .map((part) => part.charAt(0))
        .join('')
        .toUpperCase();
}

export default function CashierPicker({ cashiers, selectedId, disabled = false, onSelect }: CashierPickerProps) {
    if (cashiers.length === 0) {
        return (
            <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                Belum ada kasir aktif. Minta pemilik usaha menambahkan akun kasir.
            </p>
        );
    }

    return (
        <ul aria-label="Daftar kasir aktif" className="w-full flex flex-col gap-2.5">
            {cashiers.map((cashier) => {
                const selected = cashier.id === selectedId;

                return (
                    <li key={cashier.id}>
                        <button
                            aria-pressed={selected}
                            className={`w-full flex items-center gap-3 px-3.5 py-3 rounded-lg border text-left transition-all duration-150 active:scale-[0.99] disabled:opacity-60 ${
                                selected
                                    ? 'border-primary-container bg-primary-fixed/50'
                                    : 'border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low'
                            }`}
                            disabled={disabled}
                            type="button"
                            onClick={() => onSelect(cashier.id)}
                        >
                            <span className="w-9 h-9 rounded-full bg-primary-fixed text-on-primary-fixed flex items-center justify-center font-label-lg text-label-lg font-semibold shrink-0">
                                {initials(cashier.full_name)}
                            </span>
                            <span className="min-w-0 flex-1">
                                <span className="block font-body-md text-body-md font-semibold text-on-surface truncate">
                                    {cashier.full_name}
                                </span>
                                <span className="block font-label-md text-label-md text-on-surface-variant tabular-nums">
                                    {cashier.cashier_code ?? 'Tanpa kode'}
                                </span>
                            </span>
                            <span className="material-symbols-outlined text-primary-container text-[20px]">
                                {selected ? 'check_circle' : 'chevron_right'}
                            </span>
                        </button>
                    </li>
                );
            })}
        </ul>
    );
}

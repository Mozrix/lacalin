import type { Cashier } from '@/shared/lib/types';

type CashierRowProps = {
    cashier: Cashier;
    busy: boolean;
    onEdit: () => void;
    onResetPin: () => void;
    onDelete: () => void;
    onToggleActive: () => void;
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

export default function CashierRow({ cashier, busy, onEdit, onResetPin, onDelete, onToggleActive }: CashierRowProps) {
    const locked = cashier.pin_status === 'LOCKED';
    const avatarClass = cashier.is_active
        ? 'bg-primary-fixed text-on-primary-fixed'
        : 'bg-surface-container-high text-on-surface-variant';
    const toggleClass = cashier.is_active ? 'bg-primary-container' : 'bg-surface-container-highest';
    const dotClass = cashier.is_active ? 'translate-x-4' : 'translate-x-0';

    return (
        <tr className="hover:bg-surface-container-low/50 transition-colors duration-150">
            <td className="px-6 py-4">
                <div className="flex items-center gap-3">
                    <div
                        className={`w-9 h-9 rounded-full flex items-center justify-center font-label-lg text-label-lg font-semibold shrink-0 ${avatarClass}`}
                    >
                        {initials(cashier.full_name)}
                    </div>
                    <div>
                        <p className="font-body-md text-body-md font-semibold text-on-surface">{cashier.full_name}</p>
                        <p className="font-label-md text-label-md text-on-surface-variant tabular-nums">
                            {cashier.cashier_code ?? 'Tanpa kode'}
                        </p>
                    </div>
                </div>
            </td>
            <td className="px-6 py-4">
                {locked ? (
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-tertiary-fixed text-on-tertiary-fixed-variant font-label-md text-label-md">
                        <span className="material-symbols-outlined text-[14px]">warning</span>
                        <span>PIN Terkunci (5x Salah)</span>
                    </span>
                ) : (
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-primary-container text-on-primary font-label-md text-label-md">
                        <span className="material-symbols-outlined text-[14px]">lock</span>
                        <span>PIN 6-Digit Aktif</span>
                    </span>
                )}
            </td>
            <td className="px-6 py-4 font-body-md text-body-md text-on-surface tabular-nums">
                {cashier.transactions_today} transaksi
            </td>
            <td className="px-6 py-4">
                <button
                    aria-checked={cashier.is_active}
                    aria-label={`Status akun ${cashier.full_name}`}
                    className="inline-flex items-center gap-2.5 cursor-pointer disabled:cursor-wait disabled:opacity-60"
                    disabled={busy}
                    role="switch"
                    type="button"
                    onClick={onToggleActive}
                >
                    <span className={`w-9 h-5 rounded-full relative transition-colors duration-200 ${toggleClass}`}>
                        <span
                            className={`absolute top-0.5 left-0.5 w-4 h-4 rounded-full bg-on-primary transition-transform duration-200 ${dotClass}`}
                        ></span>
                    </span>
                    <span
                        className={`font-label-md text-label-md font-medium ${
                            cashier.is_active ? 'text-primary-container' : 'text-on-surface-variant'
                        }`}
                    >
                        {cashier.is_active ? 'Aktif' : 'Nonaktif'}
                    </span>
                </button>
            </td>
            <td className="px-6 py-4 text-right">
                <div className="inline-flex items-center justify-end gap-2">
                    <button
                        className={`px-3 py-1.5 rounded-lg font-label-md text-label-md transition-colors duration-150 disabled:opacity-60 ${
                            locked
                                ? 'bg-secondary text-on-secondary hover:bg-on-secondary-container'
                                : 'border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface'
                        }`}
                        disabled={busy}
                        type="button"
                        onClick={onResetPin}
                    >
                        {locked ? 'Buka Kunci & Reset PIN' : 'Reset PIN'}
                    </button>
                    <button
                        className="px-3 py-1.5 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-md text-label-md transition-colors duration-150 disabled:opacity-60"
                        disabled={busy}
                        type="button"
                        onClick={onEdit}
                    >
                        Edit
                    </button>
                    <button
                        aria-label={`Hapus ${cashier.full_name}`}
                        className="p-1.5 rounded-lg text-error hover:bg-error-container/50 transition-colors duration-150 disabled:opacity-60"
                        disabled={busy}
                        title="Hapus"
                        type="button"
                        onClick={onDelete}
                    >
                        <span className="material-symbols-outlined text-[18px]">delete</span>
                    </button>
                </div>
            </td>
        </tr>
    );
}

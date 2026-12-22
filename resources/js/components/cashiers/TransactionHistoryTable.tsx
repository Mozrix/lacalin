import type { CashierTransaction } from '@/shared/lib/types';
import { channelLabel, formatClock, formatDecimalRupiah } from '@/shared/lib/format';

type TransactionHistoryTableProps = {
    transactions: CashierTransaction[];
    selectedId: string | null;
    onSelect: (transaction: CashierTransaction) => void;
};

const paymentLabel: Record<CashierTransaction['payment_method'], string> = {
    CASH: 'Tunai',
    QRIS: 'QRIS',
    DEBIT: 'Debit',
    TRANSFER: 'Transfer',
    OTHER: 'Lainnya',
};

const statusLabel: Record<CashierTransaction['status'], string> = {
    COMPLETED: 'Selesai',
    CANCELLED: 'Dibatalkan',
    NEEDS_MAPPING: 'Perlu Mapping',
};

function statusClass(status: CashierTransaction['status']): string {
    if (status === 'CANCELLED') {
        return 'bg-error-container text-on-error-container';
    }
    if (status === 'NEEDS_MAPPING') {
        return 'bg-tertiary-fixed text-on-tertiary-fixed-variant';
    }

    return 'bg-primary-fixed text-on-primary-fixed';
}

export default function TransactionHistoryTable({ transactions, selectedId, onSelect }: TransactionHistoryTableProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl overflow-hidden shadow-sm">
            <div className="px-6 py-4 border-b border-outline-variant flex items-center justify-between gap-3 bg-surface-container-low">
                <h2 className="font-title-md text-title-md text-on-surface">Transaksi Shift Ini</h2>
                <span className="font-label-md text-label-md text-on-surface-variant">{transactions.length} struk</span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Waktu &amp; No. Invoice
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Layanan
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Pembayaran
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Total Bayar
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Status &amp; Struk
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {transactions.map((transaction) => {
                            const isSelected = transaction.id === selectedId;

                            return (
                                <tr
                                    aria-selected={isSelected}
                                    className={`cursor-pointer transition-colors ${
                                        isSelected ? 'bg-primary-fixed/30' : 'hover:bg-surface-container-low/60'
                                    }`}
                                    key={transaction.id}
                                    onClick={() => onSelect(transaction)}
                                >
                                    <td className="py-4 px-4 whitespace-nowrap">
                                        <div className="font-body-md text-body-md font-medium text-on-surface tabular-nums">
                                            {formatClock(transaction.ordered_at)} • {transaction.order_number}
                                        </div>
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap">
                                        <span className="inline-flex items-center px-2.5 py-1 rounded-lg bg-surface-container-high text-on-surface-variant font-label-md text-label-md">
                                            {channelLabel(transaction.channel)}
                                            {transaction.service_identifier
                                                ? ` • ${transaction.service_identifier}`
                                                : ''}
                                        </span>
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap font-body-md text-body-md text-on-surface-variant">
                                        {paymentLabel[transaction.payment_method]}
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right font-body-md text-body-md font-semibold text-on-surface tabular-nums">
                                        {formatDecimalRupiah(transaction.total_amount)}
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right">
                                        <div className="inline-flex items-center justify-end gap-2">
                                            <span
                                                className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md ${statusClass(transaction.status)}`}
                                            >
                                                {statusLabel[transaction.status]}
                                            </span>
                                            <button
                                                aria-label={`Lihat struk ${transaction.order_number}`}
                                                className="inline-flex items-center justify-center w-8 h-8 rounded-lg border border-outline-variant bg-surface-container-lowest text-on-surface hover:bg-surface-container-low active:scale-95 transition-all"
                                                type="button"
                                                onClick={(event) => {
                                                    event.stopPropagation();
                                                    onSelect(transaction);
                                                }}
                                            >
                                                <span className="material-symbols-outlined text-[16px]">
                                                    receipt_long
                                                </span>
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            );
                        })}
                        {transactions.length === 0 && (
                            <tr>
                                <td
                                    className="py-8 px-4 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={5}
                                >
                                    Belum ada transaksi pada shift ini.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

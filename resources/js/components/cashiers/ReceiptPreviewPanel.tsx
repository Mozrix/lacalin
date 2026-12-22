import type { CashierTransaction } from '@/shared/lib/types';
import { channelLabel, formatClock, toNumber } from '@/shared/lib/format';

type ReceiptPreviewPanelProps = {
    transaction: CashierTransaction | null;
    businessName: string;
    cashierName: string;
};

function money(value: number): string {
    return Math.round(value).toLocaleString('id-ID');
}

const statusNote: Record<CashierTransaction['status'], string | null> = {
    COMPLETED: null,
    CANCELLED: 'DIBATALKAN',
    NEEDS_MAPPING: 'PERLU MAPPING',
};

export default function ReceiptPreviewPanel({ transaction, businessName, cashierName }: ReceiptPreviewPanelProps) {
    if (transaction === null) {
        return (
            <aside className="bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm">
                <h2 className="font-title-md text-title-md text-on-surface">Pratinjau Struk</h2>
                <p className="font-body-sm text-body-sm text-on-surface-variant mt-2">
                    Pilih salah satu transaksi untuk melihat rincian struk dan mencetaknya ulang.
                </p>
            </aside>
        );
    }

    const gross = toNumber(transaction.gross_amount);
    const tax = toNumber(transaction.tax_amount);
    const total = toNumber(transaction.total_amount);
    const cashReceived = transaction.cash_received === null ? null : toNumber(transaction.cash_received);
    const note = statusNote[transaction.status];

    return (
        <aside className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-5 py-4 border-b border-outline-variant flex items-center justify-between gap-2">
                <h2 className="font-title-md text-title-md text-on-surface">Pratinjau Struk</h2>
                <button
                    className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-primary-container text-on-primary font-label-md text-label-md hover:bg-primary transition-colors active:scale-95"
                    type="button"
                    onClick={() => window.print()}
                >
                    <span className="material-symbols-outlined text-[16px]">print</span>
                    Cetak Ulang
                </button>
            </div>
            <div className="p-5 bg-surface-container-low flex justify-center">
                <div className="receipt-print-area w-full bg-surface-container-lowest border border-outline-variant rounded-lg p-4 font-mono-receipt text-[12px] leading-relaxed text-on-surface">
                    <div className="text-center pb-2 border-b border-dashed border-outline-variant">
                        <p className="font-bold text-[13px] tracking-tight">{businessName.toUpperCase()}</p>
                        <p className="text-[11px] text-on-surface-variant mt-0.5">
                            No: {transaction.order_number} • {channelLabel(transaction.channel)}
                            {transaction.service_identifier ? ` • ${transaction.service_identifier}` : ''}
                        </p>
                        <p className="text-[11px] text-on-surface-variant">
                            {formatClock(transaction.ordered_at)} • Kasir: {cashierName}
                        </p>
                        {note !== null && <p className="text-[11px] font-bold mt-1">{note}</p>}
                    </div>
                    <div className="py-2 border-b border-dashed border-outline-variant space-y-1">
                        {transaction.items.map((item, index) => (
                            <div className="flex justify-between gap-3 tabular-nums" key={`${item.name}-${index}`}>
                                <span>
                                    {item.quantity}x {item.name}
                                </span>
                                <span>{money(toNumber(item.unit_price) * item.quantity)}</span>
                            </div>
                        ))}
                        {transaction.items.length === 0 && (
                            <p className="text-center text-[11px] text-on-surface-variant">Tidak ada rincian item.</p>
                        )}
                    </div>
                    <div className="py-2 border-b border-dashed border-outline-variant space-y-1">
                        <div className="flex justify-between text-on-surface-variant tabular-nums">
                            <span>Subtotal</span>
                            <span>{money(gross)}</span>
                        </div>
                        <div className="flex justify-between text-on-surface-variant tabular-nums">
                            <span>PB1</span>
                            <span>{money(tax)}</span>
                        </div>
                        <div className="flex justify-between font-bold text-[13px] pt-1 tabular-nums">
                            <span>TOTAL</span>
                            <span>{money(total)}</span>
                        </div>
                        {cashReceived !== null && (
                            <>
                                <div className="flex justify-between text-on-surface-variant tabular-nums pt-1">
                                    <span>Tunai</span>
                                    <span>{money(cashReceived)}</span>
                                </div>
                                <div className="flex justify-between text-on-surface-variant tabular-nums">
                                    <span>Kembalian</span>
                                    <span>{money(cashReceived - total)}</span>
                                </div>
                            </>
                        )}
                    </div>
                    <div className="pt-2 text-center text-[11px] text-on-surface-variant">
                        <p>Terima Kasih • Powered by Larisa</p>
                    </div>
                </div>
            </div>
        </aside>
    );
}

import { toNumber } from '@/shared/lib/format';
import type { Order } from '@/shared/lib/types';

export type ReceiptLine = {
    name: string;
    qty: number;
    unitPrice: number;
};

export type ShownReceipt = { order: Order; lines: ReceiptLine[] };

type ReceiptPaperProps = {
    receipt: ShownReceipt;
    businessName: string;
    cashierName: string;
    reference: string;
};

// ReceiptPaper renders the thermal 58mm receipt: the print area the @media print
// rules isolate, plus the paper header, item lines, and totals.
export default function ReceiptPaper({ receipt, businessName, cashierName, reference }: ReceiptPaperProps) {
    const subtotal = toNumber(receipt.order.gross_amount);
    const tax = toNumber(receipt.order.tax_amount);
    const total = subtotal + tax;

    return (
        <div className="receipt-print-area w-full bg-surface-container-lowest border border-outline-variant rounded-lg p-4 shadow-sm font-mono-receipt text-[12px] leading-relaxed text-on-surface">
            <div className="text-center pb-2 border-b border-dashed border-outline-variant">
                <p className="font-bold text-[13px] tracking-tight">{businessName.toUpperCase()}</p>
                <p className="text-[11px] text-on-surface-variant mt-0.5">
                    No: {receipt.order.order_number} • {reference} • Kasir: {cashierName}
                </p>
            </div>
            <div className="py-2 border-b border-dashed border-outline-variant space-y-1">
                {receipt.lines.map((line) => (
                    <div className="flex justify-between tabular-nums" key={line.name}>
                        <span>
                            {line.qty}x {line.name}
                        </span>
                        <span>{(line.unitPrice * line.qty).toLocaleString('id-ID')}</span>
                    </div>
                ))}
            </div>
            <div className="py-2 border-b border-dashed border-outline-variant space-y-1">
                <div className="flex justify-between text-on-surface-variant tabular-nums">
                    <span>Subtotal</span>
                    <span>{subtotal.toLocaleString('id-ID')}</span>
                </div>
                <div className="flex justify-between text-on-surface-variant tabular-nums">
                    <span>PB1</span>
                    <span>{tax.toLocaleString('id-ID')}</span>
                </div>
                <div className="flex justify-between font-bold text-[13px] pt-1 tabular-nums">
                    <span>TOTAL</span>
                    <span>{total.toLocaleString('id-ID')}</span>
                </div>
            </div>
            <div className="pt-2 text-center text-[11px] text-on-surface-variant">
                <p>Terima Kasih • Powered by Larisa</p>
            </div>
        </div>
    );
}

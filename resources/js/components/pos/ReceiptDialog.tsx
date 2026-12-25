import { useCallback, useEffect } from 'react';
import { flushSync } from 'react-dom';

import ReceiptPaper from '@/components/pos/ReceiptPaper';
import type { ShownReceipt } from '@/components/pos/ReceiptPaper';

type ReceiptDialogProps = {
    receipt: ShownReceipt;
    businessName: string;
    cashierName: string;
    reference: string;
    onClose: () => void;
};

// ReceiptDialog is the paid receipt on a blurred backdrop, so the counter behind
// it stays hidden from the customer. X, Tutup, Esc, and the backdrop all close
// it, and printing drops the dialog first so only the paper reaches the printer.
export default function ReceiptDialog({ receipt, businessName, cashierName, reference, onClose }: ReceiptDialogProps) {
    useEffect(() => {
        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                flushSync(onClose);
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [onClose]);

    const printReceipt = useCallback(() => {
        flushSync(onClose);
        window.print();
    }, [onClose]);

    return (
        <div
            aria-modal="true"
            className="fixed inset-0 z-[70] flex items-center justify-center bg-on-surface/40 backdrop-blur-md p-4"
            role="dialog"
            onClick={onClose}
        >
            <div
                className="w-[360px] bg-surface-container-lowest rounded-xl border border-outline-variant shadow-2xl overflow-hidden flex flex-col"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="px-6 py-4 border-b border-outline-variant flex items-center justify-between bg-surface-container-lowest">
                    <h2 className="font-title-md text-title-md text-on-surface">Struk Pembayaran (58mm)</h2>
                    <button
                        aria-label="Tutup pratinjau struk"
                        className="text-on-surface-variant hover:text-on-surface rounded-lg p-1 transition-colors"
                        type="button"
                        onClick={onClose}
                    >
                        <span className="material-symbols-outlined text-[20px]">close</span>
                    </button>
                </div>
                <div className="p-6 bg-surface-container-low flex justify-center">
                    <ReceiptPaper
                        businessName={businessName}
                        cashierName={cashierName}
                        receipt={receipt}
                        reference={reference}
                    />
                </div>
                <div className="px-6 py-4 border-t border-outline-variant bg-surface-container-lowest flex items-center justify-end gap-2">
                    <button
                        className="px-4 py-2 rounded-lg text-primary-container hover:bg-primary-fixed/40 font-label-lg text-label-lg font-medium transition-all"
                        type="button"
                        onClick={onClose}
                    >
                        Tutup
                    </button>
                    <button
                        className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg font-medium transition-all flex items-center gap-1.5"
                        type="button"
                        onClick={printReceipt}
                    >
                        <span className="material-symbols-outlined text-[18px]">print</span>
                        Cetak Struk
                    </button>
                </div>
            </div>
        </div>
    );
}

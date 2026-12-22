import { useMemo, useState } from 'react';
import { usePage } from '@inertiajs/react';

import CashierLayout from '@/app/layouts/CashierLayout';
import ReceiptPreviewPanel from '@/components/cashiers/ReceiptPreviewPanel';
import TransactionHistoryTable from '@/components/cashiers/TransactionHistoryTable';
import { formatClock, formatDecimalRupiah } from '@/shared/lib/format';
import type { CashierTransaction, PageProps, ShiftSummary } from '@/shared/lib/types';

type Props = {
    shift: ShiftSummary;
    transactions: CashierTransaction[];
};

export default function TransactionHistory({ shift, transactions }: Props) {
    const account = usePage<PageProps>().props.auth ?? null;
    const businessName = account?.tenant.business_name ?? 'Toko Anda';
    const cashierName = account?.user.full_name ?? 'Kasir';
    const [selectedId, setSelectedId] = useState<string | null>(transactions[0]?.id ?? null);
    const selected = useMemo(
        () => transactions.find((transaction) => transaction.id === selectedId) ?? null,
        [transactions, selectedId],
    );

    const summaryCards = [
        {
            label: 'Total Struk Shift',
            value: String(shift.total_count),
            hint: `${shift.cancelled_count} transaksi dibatalkan`,
        },
        { label: 'Tunai di Laci', value: formatDecimalRupiah(shift.cash_total), hint: 'Pembayaran tunai' },
        { label: 'Non-Tunai', value: formatDecimalRupiah(shift.non_cash_total), hint: 'QRIS, debit, transfer' },
        {
            label: 'Shift Dimulai',
            value: shift.started_at === null ? '—' : formatClock(shift.started_at),
            hint: 'Berdasarkan struk pertama hari ini',
        },
    ];

    return (
        <CashierLayout
            active="riwayat"
            section="Riwayat"
            title="Riwayat Transaksi Kasir"
            subtitle="Hanya transaksi yang Anda catat pada shift ini."
        >
            <div>
                <h1 className="font-headline-lg text-headline-lg text-on-surface">Riwayat Transaksi Shift</h1>
                <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                    {transactions.length} transaksi tersimpan pada shift ini.
                </p>
            </div>
            <section aria-label="Ringkasan Shift" className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-5">
                {summaryCards.map((card) => (
                    <div
                        className="bg-surface-container-lowest border border-outline-variant rounded-xl p-5 shadow-sm"
                        key={card.label}
                    >
                        <p className="font-label-md text-label-md text-on-surface-variant">{card.label}</p>
                        <p className="my-2 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                            {card.value}
                        </p>
                        <p className="font-body-sm text-body-sm text-on-surface-variant">{card.hint}</p>
                    </div>
                ))}
            </section>
            <div className="grid grid-cols-1 xl:grid-cols-[minmax(0,1fr)_360px] gap-6 items-start">
                <TransactionHistoryTable
                    selectedId={selected?.id ?? null}
                    transactions={transactions}
                    onSelect={(transaction) => setSelectedId(transaction.id)}
                />
                <ReceiptPreviewPanel businessName={businessName} cashierName={cashierName} transaction={selected} />
            </div>
        </CashierLayout>
    );
}

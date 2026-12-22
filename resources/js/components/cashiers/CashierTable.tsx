import type { Cashier } from '@/shared/lib/types';
import CashierRow from './CashierRow';

type CashierTableProps = {
    cashiers: Cashier[];
    loading: boolean;
    busyId: string | null;
    onEdit: (cashier: Cashier) => void;
    onResetPin: (cashier: Cashier) => void;
    onDelete: (cashier: Cashier) => void;
    onToggleActive: (cashier: Cashier) => void;
};

function skeletonRows(): number[] {
    return [0, 1, 2];
}

export default function CashierTable({
    cashiers,
    loading,
    busyId,
    onEdit,
    onResetPin,
    onDelete,
    onToggleActive,
}: CashierTableProps) {
    const transactionsToday = cashiers.reduce((total, cashier) => total + cashier.transactions_today, 0);

    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-6 py-4 border-b border-outline-variant flex flex-col sm:flex-row sm:items-center justify-between gap-3">
                <div>
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">Daftar Akun Kasir Gerai</h2>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        {cashiers.length} akun kasir terdaftar pada gerai ini
                    </p>
                </div>
                <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-surface-container-low text-on-surface-variant font-label-md text-label-md tabular-nums">
                    Total Transaksi Hari Ini: <strong className="text-on-surface">{transactionsToday}</strong>
                </span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            <th className="px-6 py-3 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Nama &amp; Kode Kasir
                            </th>
                            <th className="px-6 py-3 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Keamanan PIN
                            </th>
                            <th className="px-6 py-3 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Transaksi Hari Ini
                            </th>
                            <th className="px-6 py-3 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Status Akun
                            </th>
                            <th className="px-6 py-3 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Aksi
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {loading &&
                            skeletonRows().map((row) => (
                                <tr className="animate-pulse" key={row}>
                                    <td className="px-6 py-4">
                                        <div className="flex items-center gap-3">
                                            <div className="w-9 h-9 rounded-full bg-surface-container-high"></div>
                                            <div className="space-y-1.5">
                                                <div className="h-3 w-32 rounded bg-surface-container-high"></div>
                                                <div className="h-2.5 w-16 rounded bg-surface-container-high"></div>
                                            </div>
                                        </div>
                                    </td>
                                    <td className="px-6 py-4" colSpan={4}>
                                        <div className="h-3 w-40 rounded bg-surface-container-high"></div>
                                    </td>
                                </tr>
                            ))}
                        {!loading && cashiers.length === 0 && (
                            <tr>
                                <td className="px-6 py-10 text-center" colSpan={5}>
                                    <p className="font-body-md text-body-md text-on-surface">
                                        Belum ada akun kasir terdaftar.
                                    </p>
                                    <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">
                                        Gunakan tombol &quot;Tambah Akun Kasir&quot; untuk membuat akun kasir pertama.
                                    </p>
                                </td>
                            </tr>
                        )}
                        {!loading &&
                            cashiers.map((cashier) => (
                                <CashierRow
                                    busy={busyId === cashier.id}
                                    cashier={cashier}
                                    key={cashier.id}
                                    onDelete={() => onDelete(cashier)}
                                    onEdit={() => onEdit(cashier)}
                                    onResetPin={() => onResetPin(cashier)}
                                    onToggleActive={() => onToggleActive(cashier)}
                                />
                            ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

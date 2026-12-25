import { useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import { router, usePage } from '@inertiajs/react';
import type { ResolvedComponent } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import type { Order, OrderFilters, PageProps } from '@/shared/lib/types';
import { channelLabel, formatClock, formatDecimalRupiah, toNumber } from '@/shared/lib/format';

type OrderType = 'dine-in' | 'takeaway';

type Filter = 'all' | OrderType;

type Row = {
    id: string;
    type: OrderType;
    time: string;
    invoice: string;
    serviceLabel: string;
    serviceTone: 'dinein' | 'takeaway';
    gross: number;
    tax: number;
    total: number;
    status: string;
};

type Props = {
    orders: Order[];
    filters: OrderFilters;
};

const channelFilters: Record<Filter, string> = {
    all: '',
    'dine-in': 'DINE_IN',
    takeaway: 'TAKEAWAY',
};

function toRow(order: Order): Row {
    const type: OrderType = order.channel === 'TAKEAWAY' ? 'takeaway' : 'dine-in';
    const gross = toNumber(order.gross_amount);
    const tax = toNumber(order.tax_amount);

    return {
        id: order.id,
        type,
        time: formatClock(order.ordered_at),
        invoice: order.order_number,
        serviceLabel: `${channelLabel(order.channel)}${order.service_identifier ? ` • ${order.service_identifier}` : ''}`,
        serviceTone: type === 'takeaway' ? 'takeaway' : 'dinein',
        gross,
        tax,
        total: gross + tax,
        status: order.status,
    };
}

function activeFilter(channel: string): Filter {
    if (channel === 'TAKEAWAY') {
        return 'takeaway';
    }
    if (channel === 'DINE_IN') {
        return 'dine-in';
    }

    return 'all';
}

const serviceToneClass: Record<Row['serviceTone'], string> = {
    dinein: 'bg-primary-fixed/60 text-on-primary-fixed-variant',
    takeaway: 'bg-surface-container-high text-on-surface-variant',
};

const statusLabel: Record<string, string> = {
    COMPLETED: 'Selesai',
    CANCELLED: 'Dibatalkan',
    NEEDS_MAPPING: 'Perlu Mapping',
    PENDING_PAYMENT: 'Menunggu Pembayaran',
};

const Riwayat: ResolvedComponent = ({ orders, filters }: Props) => {
    const rows = useMemo(() => orders.map(toRow), [orders]);
    const filter = activeFilter(filters.channel);
    const [query, setQuery] = useState(filters.q);
    const [toast, setToast] = useState<string | null>(null);
    const [voiding, setVoiding] = useState<string | null>(null);
    const ojolConnected = usePage<PageProps>().props.auth?.plan.ojol_sync === true;

    // The status filter lives in the URL, so the server sends only the rows the
    // owner asked for and a reload keeps the same view.
    function load(next: { channel: string; q: string }) {
        router.get('/riwayat', next, { preserveState: true, preserveScroll: true });
    }

    const counts = useMemo(
        () => ({
            all: rows.length,
            dinein: rows.filter((order) => order.type === 'dine-in').length,
            takeaway: rows.filter((order) => order.type === 'takeaway').length,
        }),
        [rows],
    );

    const filterTabs: { value: Filter; label: string }[] = [
        { value: 'all', label: `Semua Transaksi (${counts.all})` },
        { value: 'dine-in', label: `Dine-in (${counts.dinein})` },
        { value: 'takeaway', label: `Takeaway (${counts.takeaway})` },
    ];

    const visibleOrders = rows;

    function printReceipt(invoice: string) {
        setToast(`Mengirim struk ${invoice} ke printer termal...`);
    }

    function voidOrder(row: Row) {
        setVoiding(row.id);
        router.post(
            `/riwayat/${row.id}/void`,
            {},
            {
                preserveScroll: true,
                onError: (errors: Record<string, string>) =>
                    setToast(Object.values(errors)[0] ?? 'Pesanan ini tidak dapat dibatalkan.'),
                onFinish: () => setVoiding(null),
            },
        );
    }

    useEffect(() => {
        if (toast === null) {
            return;
        }

        const timer = window.setTimeout(() => setToast(null), 2800);

        return () => window.clearTimeout(timer);
    }, [toast]);

    function exportCsv() {
        const header = ['Waktu', 'Invoice', 'Layanan', 'Subtotal', 'Pajak PB1', 'Total Bayar', 'Status'];
        const rows = visibleOrders.map((order) => [
            order.time,
            order.invoice,
            order.serviceLabel,
            String(order.gross),
            String(order.tax),
            String(order.total),
            statusLabel[order.status] ?? order.status,
        ]);
        const csv = [header, ...rows]
            .map((row) => row.map((cell) => `"${cell.replace(/"/g, '""')}"`).join(','))
            .join('\n');
        const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8;' }));
        const link = document.createElement('a');

        link.href = url;
        link.download = 'riwayat-pesanan.csv';
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        URL.revokeObjectURL(url);
    }

    return (
        <>
            {/* Page Header */}
            <div className="flex flex-col sm:flex-row sm:items-end justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">Riwayat Pesanan</h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        Pantau transaksi internal toko secara real-time.
                    </p>
                </div>
                <div className="flex items-center gap-2">
                    <button
                        className="inline-flex items-center gap-2 px-3.5 py-2 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-label-lg text-label-lg hover:bg-surface-container-low active:scale-95 transition-all"
                        type="button"
                        onClick={exportCsv}
                    >
                        <span className="material-symbols-outlined text-[18px] text-on-surface-variant">download</span>
                        Ekspor CSV
                    </button>
                </div>
            </div>
            {/* Top Summary Strip: Filter Tabs, Date Picker & Search */}
            <div className="flex flex-col lg:flex-row lg:items-center justify-between gap-4 bg-surface-container-lowest p-4 rounded-xl border border-outline-variant shadow-sm">
                {/* Filter Tabs */}
                <div aria-label="Filter Jenis Layanan" className="flex flex-wrap items-center gap-1" role="tablist">
                    {filterTabs.map((tab) => {
                        const isActive = tab.value === filter;

                        return (
                            <button
                                aria-selected={isActive}
                                className={`px-3.5 py-2 rounded-lg font-label-lg text-label-lg transition-all ${
                                    isActive
                                        ? 'bg-primary-container text-on-primary'
                                        : 'bg-transparent text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface'
                                }`}
                                key={tab.value}
                                role="tab"
                                type="button"
                                onClick={() => load({ channel: channelFilters[tab.value], q: query })}
                            >
                                {tab.label}
                            </button>
                        );
                    })}
                </div>
                {/* Date Picker & Search Input */}
                <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-2">
                    <div className="relative">
                        <span className="material-symbols-outlined text-on-surface-variant text-[18px] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none">
                            search
                        </span>
                        <input
                            className="w-full sm:w-64 pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-lg font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container transition-all"
                            placeholder="Cari no. invoice... (Enter)"
                            type="text"
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                            onKeyDown={(event) => {
                                if (event.key === 'Enter') {
                                    load({ channel: channelFilters[filter], q: query });
                                }
                            }}
                        />
                    </div>
                </div>
            </div>
            {/* Sync Status Banner — driven by the RBAC ojol_sync capability */}
            {ojolConnected ? (
                <section
                    aria-label="Sinkronisasi Pesanan Online Aktif"
                    className="bg-primary-fixed/35 border border-primary-fixed-dim rounded-xl p-4 md:px-6 flex flex-col md:flex-row md:items-center justify-between gap-4"
                >
                    <div className="flex items-start md:items-center gap-4">
                        <div className="w-10 h-10 rounded-lg bg-primary-container/15 text-primary-container flex items-center justify-center shrink-0">
                            <span className="material-symbols-outlined text-[22px]">sync</span>
                        </div>
                        <p className="font-body-md text-body-md text-on-surface leading-relaxed">
                            <span className="font-semibold text-primary-container">Sinkronisasi Ojol Aktif.</span>{' '}
                            Pesanan GoFood, GrabFood, &amp; ShopeeFood otomatis masuk ke riwayat ini beserta hitungan
                            komisinya.
                        </p>
                    </div>
                    <div className="shrink-0 flex justify-end">
                        <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-primary-container text-on-primary font-label-md text-label-md whitespace-nowrap">
                            <span className="w-2 h-2 rounded-full bg-primary-fixed animate-pulse"></span>
                            Terhubung
                        </span>
                    </div>
                </section>
            ) : (
                <section
                    aria-label="Sinkronisasi Pesanan Online"
                    className="bg-primary-fixed/35 border border-primary-fixed-dim rounded-xl p-4 md:px-6 flex flex-col md:flex-row md:items-center justify-between gap-4"
                >
                    <div className="flex items-start md:items-center gap-4">
                        <div className="w-10 h-10 rounded-lg bg-secondary/10 text-secondary flex items-center justify-center shrink-0">
                            <span className="material-symbols-outlined text-[22px]">sync_alt</span>
                        </div>
                        <p className="font-body-md text-body-md text-on-surface leading-relaxed">
                            Jualan di GoFood, GrabFood, atau ShopeeFood? Gabungkan riwayat pesanan online &amp; hitung
                            potongan komisi otomatis dengan{' '}
                            <span className="font-semibold text-primary">Paket Premium (Rp 80.000/bln)</span>.
                        </p>
                    </div>
                    <div className="shrink-0 flex justify-end">
                        <button
                            className="px-4 py-2 rounded-lg bg-secondary text-on-secondary font-label-lg text-label-lg hover:bg-on-secondary-fixed-variant active:scale-95 transition-all whitespace-nowrap"
                            type="button"
                        >
                            Lihat Fitur Premium
                        </button>
                    </div>
                </section>
            )}
            {/* Internal Orders Data Table */}
            <section
                aria-label="Daftar Transaksi Internal"
                className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden"
            >
                <div className="overflow-x-auto">
                    <table className="w-full text-left border-collapse">
                        <thead>
                            <tr className="bg-surface-container-low border-b border-outline-variant">
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider"
                                    scope="col"
                                >
                                    Waktu &amp; No. Invoice
                                </th>
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider"
                                    scope="col"
                                >
                                    Layanan
                                </th>
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider text-right"
                                    scope="col"
                                >
                                    Subtotal
                                </th>
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider text-right"
                                    scope="col"
                                >
                                    Pajak PB1
                                </th>
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider text-right"
                                    scope="col"
                                >
                                    Total Bayar
                                </th>
                                <th
                                    className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider text-right"
                                    scope="col"
                                >
                                    Status &amp; Struk
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-outline-variant/60">
                            {visibleOrders.map((order) => (
                                <tr className="hover:bg-surface-container-low/60 transition-colors" key={order.id}>
                                    <td className="py-4 px-4 whitespace-nowrap">
                                        <div className="font-body-md text-body-md font-medium text-on-surface tabular-nums">
                                            {order.time} • {order.invoice}
                                        </div>
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap">
                                        <span
                                            className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md ${serviceToneClass[order.serviceTone]}`}
                                        >
                                            {order.serviceLabel}
                                        </span>
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {formatDecimalRupiah(order.gross)}
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {formatDecimalRupiah(order.tax)}
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right font-body-md text-body-md font-semibold text-on-surface tabular-nums">
                                        {formatDecimalRupiah(order.total)}
                                    </td>
                                    <td className="py-4 px-4 whitespace-nowrap text-right">
                                        <div className="inline-flex items-center justify-end gap-2">
                                            <span
                                                className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md ${
                                                    order.status === 'CANCELLED'
                                                        ? 'bg-error-container text-on-error-container'
                                                        : 'bg-primary-container text-on-primary'
                                                }`}
                                            >
                                                {statusLabel[order.status] ?? order.status}
                                            </span>
                                            <button
                                                className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-label-md text-label-md hover:bg-surface-container-low active:scale-95 transition-all"
                                                type="button"
                                                onClick={() => printReceipt(order.invoice)}
                                            >
                                                <span className="material-symbols-outlined text-[16px] text-on-surface-variant">
                                                    print
                                                </span>
                                                Cetak Struk
                                            </button>
                                            {order.status === 'PENDING_PAYMENT' && (
                                                <button
                                                    className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-error-container text-on-error-container font-label-md text-label-md hover:bg-error/20 active:scale-95 transition-all disabled:opacity-60"
                                                    type="button"
                                                    disabled={voiding === order.id}
                                                    onClick={() => voidOrder(order)}
                                                >
                                                    <span className="material-symbols-outlined text-[16px]">undo</span>
                                                    Batalkan
                                                </button>
                                            )}
                                        </div>
                                    </td>
                                </tr>
                            ))}
                            {visibleOrders.length === 0 && (
                                <tr>
                                    <td
                                        className="py-8 px-4 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={6}
                                    >
                                        Tidak ada transaksi yang cocok.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                {/* Table Footer */}
                <div className="px-4 py-3 bg-surface-container-low/50 border-t border-outline-variant flex flex-col sm:flex-row items-center justify-between gap-2">
                    <span className="font-body-sm text-body-sm text-on-surface-variant">
                        Menampilkan {visibleOrders.length} dari {counts.all} transaksi
                    </span>
                </div>
            </section>
            {/* Toast Notification */}
            {toast !== null && (
                <div className="fixed bottom-6 right-6 z-50 flex items-center gap-2.5 px-4 py-3 rounded-xl bg-primary-container text-on-primary shadow-lg font-body-sm text-body-sm transition-all">
                    <span className="material-symbols-outlined text-[18px] text-primary-fixed">check_circle</span>
                    <span>{toast}</span>
                </div>
            )}
        </>
    );
};

Riwayat.layout = (page: ReactNode) => (
    <OwnerLayout active="riwayat" section="Riwayat Pesanan" title="Riwayat Pesanan">
        {page}
    </OwnerLayout>
);

export default Riwayat;

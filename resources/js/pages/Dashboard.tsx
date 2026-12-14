import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { Link, router } from '@inertiajs/react';
import type { ResolvedComponent } from '@inertiajs/react';

import OwnerLayout from '../layouts/OwnerLayout';
import { apiGet, isAuthenticated } from '../lib/api';
import type { FinanceReport, Order, RawMaterial } from '../lib/api';
import { channelLabel, formatClock, formatDay, formatDecimalRupiah } from '../lib/format';

type DayBar = {
    label: string;
    gross: number;
    net: number;
    grossTitle: string;
    netTitle: string;
    highlight: boolean;
};

const channelBarClass: Record<string, string> = {
    DINE_IN: 'bg-primary-container',
    TAKEAWAY: 'bg-primary-fixed-dim',
    GOFOOD: 'bg-secondary',
    GRABFOOD: 'bg-secondary',
    SHOPEEFOOD: 'bg-secondary',
};

const Dashboard: ResolvedComponent = () => {
    const [report, setReport] = useState<FinanceReport | null>(null);
    const [alerts, setAlerts] = useState<RawMaterial[]>([]);
    const [orders, setOrders] = useState<Order[]>([]);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        if (!isAuthenticated()) {
            router.visit('/login');

            return;
        }

        void apiGet<FinanceReport>('/api/v1/reports/finance').then((result) => {
            if (!result.ok) {
                setError(result.message);

                if (result.message.includes('Sesi berakhir')) {
                    router.visit('/login');
                }

                return;
            }

            setReport(result.data);
        });

        void apiGet<RawMaterial[]>('/api/v1/raw-materials').then((result) => {
            if (result.ok) {
                setAlerts(
                    result.data
                        .filter((material) => Number(material.current_stock) <= Number(material.min_stock_alert))
                        .slice(0, 3),
                );
            }
        });

        void apiGet<Order[]>('/api/v1/orders').then((result) => {
            if (result.ok) {
                setOrders(result.data.slice(0, 3));
            }
        });
    }, []);

    const summary = report?.summary;
    const week: DayBar[] = (report?.daily ?? []).slice(-7).map((day, index, all) => {
        const max = Math.max(...all.map((entry) => Number(entry.gross_sales)), 1);
        const gross = Number(day.gross_sales);
        const net = Number(day.net_payout);

        return {
            label: formatDay(day.date),
            gross: Math.round((gross / max) * 100),
            net: Math.round((net / max) * 100),
            grossTitle: `Omzet: ${formatDecimalRupiah(day.gross_sales)}`,
            netTitle: `Laba: ${formatDecimalRupiah(day.net_payout)}`,
            highlight: index === all.length - 1,
        };
    });

    const channels = (report?.channels ?? []).filter((channel) => Number(channel.gross_sales) > 0);
    const maxChannelGross = Math.max(...channels.map((channel) => Number(channel.gross_sales)), 1);

    return (
        <>
            {error && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            {/* Row 1: 4 KPI Summary Cards */}
            <section className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-5">
                {/* Card 1: Hero Card */}
                <div className="bg-primary-container text-on-primary rounded-card p-5 border border-primary shadow-sm flex flex-col justify-between">
                    <div className="flex items-start justify-between gap-2">
                        <span className="font-label-md text-label-md text-primary-fixed-dim">
                            Laba Bersih Riil ({summary?.order_count ?? 0} pesanan)
                        </span>
                        <span className="px-2 py-0.5 rounded-xl bg-primary-fixed text-on-primary-fixed font-label-sm text-label-sm shrink-0">
                            {Number(summary?.gross_sales ?? 0) > 0
                                ? `${Math.round((Number(summary?.net_profit ?? 0) / Number(summary?.gross_sales ?? 1)) * 100)}% Margin`
                                : '0% Margin'}
                        </span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-primary tabular-nums">
                        {formatDecimalRupiah(summary?.net_profit)}
                    </div>
                    <div className="font-body-sm text-body-sm text-on-primary-container">
                        Bersih setelah komisi ojol, HPP, &amp; PPh
                    </div>
                </div>
                {/* Cards 2-4 */}
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between">
                    <div className="flex items-start justify-between gap-2">
                        <span className="font-label-md text-label-md text-on-surface-variant">
                            Omzet Kotor Gabungan
                        </span>
                        <span className="material-symbols-outlined text-on-surface-variant">payments</span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary?.gross_sales)}
                    </div>
                    <div className="font-body-sm text-body-sm text-on-surface-variant">Seluruh kanal penjualan</div>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between">
                    <div className="flex items-start justify-between gap-2">
                        <span className="font-label-md text-label-md text-on-surface-variant">
                            Modal Bahan Terpakai (HPP)
                        </span>
                        <span className="material-symbols-outlined text-on-surface-variant">receipt_long</span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary?.cogs)}
                    </div>
                    <div className="font-body-sm text-body-sm text-on-surface-variant">Otomatis dari takaran resep</div>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between">
                    <div className="flex items-start justify-between gap-2">
                        <span className="font-label-md text-label-md text-on-surface-variant">
                            Potongan Komisi &amp; Promo Ojol
                        </span>
                        <span className="material-symbols-outlined text-secondary">delivery_dining</span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary?.platform_commission)}
                    </div>
                    <div className="font-body-sm text-body-sm text-secondary font-medium">
                        Subsidi promo ojol terpisah
                    </div>
                </div>
            </section>
            {/* Row 2: Operational Pulse */}
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-5">
                {/* Left: Revenue vs Net Profit Trend */}
                <div className="lg:col-span-7 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between">
                    <div className="flex flex-wrap items-center justify-between gap-3 mb-5">
                        <div>
                            <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                Tren Omzet vs. Laba Bersih (7 Hari Terakhir)
                            </h2>
                            <div className="flex items-center gap-4 mt-1.5">
                                <div className="flex items-center gap-1.5">
                                    <span className="w-2.5 h-2.5 rounded-sm bg-secondary inline-block"></span>
                                    <span className="font-label-md text-label-md text-on-surface-variant">
                                        Omzet Kotor
                                    </span>
                                </div>
                                <div className="flex items-center gap-1.5">
                                    <span className="w-2.5 h-2.5 rounded-sm bg-primary-container inline-block"></span>
                                    <span className="font-label-md text-label-md text-on-surface-variant">
                                        Laba Bersih
                                    </span>
                                </div>
                            </div>
                        </div>
                        <Link
                            className="font-label-lg text-label-lg text-primary-container hover:underline inline-flex items-center gap-1"
                            href="/pengaturan"
                        >
                            Lihat Detail Lapkeu
                            <span className="material-symbols-outlined" style={{ fontSize: 16 }}>
                                arrow_forward
                            </span>
                        </Link>
                    </div>
                    {/* Minimalist Dual-Bar Chart */}
                    <div className="h-52 flex items-end justify-between gap-3 pt-4 pb-2 border-b border-outline-variant/60">
                        {week.length === 0 && (
                            <p className="w-full text-center font-body-sm text-body-sm text-on-surface-variant self-center">
                                Belum ada transaksi pada periode ini.
                            </p>
                        )}
                        {week.map((day) => (
                            <div className="flex-1 flex flex-col items-center gap-2 group" key={day.label}>
                                <div className="w-full flex items-end justify-center gap-1.5 h-40">
                                    <div
                                        className="w-3.5 bg-secondary rounded-t-lg transition-all group-hover:opacity-85"
                                        style={{ height: `${day.gross}%` }}
                                        title={day.grossTitle}
                                    ></div>
                                    <div
                                        className="w-3.5 bg-primary-container rounded-t-lg transition-all group-hover:opacity-85"
                                        style={{ height: `${day.net}%` }}
                                        title={day.netTitle}
                                    ></div>
                                </div>
                                <span
                                    className={`font-label-sm text-label-sm ${
                                        day.highlight ? 'text-on-surface font-semibold' : 'text-on-surface-variant'
                                    }`}
                                >
                                    {day.label}
                                </span>
                            </div>
                        ))}
                    </div>
                </div>
                {/* Right: Critical Stock Alerts */}
                <div className="lg:col-span-5 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between">
                    <div>
                        <div className="flex items-center justify-between gap-2 mb-4">
                            <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                Peringatan Stok Bahan Kritis
                            </h2>
                            <span className="material-symbols-outlined text-tertiary-container">warning</span>
                        </div>
                        <div className="space-y-3">
                            {alerts.map((alert) => (
                                <div
                                    className="p-3.5 rounded-xl bg-tertiary-fixed/50 border border-tertiary-fixed-dim flex items-center justify-between gap-3"
                                    key={alert.id}
                                >
                                    <div>
                                        <div className="font-title-md text-title-md text-on-surface">{alert.name}</div>
                                        <div className="font-body-sm text-body-sm text-on-tertiary-fixed-variant mt-0.5">
                                            <span className="font-semibold">
                                                Sisa {alert.current_stock} {alert.base_unit}
                                            </span>
                                        </div>
                                    </div>
                                    <Link
                                        className="px-3 py-1.5 rounded-xl border border-secondary text-secondary hover:bg-secondary-fixed/40 font-label-lg text-label-lg transition-colors shrink-0"
                                        href="/gudang"
                                    >
                                        Restock
                                    </Link>
                                </div>
                            ))}
                            {alerts.length === 0 && (
                                <p className="font-body-sm text-body-sm text-on-surface-variant">
                                    Semua stok bahan berada di atas ambang batas.
                                </p>
                            )}
                        </div>
                    </div>
                    <div className="pt-4 mt-4 border-t border-outline-variant/60">
                        <span className="font-label-lg text-label-lg text-on-surface-variant inline-flex items-center gap-1">
                            Kelola Gudang Bahan Baku via API raw-materials
                        </span>
                    </div>
                </div>
            </section>
            {/* Row 3: Channel Performance & Live Activity */}
            <section className="grid grid-cols-1 lg:grid-cols-2 gap-5">
                {/* Left: Channel Performance */}
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm">
                    <div className="flex items-center justify-between mb-4">
                        <h2 className="font-headline-sm text-headline-sm text-on-surface">Kinerja Kanal Penjualan</h2>
                        <span className="font-label-md text-label-md text-on-surface-variant">Berdasarkan Omzet</span>
                    </div>
                    <div className="space-y-4">
                        {channels.map((channel) => (
                            <div key={channel.channel}>
                                <div className="flex items-center justify-between text-body-md font-body-md mb-1.5">
                                    <span className="font-medium text-on-surface">
                                        {channelLabel(channel.channel)} — {channel.orders} pesanan
                                    </span>
                                    <span className="font-semibold text-primary-container tabular-nums">
                                        Laba {formatDecimalRupiah(channel.net_profit)}
                                    </span>
                                </div>
                                <div className="w-full h-2 bg-surface-container-low rounded-full overflow-hidden">
                                    <div
                                        className={`h-full rounded-full ${channelBarClass[channel.channel] ?? 'bg-primary-container'}`}
                                        style={{
                                            width: `${Math.round((Number(channel.gross_sales) / maxChannelGross) * 100)}%`,
                                        }}
                                    ></div>
                                </div>
                            </div>
                        ))}
                        {channels.length === 0 && (
                            <p className="font-body-sm text-body-sm text-on-surface-variant">
                                Belum ada penjualan tercatat.
                            </p>
                        )}
                    </div>
                </div>
                {/* Right: Recent Transaction Activity */}
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm">
                    <div className="flex items-center justify-between mb-4">
                        <h2 className="font-headline-sm text-headline-sm text-on-surface">
                            Aktivitas Transaksi Terbaru
                        </h2>
                        <span className="inline-flex items-center gap-1.5 font-label-md text-label-md text-primary-container">
                            <span className="w-2 h-2 rounded-full bg-primary-container"></span>
                            Live
                        </span>
                    </div>
                    <div className="divide-y divide-outline-variant/60">
                        {orders.map((order) => (
                            <div
                                className="py-3 first:pt-0 last:pb-0 flex items-center justify-between gap-3"
                                key={order.id}
                            >
                                <div className="flex items-center gap-3">
                                    <span className="px-2 py-1 rounded-xl font-label-sm text-label-sm bg-secondary-fixed text-on-secondary-fixed-variant">
                                        {channelLabel(order.channel)}
                                    </span>
                                    <div>
                                        <div className="font-body-md text-body-md font-medium text-on-surface tabular-nums">
                                            {order.order_number}
                                        </div>
                                        <div className="font-body-sm text-body-sm text-on-surface-variant">
                                            {formatClock(order.ordered_at)}
                                        </div>
                                    </div>
                                </div>
                                <div className="font-title-md text-title-md text-on-surface tabular-nums">
                                    {formatDecimalRupiah(order.gross_amount)}
                                </div>
                            </div>
                        ))}
                        {orders.length === 0 && (
                            <p className="font-body-sm text-body-sm text-on-surface-variant">Belum ada transaksi.</p>
                        )}
                    </div>
                </div>
            </section>
        </>
    );
};

Dashboard.layout = (page: ReactNode) => <OwnerLayout>{page}</OwnerLayout>;

export default Dashboard;

import type { ReactNode } from 'react';
import { Link } from '@inertiajs/react';
import type { ResolvedComponent } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import type { FinanceReport, Order, RawMaterial } from '@/shared/lib/types';
import { channelLabel, formatClock, formatDay, formatDecimalRupiah } from '@/shared/lib/format';

type DayBar = {
    date: string;
    label: string;
    gross: number;
    net: number;
    highlight: boolean;
};

type Props = {
    finance: FinanceReport;
    alerts: RawMaterial[];
    orders: Order[];
};

const channelBarClass: Record<string, string> = {
    DINE_IN: 'bg-primary-container',
    TAKEAWAY: 'bg-primary-fixed-dim',
    GOFOOD: 'bg-secondary',
    GRABFOOD: 'bg-secondary',
    SHOPEEFOOD: 'bg-secondary',
};

const PLOT_HEIGHT = 212;

function shiftDate(iso: string, days: number): string {
    const [year, month, day] = iso.split('-').map(Number);
    const date = new Date(Date.UTC(year, month - 1, day + days));

    return date.toISOString().slice(0, 10);
}

function niceStep(raw: number): number {
    if (raw <= 0) {
        return 1;
    }

    const magnitude = Math.pow(10, Math.floor(Math.log10(raw)));

    for (const factor of [1, 2, 2.5, 5, 10]) {
        if (factor * magnitude >= raw) {
            return factor * magnitude;
        }
    }

    return 10 * magnitude;
}

function compactRupiah(value: number): string {
    if (value >= 1_000_000_000) {
        return `${Math.round(value / 1_000_000_000)}M`;
    }
    if (value >= 1_000_000) {
        return `${Math.round(value / 1_000_000)}jt`;
    }
    if (value >= 1_000) {
        return `${Math.round(value / 1_000)}rb`;
    }

    return String(Math.round(value));
}

function barHeight(value: number, max: number): number {
    if (value <= 0) {
        return 0;
    }

    return Math.max(4, Math.round((value / max) * PLOT_HEIGHT));
}

const Dashboard: ResolvedComponent = ({ finance, alerts, orders }: Props) => {
    const summary = finance.summary;
    const dailyByDate = new Map(finance.daily.map((day) => [day.date, day]));
    const week: DayBar[] = Array.from({ length: 7 }, (_, index) => {
        const date = shiftDate(finance.to, index - 6);
        const day = dailyByDate.get(date);
        const gross = Number(day?.gross_sales ?? 0);
        const net = Number(day?.net_profit ?? 0);

        return {
            date,
            label: formatDay(date),
            gross: Number.isFinite(gross) ? gross : 0,
            net: Number.isFinite(net) ? net : 0,
            highlight: index === 6,
        };
    });
    const maxGross = Math.max(...week.map((day) => day.gross), 0);
    const yStep = niceStep(maxGross > 0 ? maxGross / 4 : 100_000);
    const yMax = yStep * 4;
    const yTicks = [4, 3, 2, 1, 0].map((tick) => tick * yStep);
    const hasSales = week.some((day) => day.gross > 0 || day.net > 0);

    const channels = finance.channels.filter((channel) => Number(channel.gross_sales) > 0);
    const maxChannelGross = Math.max(...channels.map((channel) => Number(channel.gross_sales)), 1);

    return (
        <>
            {/* Row 1: 4 KPI Summary Cards */}
            <section className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4 items-stretch">
                {/* Card 1: Hero Card */}
                <div className="bg-primary-container text-on-primary rounded-card p-5 border border-primary shadow-sm flex flex-col justify-between h-full">
                    <div className="flex items-start justify-between gap-2 min-h-8">
                        <span className="min-w-0 font-label-md text-label-md text-primary-fixed-dim">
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
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between h-full">
                    <div className="flex items-center justify-between gap-2 min-h-8">
                        <span className="min-w-0 font-label-md text-label-md text-on-surface-variant">
                            Omzet Kotor Gabungan
                        </span>
                        <span className="material-symbols-outlined text-on-surface-variant shrink-0">payments</span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary?.gross_sales)}
                    </div>
                    <div className="font-body-sm text-body-sm text-on-surface-variant">Seluruh kanal penjualan</div>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between h-full">
                    <div className="flex items-center justify-between gap-2 min-h-8">
                        <span className="min-w-0 font-label-md text-label-md text-on-surface-variant">
                            Modal Bahan Terpakai (HPP)
                        </span>
                        <span className="material-symbols-outlined text-on-surface-variant shrink-0">receipt_long</span>
                    </div>
                    <div className="my-3 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary?.cogs)}
                    </div>
                    <div className="font-body-sm text-body-sm text-on-surface-variant">Otomatis dari takaran resep</div>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between h-full">
                    <div className="flex items-center justify-between gap-2 min-h-8">
                        <span className="min-w-0 font-label-md text-label-md text-on-surface-variant">
                            Potongan Komisi &amp; Promo Ojol
                        </span>
                        <span className="material-symbols-outlined text-secondary shrink-0">delivery_dining</span>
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
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
                {/* Left: Revenue vs Net Profit Trend */}
                <div className="lg:col-span-8 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between h-full">
                    <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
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
                            href="/keuangan"
                        >
                            Lihat Detail Keuangan
                            <span className="material-symbols-outlined" style={{ fontSize: 16 }}>
                                arrow_forward
                            </span>
                        </Link>
                    </div>
                    {/* Dual-Series Chart: Omzet Kotor vs Laba Bersih */}
                    <div className="w-full h-[260px] pt-2">
                        <div className="flex h-full min-w-0 gap-2 sm:gap-3">
                            <div className="relative h-[212px] w-11 shrink-0 sm:w-14">
                                {yTicks.map((tick) => (
                                    <span
                                        className="absolute right-0 -translate-y-1/2 font-label-sm text-label-sm text-on-surface-variant tabular-nums"
                                        key={tick}
                                        style={{ top: `${(1 - tick / yMax) * 100}%` }}
                                    >
                                        {compactRupiah(tick)}
                                    </span>
                                ))}
                            </div>
                            <div className="flex min-w-0 flex-1 flex-col">
                                <div className="relative h-[212px]">
                                    <div className="pointer-events-none absolute inset-0 flex flex-col justify-between">
                                        {yTicks.map((tick) => (
                                            <div className="w-full border-t border-outline-variant/50" key={tick}></div>
                                        ))}
                                    </div>
                                    <div className="absolute inset-0 flex items-end justify-between gap-1 sm:gap-2">
                                        {week.map((day, index) => (
                                            <div
                                                className="group relative flex h-full min-w-0 flex-1 items-end justify-center gap-1 sm:gap-1.5"
                                                key={day.date}
                                            >
                                                <div
                                                    className={`pointer-events-none absolute -top-2 z-30 hidden flex-col gap-0.5 rounded-lg bg-inverse-surface px-2.5 py-1.5 text-inverse-on-surface shadow-lg whitespace-nowrap group-hover:flex ${
                                                        index <= 1
                                                            ? 'left-0 -translate-y-full'
                                                            : index >= 5
                                                              ? 'right-0 -translate-y-full'
                                                              : 'left-1/2 -translate-x-1/2 -translate-y-full'
                                                    }`}
                                                >
                                                    <span className="font-label-sm text-label-sm text-inverse-on-surface/70">
                                                        {day.date}
                                                    </span>
                                                    <span className="font-label-md text-label-md tabular-nums">
                                                        Omzet: {formatDecimalRupiah(day.gross)}
                                                    </span>
                                                    <span className="font-label-md text-label-md tabular-nums">
                                                        Laba Bersih: {formatDecimalRupiah(day.net)}
                                                    </span>
                                                </div>
                                                <div
                                                    className="w-2.5 bg-secondary rounded-t-md transition-opacity group-hover:opacity-85 sm:w-3.5"
                                                    style={{ height: `${barHeight(day.gross, yMax)}px` }}
                                                    title={`Omzet Kotor ${day.label}: ${formatDecimalRupiah(day.gross)}`}
                                                ></div>
                                                <div
                                                    className="w-2.5 bg-primary-container rounded-t-md transition-opacity group-hover:opacity-85 sm:w-3.5"
                                                    style={{ height: `${barHeight(day.net, yMax)}px` }}
                                                    title={`Laba Bersih ${day.label}: ${formatDecimalRupiah(day.net)}`}
                                                ></div>
                                            </div>
                                        ))}
                                    </div>
                                    {!hasSales && (
                                        <p className="absolute inset-0 flex items-center justify-center font-body-sm text-body-sm text-on-surface-variant">
                                            Belum ada transaksi pada periode ini.
                                        </p>
                                    )}
                                </div>
                                <div className="mt-2 flex h-5 items-center justify-between gap-1 sm:gap-2">
                                    {week.map((day) => (
                                        <span
                                            className={`min-w-0 flex-1 text-center font-label-sm text-label-sm ${
                                                day.highlight
                                                    ? 'text-on-surface font-semibold'
                                                    : 'text-on-surface-variant'
                                            }`}
                                            key={day.date}
                                        >
                                            {day.label}
                                        </span>
                                    ))}
                                </div>
                            </div>
                        </div>
                    </div>
                </div>
                {/* Right: Critical Stock Alerts */}
                <div className="lg:col-span-4 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col justify-between h-full">
                    <div className="flex min-h-0 flex-1 flex-col">
                        <div className="flex items-center justify-between gap-2 mb-4">
                            <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                Peringatan Stok Bahan Kritis
                            </h2>
                            <span className="material-symbols-outlined text-tertiary-container">warning</span>
                        </div>
                        {alerts.length === 0 ? (
                            <div className="flex flex-1 items-center justify-center py-6">
                                <p className="text-center font-body-sm text-body-sm text-on-surface-variant">
                                    Semua stok bahan berada di atas ambang batas.
                                </p>
                            </div>
                        ) : (
                            <div className="space-y-3">
                                {alerts.map((alert) => (
                                    <div
                                        className="p-3.5 rounded-xl bg-tertiary-fixed/50 border border-tertiary-fixed-dim flex items-center justify-between gap-3"
                                        key={alert.id}
                                    >
                                        <div>
                                            <div className="font-title-md text-title-md text-on-surface">
                                                {alert.name}
                                            </div>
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
                            </div>
                        )}
                    </div>
                    <div className="pt-4 mt-4 border-t border-outline-variant/60">
                        <span className="font-label-lg text-label-lg text-on-surface-variant inline-flex items-center gap-1">
                            Kelola persediaan bahan baku di menu Gudang Bahan Baku
                        </span>
                    </div>
                </div>
            </section>
            {/* Row 3: Channel Performance & Live Activity */}
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-4 items-stretch">
                {/* Left: Channel Performance */}
                <div className="lg:col-span-8 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col h-full">
                    <div className="flex flex-wrap items-center justify-between gap-2 mb-4">
                        <h2 className="font-headline-sm text-headline-sm text-on-surface">Kinerja Kanal Penjualan</h2>
                        <span className="font-label-md text-label-md text-on-surface-variant">Berdasarkan Omzet</span>
                    </div>
                    {channels.length === 0 ? (
                        <div className="flex flex-1 items-center justify-center py-6">
                            <p className="text-center font-body-sm text-body-sm text-on-surface-variant">
                                Belum ada penjualan tercatat.
                            </p>
                        </div>
                    ) : (
                        <div className="space-y-4">
                            {channels.map((channel) => (
                                <div key={channel.channel}>
                                    <div className="flex items-center justify-between gap-2 text-body-md font-body-md mb-1.5">
                                        <span className="min-w-0 font-medium text-on-surface">
                                            {channelLabel(channel.channel)} — {channel.orders} pesanan
                                        </span>
                                        <span className="shrink-0 font-semibold text-primary-container tabular-nums">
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
                        </div>
                    )}
                </div>
                {/* Right: Recent Transaction Activity */}
                <div className="lg:col-span-4 bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm flex flex-col h-full">
                    <div className="flex items-center justify-between gap-2 mb-4">
                        <h2 className="font-headline-sm text-headline-sm text-on-surface">
                            Aktivitas Transaksi Terbaru
                        </h2>
                        <span className="inline-flex items-center gap-1.5 font-label-md text-label-md text-primary-container">
                            <span className="w-2 h-2 rounded-full bg-primary-container"></span>
                            Live
                        </span>
                    </div>
                    {orders.length === 0 ? (
                        <div className="flex flex-1 items-center justify-center py-6">
                            <p className="text-center font-body-sm text-body-sm text-on-surface-variant">
                                Belum ada transaksi.
                            </p>
                        </div>
                    ) : (
                        <div className="divide-y divide-outline-variant/60">
                            {orders.map((order) => (
                                <div
                                    className="py-3 first:pt-0 last:pb-0 flex items-center justify-between gap-3"
                                    key={order.id}
                                >
                                    <div className="flex min-w-0 items-center gap-3">
                                        <span className="px-2 py-1 rounded-xl font-label-sm text-label-sm bg-secondary-fixed text-on-secondary-fixed-variant shrink-0">
                                            {channelLabel(order.channel)}
                                        </span>
                                        <div className="min-w-0">
                                            <div className="font-body-md text-body-md font-medium text-on-surface tabular-nums truncate">
                                                {order.order_number}
                                            </div>
                                            <div className="font-body-sm text-body-sm text-on-surface-variant">
                                                {formatClock(order.ordered_at)}
                                            </div>
                                        </div>
                                    </div>
                                    <div className="shrink-0 font-title-md text-title-md text-on-surface tabular-nums">
                                        {formatDecimalRupiah(order.gross_amount)}
                                    </div>
                                </div>
                            ))}
                        </div>
                    )}
                </div>
            </section>
        </>
    );
};

Dashboard.layout = (page: ReactNode) => <OwnerLayout>{page}</OwnerLayout>;

export default Dashboard;

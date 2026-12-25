import { useState } from 'react';
import type { FormEvent } from 'react';
import { router } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import { channelLabel, formatDecimalRupiah, toNumber } from '@/shared/lib/format';
import type { FinanceDaily, FinanceReport } from '@/shared/lib/types';

type Props = {
    daily: FinanceDaily[];
    filters: {
        from: string;
        to: string;
    };
    // Older payloads sent the whole report; read it too so a stale prop never crashes the page.
    finance?: FinanceReport;
};

export default function Lapkeu({ daily, filters, finance }: Props) {
    const [from, setFrom] = useState(filters.from);
    const [to, setTo] = useState(filters.to);

    const rows = daily ?? finance?.daily ?? [];
    const summary = finance?.summary;
    const channels = finance?.channels ?? [];
    const maxChannelGross = Math.max(...channels.map((channel) => toNumber(channel.gross_sales)), 1);

    function applyRange(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        router.get('/keuangan', { from, to }, { preserveState: true, preserveScroll: true });
    }

    return (
        <OwnerLayout active="lapkeu" section="Lapkeu" title="Laba Bersih & Komisi Kanal">
            <div className="flex flex-col lg:flex-row lg:items-end justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">Lapkeu &amp; Laba Bersih</h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        {filters.from || filters.to
                            ? `Rentang ${filters.from || 'awal'} s/d ${filters.to || 'hari ini'} • `
                            : 'Semua riwayat • '}
                        {rows.length} hari tercatat, terbaru lebih dulu.
                    </p>
                </div>
                <form className="flex flex-wrap items-end gap-3" onSubmit={applyRange}>
                    <div>
                        <label
                            className="block font-label-md text-label-md text-on-surface-variant mb-1"
                            htmlFor="from"
                        >
                            Dari
                        </label>
                        <input
                            className="h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                            id="from"
                            type="date"
                            value={from}
                            onChange={(event) => setFrom(event.target.value)}
                        />
                    </div>
                    <div>
                        <label className="block font-label-md text-label-md text-on-surface-variant mb-1" htmlFor="to">
                            Sampai
                        </label>
                        <input
                            className="h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                            id="to"
                            type="date"
                            value={to}
                            onChange={(event) => setTo(event.target.value)}
                        />
                    </div>
                    <button
                        className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                        type="submit"
                    >
                        <span className="material-symbols-outlined text-[18px]">filter_alt</span>
                        <span>Terapkan</span>
                    </button>
                </form>
            </div>
            {summary && (
            <section className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-5">
                <div className="bg-primary-container text-on-primary rounded-card p-5 border border-primary shadow-sm">
                    <p className="font-label-md text-label-md text-primary-fixed-dim">Laba Bersih Riil</p>
                    <p className="my-2 font-headline-lg text-headline-lg tabular-nums">
                        {formatDecimalRupiah(summary.net_profit)}
                    </p>
                    <p className="font-body-sm text-body-sm text-on-primary-container">Setelah komisi, HPP, dan PPh</p>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm">
                    <p className="font-label-md text-label-md text-on-surface-variant">Omzet Kotor</p>
                    <p className="my-2 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary.gross_sales)}
                    </p>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm">
                    <p className="font-label-md text-label-md text-on-surface-variant">Net Payout</p>
                    <p className="my-2 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(summary.net_payout)}
                    </p>
                </div>
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm">
                    <p className="font-label-md text-label-md text-on-surface-variant">HPP + PPh Final</p>
                    <p className="my-2 font-headline-lg text-headline-lg text-on-surface tabular-nums">
                        {formatDecimalRupiah(toNumber(summary.cogs) + toNumber(summary.pph_final))}
                    </p>
                </div>
            </section>
            )}
            <section className="grid grid-cols-1 xl:grid-cols-2 gap-6">
                {summary && (
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm overflow-x-auto">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface mb-4">Rincian per Kanal</h2>
                    <table className="w-full min-w-[520px] text-left">
                        <thead>
                            <tr className="border-b border-outline-variant/60">
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Kanal
                                </th>
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Pesanan
                                </th>
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Omzet
                                </th>
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Laba
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-outline-variant/50">
                            {channels.map((channel) => (
                                <tr key={channel.channel}>
                                    <td className="py-3 font-body-md text-body-md text-on-surface">
                                        <div className="flex items-center gap-2">
                                            <span className="font-medium">{channelLabel(channel.channel)}</span>
                                            <span className="text-on-surface-variant">
                                                {Math.round((toNumber(channel.gross_sales) / maxChannelGross) * 100)}%
                                            </span>
                                        </div>
                                    </td>
                                    <td className="py-3 text-right font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {channel.orders}
                                    </td>
                                    <td className="py-3 text-right font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {formatDecimalRupiah(channel.gross_sales)}
                                    </td>
                                    <td className="py-3 text-right font-body-md text-body-md font-semibold text-primary-container tabular-nums">
                                        {formatDecimalRupiah(channel.net_profit)}
                                    </td>
                                </tr>
                            ))}
                            {channels.length === 0 && (
                                <tr>
                                    <td
                                        className="py-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={4}
                                    >
                                        Belum ada transaksi selesai pada periode ini.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
                )}
                <div className="bg-surface-container-lowest rounded-card p-5 border border-outline-variant shadow-sm overflow-x-auto">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface mb-4">Tren Harian</h2>
                    <table className="w-full min-w-[420px] text-left">
                        <thead>
                            <tr className="border-b border-outline-variant/60">
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Tanggal
                                </th>
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Omzet
                                </th>
                                <th className="py-2 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Laba
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-outline-variant/50">
                            {rows.map((day) => (
                                <tr key={day.date}>
                                    <td className="py-3 font-body-md text-body-md text-on-surface tabular-nums">
                                        {day.date}
                                    </td>
                                    <td className="py-3 text-right font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {formatDecimalRupiah(day.gross_sales)}
                                    </td>
                                    <td className="py-3 text-right font-body-md text-body-md font-semibold text-primary-container tabular-nums">
                                        {formatDecimalRupiah(day.net_profit)}
                                    </td>
                                </tr>
                            ))}
                            {rows.length === 0 && (
                                <tr>
                                    <td
                                        className="py-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={3}
                                    >
                                        Belum ada data harian pada periode ini.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
        </OwnerLayout>
    );
}

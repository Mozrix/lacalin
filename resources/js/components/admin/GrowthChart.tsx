import type { MonthlyGrowth } from '@/shared/lib/types';

function monthLabel(month: string): string {
    const [year, value] = month.split('-').map(Number);

    if (!year || !value) {
        return month;
    }

    return new Date(year, value - 1, 1).toLocaleDateString('id-ID', { month: 'short' });
}

export default function GrowthChart({ growth }: { growth: MonthlyGrowth[] }) {
    const max = Math.max(...growth.map((item) => item.pro + item.premium), 1);

    return (
        <div className="lg:col-span-8 bg-surface-container-lowest border border-outline-variant rounded-[10px] p-6 shadow-sm flex flex-col justify-between">
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-4 mb-6">
                <div>
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">
                        Pertumbuhan Gerai Aktif: Paket Pro vs. Paket Premium
                    </h2>
                    <p className="font-body-sm text-body-sm text-on-surface-variant mt-0.5">
                        Akumulasi gerai berlangganan aktif selama 6 bulan terakhir
                    </p>
                </div>
                <div className="flex items-center gap-4">
                    <div className="flex items-center gap-2">
                        <span className="w-3 h-3 rounded-[2px] bg-primary-fixed-dim inline-block"></span>
                        <span className="font-label-md text-label-md text-on-surface-variant">Paket Pro (Rp 30k)</span>
                    </div>
                    <div className="flex items-center gap-2">
                        <span className="w-3 h-3 rounded-[2px] bg-secondary inline-block"></span>
                        <span className="font-label-md text-label-md text-on-surface-variant">
                            Paket Premium (Rp 80k)
                        </span>
                    </div>
                </div>
            </div>
            <div className="relative pt-4">
                <div className="grid grid-cols-6 gap-4 items-end h-[260px] border-b border-outline-variant pb-3 px-2">
                    {growth.map((item, index) => {
                        const total = item.pro + item.premium;
                        const height = Math.round((total / max) * 100);
                        const premiumShare = total === 0 ? 0 : Math.round((item.premium / total) * 100);
                        const isLast = index === growth.length - 1;

                        return (
                            <div className="flex flex-col items-center h-full justify-end group" key={item.month}>
                                {total > 0 && (
                                    <div
                                        className={`w-full max-w-[48px] flex flex-col justify-end rounded-t-[6px] overflow-hidden transition-transform duration-150 group-hover:-translate-y-0.5 ${
                                            isLast ? 'ring-2 ring-primary-container/20' : ''
                                        }`}
                                        style={{ height: `${height}%` }}
                                    >
                                        {item.premium > 0 && (
                                            <div
                                                className="bg-secondary w-full"
                                                style={{ height: `${premiumShare}%` }}
                                                title={`Premium: ${item.premium} Gerai`}
                                            ></div>
                                        )}
                                        {item.pro > 0 && (
                                            <div
                                                className="bg-primary-fixed-dim w-full flex-1"
                                                title={`Pro: ${item.pro} Gerai`}
                                            ></div>
                                        )}
                                    </div>
                                )}
                            </div>
                        );
                    })}
                </div>
                <div className="grid grid-cols-6 gap-4 pt-3 px-2 text-center">
                    {growth.map((item, index) => {
                        const isLast = index === growth.length - 1;

                        return (
                            <div key={item.month}>
                                <p
                                    className={`font-label-md text-label-md capitalize ${
                                        isLast ? 'text-primary-container font-semibold' : 'text-on-surface'
                                    }`}
                                >
                                    {monthLabel(item.month)}
                                </p>
                                <p
                                    className={`font-body-sm text-body-sm tabular-nums ${
                                        isLast ? 'text-primary-container font-semibold' : 'text-on-surface-variant'
                                    }`}
                                >
                                    {item.pro + item.premium}
                                </p>
                            </div>
                        );
                    })}
                </div>
            </div>
        </div>
    );
}

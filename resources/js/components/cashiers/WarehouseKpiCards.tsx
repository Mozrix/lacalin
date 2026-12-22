import type { WarehouseSummary } from '@/shared/lib/types';

export default function WarehouseKpiCards({ summary }: { summary: WarehouseSummary }) {
    return (
        <section aria-label="Ringkasan Stok Operasional" className="grid grid-cols-1 md:grid-cols-3 gap-5">
            <div className="bg-surface-container-lowest border border-outline-variant rounded-xl p-5 shadow-sm">
                <div className="flex items-center justify-between">
                    <span className="font-label-lg text-label-lg text-on-surface-variant">Total Item Bahan</span>
                    <span className="w-8 h-8 rounded-xl bg-surface-container-low text-primary-container flex items-center justify-center">
                        <span className="material-symbols-outlined text-[18px]">inventory_2</span>
                    </span>
                </div>
                <div className="font-headline-lg text-headline-lg text-on-surface tabular-nums mt-2">
                    {summary.total_items} Bahan
                </div>
                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">Terdaftar di gerai ini</p>
            </div>
            <div className="bg-surface-container-lowest border border-outline-variant rounded-xl p-5 shadow-sm">
                <div className="flex items-center justify-between">
                    <span className="font-label-lg text-label-lg text-on-surface-variant">
                        Stok Menipis (Perlu Restock)
                    </span>
                    <span className="px-2 py-0.5 rounded-xl bg-tertiary-fixed text-on-tertiary-fixed-variant font-label-sm text-label-sm">
                        Perhatian
                    </span>
                </div>
                <div className="font-headline-lg text-headline-lg text-on-surface tabular-nums mt-2">
                    {summary.low_stock} Item
                </div>
                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">Di bawah batas minimum harian</p>
            </div>
            <div className="bg-surface-container-lowest border border-outline-variant rounded-xl p-5 shadow-sm">
                <div className="flex items-center justify-between">
                    <span className="font-label-lg text-label-lg text-on-surface-variant">Stok Habis</span>
                    <span className="w-8 h-8 rounded-xl bg-error-container text-error flex items-center justify-center">
                        <span
                            className="material-symbols-outlined text-[18px]"
                            style={{ fontVariationSettings: "'FILL' 1" }}
                        >
                            warning
                        </span>
                    </span>
                </div>
                <div className="font-headline-lg text-headline-lg text-error tabular-nums mt-2">
                    {summary.out_of_stock} Item
                </div>
                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">Segera lapor ke Owner</p>
            </div>
        </section>
    );
}

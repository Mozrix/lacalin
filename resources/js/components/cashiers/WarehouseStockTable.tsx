import type { CashierMaterial } from '@/shared/lib/types';
import { toNumber } from '@/shared/lib/format';

type WarehouseStockTableProps = {
    materials: CashierMaterial[];
    onAdjust: (material: CashierMaterial) => void;
    onRestock: (material: CashierMaterial) => void;
};

const unitLabel: Record<CashierMaterial['unit'], string> = { gram: 'gr', ml: 'ml', pcs: 'pcs' };

function stockStatus(material: CashierMaterial): { label: string; className: string } {
    const stock = toNumber(material.current_stock);

    if (stock <= 0) {
        return { label: 'Habis', className: 'bg-error-container text-on-error-container' };
    }
    if (stock <= toNumber(material.min_stock)) {
        return { label: 'Menipis', className: 'bg-tertiary-fixed text-on-tertiary-fixed-variant' };
    }

    return { label: 'Aman', className: 'bg-primary-fixed text-on-primary-fixed' };
}

function formatStock(value: number): string {
    return (Number.isInteger(value) ? value : Math.round(value * 100) / 100).toLocaleString('id-ID');
}

export default function WarehouseStockTable({ materials, onAdjust, onRestock }: WarehouseStockTableProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl overflow-hidden shadow-sm">
            <div className="px-6 py-4 border-b border-outline-variant flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-surface-container-low">
                <div>
                    <h2 className="font-title-md text-title-md text-on-surface">Daftar Stok Fisik Bahan</h2>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        Catat barang masuk, bahan rusak, atau koreksi hasil hitung fisik.
                    </p>
                </div>
                <span className="font-label-md text-label-md text-on-surface-variant">
                    {materials.length} bahan ditampilkan
                </span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Nama Bahan &amp; Kode
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Kategori
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Sisa Stok Fisik
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Batas Minimum
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Status Stok
                            </th>
                            <th className="py-3 px-4 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Aksi Cepat
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {materials.map((material) => {
                            const status = stockStatus(material);
                            const pending = material.pending_restock_status === 'PENDING';
                            const unit = unitLabel[material.unit];

                            return (
                                <tr className="hover:bg-surface-container-low/60 transition-colors" key={material.id}>
                                    <td className="py-4 px-4">
                                        <div className="font-body-md text-body-md font-medium text-on-surface">
                                            {material.name}
                                        </div>
                                        <div className="font-label-sm text-label-sm text-on-surface-variant tabular-nums">
                                            {material.sku ?? 'Tanpa kode'}
                                        </div>
                                    </td>
                                    <td className="py-4 px-4 font-body-md text-body-md text-on-surface-variant">
                                        {material.category}
                                    </td>
                                    <td className="py-4 px-4 font-body-md text-body-md text-on-surface tabular-nums">
                                        {formatStock(toNumber(material.current_stock))} {unit}
                                    </td>
                                    <td className="py-4 px-4 font-body-md text-body-md text-on-surface-variant tabular-nums">
                                        {formatStock(toNumber(material.min_stock))} {unit}
                                    </td>
                                    <td className="py-4 px-4">
                                        <div className="flex flex-col items-start gap-1">
                                            <span
                                                className={`px-2.5 py-1 rounded-lg font-label-md text-label-md ${status.className}`}
                                            >
                                                {status.label}
                                            </span>
                                            {pending && (
                                                <span className="font-label-sm text-label-sm text-secondary">
                                                    Restock diajukan
                                                </span>
                                            )}
                                        </div>
                                    </td>
                                    <td className="py-4 px-4">
                                        <div className="flex items-center justify-end gap-2">
                                            <button
                                                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-outline-variant bg-surface-container-lowest text-on-surface font-label-md text-label-md hover:bg-surface-container-low active:scale-95 transition-all"
                                                type="button"
                                                onClick={() => onAdjust(material)}
                                            >
                                                <span className="material-symbols-outlined text-[16px]">tune</span>
                                                Sesuaikan
                                            </button>
                                            <button
                                                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-secondary text-on-secondary font-label-md text-label-md hover:bg-on-secondary-fixed-variant active:scale-95 transition-all disabled:opacity-60 disabled:cursor-not-allowed"
                                                disabled={pending}
                                                type="button"
                                                onClick={() => onRestock(material)}
                                            >
                                                <span className="material-symbols-outlined text-[16px]">
                                                    add_shopping_cart
                                                </span>
                                                {pending ? 'Menunggu Owner' : 'Ajukan Restock'}
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            );
                        })}
                        {materials.length === 0 && (
                            <tr>
                                <td
                                    className="py-8 px-4 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={6}
                                >
                                    Belum ada bahan baku terdaftar di gerai ini.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

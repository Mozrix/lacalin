import type { ProductStock } from '@/shared/lib/types';
import { formatRupiah } from '@/shared/lib/format';
import { productImage } from '@/shared/lib/productImage';

type StockTone = 'ok' | 'critical' | 'out';

const stockToneClass: Record<StockTone, string> = {
    ok: 'bg-primary-fixed/40 text-primary-container',
    critical: 'bg-tertiary-fixed text-on-tertiary-fixed-variant',
    out: 'bg-error-container text-on-error-container',
};

function stockBadge(stock: number | null): { tone: StockTone; label: string } {
    if (stock === null) {
        return { tone: 'ok', label: 'Tak terbatas' };
    }
    if (stock <= 0) {
        return { tone: 'out', label: 'Bahan Habis (0)' };
    }
    if (stock <= 5) {
        return { tone: 'critical', label: `Kritis: ${stock} porsi` };
    }

    return { tone: 'ok', label: `${stock} porsi tersedia` };
}

type ProductTableProps = {
    products: ProductStock[];
    loading: boolean;
    canManage: boolean;
    onEdit: (product: ProductStock) => void;
    onDelete: (product: ProductStock) => void;
    onToggleActive: (product: ProductStock) => void;
};

export default function ProductTable({
    products,
    loading,
    canManage,
    onEdit,
    onDelete,
    onToggleActive,
}: ProductTableProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            <th
                                className="py-3.5 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                scope="col"
                            >
                                Nama Produk &amp; Kategori
                            </th>
                            <th
                                className="py-3.5 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                scope="col"
                            >
                                Harga Jual Kasir
                            </th>
                            <th
                                className="py-3.5 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                scope="col"
                            >
                                Stok Siap Jual (Otomatis)
                            </th>
                            <th
                                className="py-3.5 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                scope="col"
                            >
                                Status Menu
                            </th>
                            <th
                                className="py-3.5 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase text-right"
                                scope="col"
                            >
                                Aksi
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant">
                        {loading && (
                            <tr>
                                <td
                                    className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={5}
                                >
                                    Memuat produk...
                                </td>
                            </tr>
                        )}
                        {!loading &&
                            products.map((product) => {
                                const badge = stockBadge(product.available_stock);

                                return (
                                    <tr
                                        className="hover:bg-surface-container-low/50 transition-colors"
                                        key={product.id}
                                    >
                                        <td className="py-4 px-6">
                                            <div className="flex items-center gap-3">
                                                <img
                                                    alt={product.name}
                                                    className="w-12 h-12 rounded-[6px] object-cover border border-outline-variant shrink-0"
                                                    loading="lazy"
                                                    src={productImage(product.image_url, product.name)}
                                                />
                                                <span className="font-title-md text-title-md text-on-surface">
                                                    {product.name}
                                                </span>
                                                <span className="inline-flex items-center px-2 py-0.5 rounded-lg bg-primary-fixed/40 text-primary-container font-label-md text-label-md">
                                                    {product.category}
                                                </span>
                                            </div>
                                        </td>
                                        <td className="py-4 px-6">
                                            <span className="font-body-md text-body-md font-medium text-on-surface tabular-nums">
                                                {formatRupiah(product.selling_price)}
                                            </span>
                                        </td>
                                        <td className="py-4 px-6">
                                            <span
                                                className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md tabular-nums ${stockToneClass[badge.tone]}`}
                                            >
                                                {badge.label}
                                            </span>
                                        </td>
                                        <td className="py-4 px-6">
                                            <div className="flex items-center gap-2.5">
                                                <button
                                                    aria-checked={product.is_active}
                                                    aria-label={`Status menu ${product.name}`}
                                                    className={`relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none disabled:cursor-not-allowed ${
                                                        product.is_active
                                                            ? 'bg-primary-container'
                                                            : 'bg-surface-container-highest'
                                                    }`}
                                                    disabled={!canManage}
                                                    role="switch"
                                                    type="button"
                                                    onClick={() => onToggleActive(product)}
                                                >
                                                    <span
                                                        className={`pointer-events-none inline-block h-4 w-4 transform rounded-full bg-on-primary shadow transition duration-200 ease-in-out ${
                                                            product.is_active ? 'translate-x-4' : 'translate-x-0'
                                                        }`}
                                                    ></span>
                                                </button>
                                                <span
                                                    className={`font-label-md text-label-md ${
                                                        product.is_active
                                                            ? 'text-primary-container'
                                                            : 'text-on-surface-variant'
                                                    }`}
                                                >
                                                    {product.is_active ? 'Aktif' : 'Nonaktif'}
                                                </span>
                                            </div>
                                        </td>
                                        <td className="py-4 px-6 text-right">
                                            {canManage && (
                                                <div className="inline-flex items-center gap-1">
                                                    <button
                                                        aria-label={`Edit ${product.name}`}
                                                        className="p-1.5 rounded-lg text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-colors"
                                                        title="Edit produk"
                                                        type="button"
                                                        onClick={() => onEdit(product)}
                                                    >
                                                        <span className="material-symbols-outlined text-[18px]">
                                                            edit
                                                        </span>
                                                    </button>
                                                    <button
                                                        aria-label={`Hapus ${product.name}`}
                                                        className="p-1.5 rounded-lg text-on-surface-variant hover:bg-error-container hover:text-on-error-container transition-colors"
                                                        title="Hapus produk"
                                                        type="button"
                                                        onClick={() => onDelete(product)}
                                                    >
                                                        <span className="material-symbols-outlined text-[18px]">
                                                            delete
                                                        </span>
                                                    </button>
                                                </div>
                                            )}
                                        </td>
                                    </tr>
                                );
                            })}
                        {!loading && products.length === 0 && (
                            <tr>
                                <td
                                    className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={5}
                                >
                                    Belum ada produk.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

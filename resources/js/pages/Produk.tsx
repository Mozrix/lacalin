import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent, ReactNode } from 'react';
import { router } from '@inertiajs/react';
import type { ResolvedComponent } from '@inertiajs/react';

import OwnerLayout from '../layouts/OwnerLayout';
import { apiDelete, apiGet, apiPost, apiPut, isAuthenticated } from '../lib/api';
import type { ProductStock } from '../lib/api';
import { formatRupiah, parseDigits, toNumber } from '../lib/format';
import { productImage } from '../lib/productImage';

type StockTone = 'ok' | 'critical' | 'out';

type Row = {
    id: string;
    name: string;
    category: string;
    image: string;
    price: number;
    hpp: number;
    stock: number | null;
    active: boolean;
};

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

function toRow(product: ProductStock): Row {
    return {
        id: product.id,
        name: product.name,
        category: product.category,
        image: productImage(product.image_url, product.name),
        price: toNumber(product.selling_price),
        hpp: toNumber(product.hpp_amount),
        stock: product.available_stock,
        active: product.is_active,
    };
}

const Produk: ResolvedComponent = () => {
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState('all');
    const [products, setProducts] = useState<Row[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [isFormOpen, setIsFormOpen] = useState(false);
    const [draftName, setDraftName] = useState('');
    const [draftPrice, setDraftPrice] = useState('');
    const [draftHpp, setDraftHpp] = useState('');
    const [draftCategory, setDraftCategory] = useState('Kopi');
    const [draftImage, setDraftImage] = useState('');
    const [imageError, setImageError] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);
    const fileInputRef = useRef<HTMLInputElement>(null);

    const load = useCallback(async () => {
        const result = await apiGet<ProductStock[]>('/api/v1/products');

        if (!result.ok) {
            setError(result.message);
            setLoading(false);

            if (result.message.includes('Sesi berakhir')) {
                router.visit('/login');
            }

            return;
        }

        setError(null);
        setProducts(result.data.map(toRow));
        setLoading(false);
    }, []);

    useEffect(() => {
        if (!isAuthenticated()) {
            router.visit('/login');

            return;
        }

        void load();
    }, [load]);

    const clearDraft = useCallback(() => {
        setDraftName('');
        setDraftPrice('');
        setDraftHpp('');
        setDraftCategory('Kopi');
        setImageError(null);
    }, []);

    const closeForm = useCallback(() => {
        setDraftImage('');
        setIsFormOpen(false);
        clearDraft();
    }, [clearDraft]);

    useEffect(() => {
        if (!isFormOpen) {
            return;
        }

        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                closeForm();
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [isFormOpen, closeForm]);

    const visibleProducts = useMemo(() => {
        const term = query.toLowerCase().trim();

        return products.filter((product) => {
            const matchesSearch = product.name.toLowerCase().includes(term);
            const matchesCategory = category === 'all' || product.category === category;

            return matchesSearch && matchesCategory;
        });
    }, [products, query, category]);

    async function toggleActive(row: Row) {
        const next = !row.active;
        setProducts((current) => current.map((item) => (item.id === row.id ? { ...item, active: next } : item)));

        const result = await apiPut<ProductStock>(`/api/v1/products/${row.id}`, { is_active: next });

        if (!result.ok) {
            setError(result.message);
            void load();
        }
    }

    async function removeProduct(row: Row) {
        const result = await apiDelete<null>(`/api/v1/products/${row.id}`);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setProducts((current) => current.filter((item) => item.id !== row.id));
    }

    function openForm() {
        setIsFormOpen(true);
    }

    function handleImageChange(event: ChangeEvent<HTMLInputElement>) {
        const file = event.target.files?.[0];

        if (!file) {
            return;
        }

        if (!file.type.startsWith('image/')) {
            setImageError('Format gambar tidak didukung. Gunakan JPG, PNG, atau JPEG.');
            return;
        }

        if (file.size > 2 * 1024 * 1024) {
            setImageError('Ukuran gambar melebihi 2MB.');
            return;
        }

        setImageError(null);

        const reader = new FileReader();
        reader.onload = () => setDraftImage(typeof reader.result === 'string' ? reader.result : '');
        reader.readAsDataURL(file);
    }

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        const name = draftName.trim();

        if (!name) {
            return;
        }

        setSaving(true);

        const result = await apiPost<ProductStock>('/api/v1/products', {
            category: draftCategory,
            name,
            image_url: draftImage,
            selling_price: parseDigits(draftPrice),
            hpp_amount: parseDigits(draftHpp),
            is_active: true,
        });

        setSaving(false);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setProducts((current) => [toRow(result.data), ...current]);
        setIsFormOpen(false);
        clearDraft();
        setDraftImage('');
    }

    return (
        <>
            {/* Top Header & Sub-Navigation */}
            <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
                <div className="flex flex-col sm:flex-row sm:items-center gap-4">
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">Manajemen Produk</h1>
                    <div
                        aria-label="Sub-navigasi Produk"
                        className="inline-flex items-center p-1 bg-surface-container-low border border-outline-variant rounded-lg"
                        role="tablist"
                    >
                        <button
                            aria-selected
                            className="px-3.5 py-1.5 rounded-lg bg-primary-container text-on-primary font-label-lg text-label-lg transition-all duration-150"
                            role="tab"
                            type="button"
                        >
                            Katalog Menu
                        </button>
                        <button
                            aria-selected={false}
                            className="px-3.5 py-1.5 rounded-lg text-on-surface-variant hover:text-on-surface font-label-lg text-label-lg transition-all duration-150"
                            role="tab"
                            type="button"
                        >
                            Kalkulator HPP &amp; Harga Jual
                        </button>
                    </div>
                </div>
                {/* Right Action Bar */}
                <div className="flex flex-wrap items-center gap-2">
                    {/* Search Input */}
                    <div className="relative flex-1 sm:flex-initial">
                        <span className="material-symbols-outlined text-on-surface-variant text-[18px] absolute left-3 top-1/2 -translate-y-1/2 pointer-events-none">
                            search
                        </span>
                        <input
                            className="w-full sm:w-56 pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-lg font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container transition-all"
                            placeholder="Cari nama menu..."
                            type="text"
                            value={query}
                            onChange={(event) => setQuery(event.target.value)}
                        />
                    </div>
                    {/* Category Dropdown */}
                    <select
                        aria-label="Filter Kategori"
                        className="py-2 pl-3 pr-8 bg-surface-container-lowest border border-outline-variant rounded-lg font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container transition-all"
                        value={category}
                        onChange={(event) => setCategory(event.target.value)}
                    >
                        <option value="all">Semua Kategori</option>
                        <option value="Kopi">Kopi</option>
                        <option value="Non-Kopi">Non-Kopi</option>
                    </select>
                    {/* Primary Button */}
                    <button
                        className="inline-flex items-center gap-1.5 px-4 py-2 bg-primary-container hover:bg-primary text-on-primary rounded-lg font-label-lg text-label-lg transition-all duration-150 active:scale-95 shadow-sm"
                        type="button"
                        onClick={openForm}
                    >
                        <span>+ Tambah Produk Baru</span>
                    </button>
                </div>
            </div>
            {error && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            {/* Clean Product Catalog Table Card */}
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
                            {visibleProducts.map((product) => {
                                const badge = stockBadge(product.stock);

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
                                                    src={product.image}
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
                                                {formatRupiah(product.price)}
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
                                                    aria-checked={product.active}
                                                    className={`relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none ${
                                                        product.active
                                                            ? 'bg-primary-container'
                                                            : 'bg-surface-container-highest'
                                                    }`}
                                                    role="switch"
                                                    type="button"
                                                    onClick={() => void toggleActive(product)}
                                                >
                                                    <span
                                                        className={`pointer-events-none inline-block h-4 w-4 transform rounded-full bg-on-primary shadow transition duration-200 ease-in-out ${
                                                            product.active ? 'translate-x-4' : 'translate-x-0'
                                                        }`}
                                                    ></span>
                                                </button>
                                                <span
                                                    className={`font-label-md text-label-md ${
                                                        product.active
                                                            ? 'text-primary-container'
                                                            : 'text-on-surface-variant'
                                                    }`}
                                                >
                                                    {product.active ? 'Aktif' : 'Nonaktif'}
                                                </span>
                                            </div>
                                        </td>
                                        <td className="py-4 px-6 text-right">
                                            <div className="inline-flex items-center gap-1">
                                                <button
                                                    aria-label={`Hapus ${product.name}`}
                                                    className="p-1.5 rounded-lg text-on-surface-variant hover:bg-error-container hover:text-on-error-container transition-colors"
                                                    type="button"
                                                    onClick={() => void removeProduct(product)}
                                                >
                                                    <span className="material-symbols-outlined text-[18px]">
                                                        delete
                                                    </span>
                                                </button>
                                            </div>
                                        </td>
                                    </tr>
                                );
                            })}
                            {!loading && visibleProducts.length === 0 && (
                                <tr>
                                    <td
                                        className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={5}
                                    >
                                        {loading ? 'Memuat produk...' : 'Belum ada produk.'}
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
            {isFormOpen && (
                <div
                    aria-labelledby="modal-tambah-produk-title"
                    aria-modal="true"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-[2px] p-4"
                    role="dialog"
                    onClick={closeForm}
                >
                    <div
                        className="w-full max-w-md bg-surface-container-lowest rounded-[10px] shadow-xl border border-outline-variant p-6"
                        onClick={(event) => event.stopPropagation()}
                    >
                        <div className="flex items-center justify-between mb-5">
                            <h2
                                className="font-headline-md text-headline-md text-primary-container"
                                id="modal-tambah-produk-title"
                            >
                                Tambah Produk Baru
                            </h2>
                            <button
                                aria-label="Tutup modal"
                                className="p-1 rounded-[6px] text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-colors"
                                type="button"
                                onClick={closeForm}
                            >
                                <span className="material-symbols-outlined text-[20px]">close</span>
                            </button>
                        </div>
                        <form className="space-y-4" onSubmit={handleSubmit}>
                            {/* Image Upload Dropzone */}
                            <div>
                                <label className="block font-label-md text-label-md text-on-surface mb-1.5">
                                    Gambar Produk
                                </label>
                                <button
                                    className="w-full border-dashed border-2 border-outline-variant rounded-[6px] p-4 text-center bg-surface-container-low hover:border-primary-container/40 transition-colors"
                                    type="button"
                                    onClick={() => fileInputRef.current?.click()}
                                >
                                    {draftImage ? (
                                        <img
                                            alt="Pratinjau produk"
                                            className="w-20 h-20 rounded-[6px] object-cover mx-auto border border-outline-variant"
                                            src={draftImage}
                                        />
                                    ) : (
                                        <>
                                            <span className="material-symbols-outlined text-[28px] text-primary-container mb-1 block">
                                                cloud_upload
                                            </span>
                                            <span className="block font-body-sm text-body-sm font-medium text-on-surface">
                                                Klik atau seret gambar ke sini
                                            </span>
                                            <span className="block font-label-sm text-label-sm text-on-surface-variant mt-0.5">
                                                Format didukung: JPG, PNG, JPEG (Maks. 2MB)
                                            </span>
                                        </>
                                    )}
                                </button>
                                <input
                                    accept="image/*"
                                    className="hidden"
                                    ref={fileInputRef}
                                    type="file"
                                    onChange={handleImageChange}
                                />
                                {imageError && (
                                    <p className="font-label-sm text-label-sm text-error mt-1.5">{imageError}</p>
                                )}
                            </div>
                            {/* Product Name */}
                            <div>
                                <label
                                    className="block font-label-md text-label-md text-on-surface mb-1.5"
                                    htmlFor="produk-nama"
                                >
                                    Nama Produk
                                </label>
                                <input
                                    className="w-full px-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container"
                                    id="produk-nama"
                                    placeholder="Contoh: Kopi Susu Aren"
                                    required
                                    type="text"
                                    value={draftName}
                                    onChange={(event) => setDraftName(event.target.value)}
                                />
                            </div>
                            {/* Category */}
                            <div>
                                <label
                                    className="block font-label-md text-label-md text-on-surface mb-1.5"
                                    htmlFor="produk-kategori"
                                >
                                    Kategori
                                </label>
                                <select
                                    className="w-full px-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container"
                                    id="produk-kategori"
                                    value={draftCategory}
                                    onChange={(event) => setDraftCategory(event.target.value)}
                                >
                                    <option value="Kopi">Kopi</option>
                                    <option value="Non-Kopi">Non-Kopi</option>
                                </select>
                            </div>
                            {/* Selling Price */}
                            <div>
                                <label
                                    className="block font-label-md text-label-md text-on-surface mb-1.5"
                                    htmlFor="produk-harga"
                                >
                                    Harga Jual
                                </label>
                                <div className="relative flex items-center">
                                    <span className="absolute left-3 font-body-md text-body-md font-medium text-on-surface-variant pointer-events-none">
                                        Rp
                                    </span>
                                    <input
                                        className="w-full pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container tabular-nums"
                                        id="produk-harga"
                                        inputMode="numeric"
                                        placeholder="18.000"
                                        type="text"
                                        value={draftPrice}
                                        onChange={(event) => setDraftPrice(event.target.value)}
                                    />
                                </div>
                            </div>
                            {/* HPP */}
                            <div>
                                <label
                                    className="block font-label-md text-label-md text-on-surface mb-1.5"
                                    htmlFor="produk-hpp"
                                >
                                    HPP / Modal Bahan per Porsi
                                </label>
                                <div className="relative flex items-center">
                                    <span className="absolute left-3 font-body-md text-body-md font-medium text-on-surface-variant pointer-events-none">
                                        Rp
                                    </span>
                                    <input
                                        className="w-full pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container tabular-nums"
                                        id="produk-hpp"
                                        inputMode="numeric"
                                        placeholder="6.000"
                                        type="text"
                                        value={draftHpp}
                                        onChange={(event) => setDraftHpp(event.target.value)}
                                    />
                                </div>
                            </div>
                            {/* Actions */}
                            <div className="flex justify-end gap-3 mt-6 pt-2">
                                <button
                                    className="px-4 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-label-md text-label-md font-semibold text-on-surface hover:bg-surface-container-low transition-colors"
                                    type="button"
                                    onClick={closeForm}
                                >
                                    Batal
                                </button>
                                <button
                                    className="px-4 py-2 bg-primary-container hover:bg-primary text-on-primary rounded-[6px] font-label-md text-label-md font-semibold transition-colors shadow-sm disabled:opacity-70"
                                    disabled={saving}
                                    type="submit"
                                >
                                    {saving ? 'Menyimpan...' : 'Simpan Produk'}
                                </button>
                            </div>
                        </form>
                    </div>
                </div>
            )}
        </>
    );
};

Produk.layout = (page: ReactNode) => (
    <OwnerLayout active="produk" section="Produk & HPP" title="Katalog Menu">
        {page}
    </OwnerLayout>
);

export default Produk;

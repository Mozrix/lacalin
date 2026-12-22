import { useEffect, useRef, useState } from 'react';
import type { ChangeEvent, FormEvent } from 'react';

import type { ProductStock } from '@/shared/lib/types';
import { parseDigits, toNumber } from '@/shared/lib/format';

export type ProductFormValues = {
    category: string;
    name: string;
    image_url: string;
    selling_price: number;
    hpp_amount: number;
    is_active: boolean;
};

type ProductFormModalProps = {
    product: ProductStock | null;
    saving: boolean;
    error: string | null;
    fieldErrors: Record<string, string[]>;
    onSubmit: (values: ProductFormValues) => void;
    onClose: () => void;
};

function moneyInput(value: string | null | undefined): string {
    const amount = Math.trunc(toNumber(value));

    return amount === 0 ? '' : amount.toLocaleString('id-ID');
}

export default function ProductFormModal({
    product,
    saving,
    error,
    fieldErrors,
    onSubmit,
    onClose,
}: ProductFormModalProps) {
    const editing = product !== null;
    const [name, setName] = useState(product?.name ?? '');
    const [category, setCategory] = useState(product?.category ?? 'Kopi');
    const [price, setPrice] = useState(moneyInput(product?.selling_price));
    const [hpp, setHpp] = useState(moneyInput(product?.hpp_amount));
    const [image, setImage] = useState(product?.image_url ?? '');
    const [imageError, setImageError] = useState<string | null>(null);
    const fileInputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape' && !saving) {
                onClose();
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [onClose, saving]);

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
        reader.onload = () => setImage(typeof reader.result === 'string' ? reader.result : '');
        reader.readAsDataURL(file);
    }

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (name.trim() === '') {
            return;
        }

        onSubmit({
            category,
            name: name.trim(),
            image_url: image,
            selling_price: parseDigits(price),
            hpp_amount: parseDigits(hpp),
            is_active: product?.is_active ?? true,
        });
    }

    const fieldMessage = (field: string): string | null => fieldErrors[field]?.[0] ?? null;

    return (
        <div
            aria-labelledby="modal-produk-title"
            aria-modal="true"
            className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 backdrop-blur-[2px] p-4"
            role="dialog"
            onClick={() => {
                if (!saving) {
                    onClose();
                }
            }}
        >
            <div
                className="w-full max-w-md max-h-[90vh] overflow-y-auto bg-surface-container-lowest rounded-[10px] shadow-xl border border-outline-variant p-6"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="flex items-center justify-between mb-5">
                    <h2 className="font-headline-md text-headline-md text-primary-container" id="modal-produk-title">
                        {editing ? 'Edit Produk' : 'Tambah Produk Baru'}
                    </h2>
                    <button
                        aria-label="Tutup modal"
                        className="p-1 rounded-[6px] text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-colors"
                        disabled={saving}
                        type="button"
                        onClick={onClose}
                    >
                        <span className="material-symbols-outlined text-[20px]">close</span>
                    </button>
                </div>
                <form className="space-y-4" onSubmit={handleSubmit}>
                    <div>
                        <label className="block font-label-md text-label-md text-on-surface mb-1.5">
                            Gambar Produk
                        </label>
                        <button
                            className="w-full border-dashed border-2 border-outline-variant rounded-[6px] p-4 text-center bg-surface-container-low hover:border-primary-container/40 transition-colors"
                            type="button"
                            onClick={() => fileInputRef.current?.click()}
                        >
                            {image !== '' ? (
                                <img
                                    alt="Pratinjau produk"
                                    className="w-20 h-20 rounded-[6px] object-cover mx-auto border border-outline-variant"
                                    src={image}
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
                        {imageError !== null && (
                            <p className="font-label-sm text-label-sm text-error mt-1.5">{imageError}</p>
                        )}
                    </div>
                    <div>
                        <label
                            className="block font-label-md text-label-md text-on-surface mb-1.5"
                            htmlFor="produk-nama"
                        >
                            Nama Produk
                        </label>
                        <input
                            className="w-full px-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container"
                            id="produk-nama"
                            placeholder="Contoh: Kopi Susu Aren"
                            required
                            type="text"
                            value={name}
                            onChange={(event) => setName(event.target.value)}
                        />
                        {fieldMessage('name') !== null && (
                            <p className="font-label-sm text-label-sm text-error mt-1">{fieldMessage('name')}</p>
                        )}
                    </div>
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
                            value={category}
                            onChange={(event) => setCategory(event.target.value)}
                        >
                            <option value="Kopi">Kopi</option>
                            <option value="Non-Kopi">Non-Kopi</option>
                        </select>
                        {fieldMessage('category') !== null && (
                            <p className="font-label-sm text-label-sm text-error mt-1">{fieldMessage('category')}</p>
                        )}
                    </div>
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
                                className="w-full pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container"
                                id="produk-harga"
                                inputMode="numeric"
                                placeholder="18.000"
                                type="text"
                                value={price}
                                onChange={(event) => setPrice(event.target.value)}
                            />
                        </div>
                        {fieldMessage('selling_price') !== null && (
                            <p className="font-label-sm text-label-sm text-error mt-1">
                                {fieldMessage('selling_price')}
                            </p>
                        )}
                    </div>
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
                                className="w-full pl-9 pr-3 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-1 focus:ring-primary-container"
                                id="produk-hpp"
                                inputMode="numeric"
                                placeholder="6.000"
                                type="text"
                                value={hpp}
                                onChange={(event) => setHpp(event.target.value)}
                            />
                        </div>
                        {fieldMessage('hpp_amount') !== null && (
                            <p className="font-label-sm text-label-sm text-error mt-1">{fieldMessage('hpp_amount')}</p>
                        )}
                    </div>
                    {error !== null && (
                        <p
                            className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                            role="alert"
                        >
                            {error}
                        </p>
                    )}
                    <div className="flex justify-end gap-3 mt-6 pt-2">
                        <button
                            className="px-4 py-2 bg-surface-container-lowest border border-outline-variant rounded-[6px] font-label-md text-label-md font-semibold text-on-surface hover:bg-surface-container-low transition-colors disabled:opacity-70"
                            disabled={saving}
                            type="button"
                            onClick={onClose}
                        >
                            Batal
                        </button>
                        <button
                            className="px-4 py-2 bg-primary-container hover:bg-primary text-on-primary rounded-[6px] font-label-md text-label-md font-semibold transition-colors shadow-sm disabled:opacity-70"
                            disabled={saving}
                            type="submit"
                        >
                            {saving ? 'Menyimpan...' : editing ? 'Simpan Perubahan' : 'Simpan Produk'}
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}

import { useCallback, useEffect, useMemo, useState } from 'react';
import type { ReactNode } from 'react';
import type { ResolvedComponent } from '@inertiajs/react';
import { router } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import type { ProductStock, RawMaterial, RestockRequestRow } from '@/shared/lib/types';
import { formatClock, toNumber } from '@/shared/lib/format';

type BaseUnit = 'gram' | 'ml' | 'pcs';
type StockUnit = 'Liter' | 'ml' | 'Kg' | 'Gram';
type StockStatus = 'aman' | 'menipis';

type MaterialRow = {
    id: string;
    name: string;
    unit: BaseUnit;
    stock: number;
    minStock: number;
};

type RecipeRow = {
    productId: string;
    name: string;
    dose: number;
    checked: boolean;
};

type Props = {
    materials: RawMaterial[];
    products: ProductStock[];
    restock_requests: RestockRequestRow[];
};

const stockUnits: StockUnit[] = ['Liter', 'ml', 'Kg', 'Gram'];

const unitLabel: Record<BaseUnit, string> = { gram: 'gr', ml: 'ml', pcs: 'pcs' };

const defaultDose = 100;

const statusBadge: Record<StockStatus, string> = {
    aman: 'bg-primary-fixed/60 text-on-primary-fixed',
    menipis: 'bg-error-container text-on-error-container',
};

const urgencyLabel: Record<RestockRequestRow['urgency'], string> = {
    LOW: 'Rendah',
    NORMAL: 'Normal',
    HIGH: 'Tinggi',
    URGENT: 'Mendesak',
};

const urgencyBadge: Record<RestockRequestRow['urgency'], string> = {
    LOW: 'bg-surface-container-high text-on-surface-variant',
    NORMAL: 'bg-secondary-fixed text-on-secondary-fixed',
    HIGH: 'bg-tertiary-fixed text-on-tertiary-fixed-variant',
    URGENT: 'bg-error-container text-on-error-container',
};

function toBase(qty: number, unit: StockUnit): { value: number; baseUnit: 'gram' | 'ml' } {
    if (unit === 'Liter') {
        return { value: qty * 1000, baseUnit: 'ml' };
    }

    if (unit === 'Kg') {
        return { value: qty * 1000, baseUnit: 'gram' };
    }

    if (unit === 'Gram') {
        return { value: qty, baseUnit: 'gram' };
    }

    return { value: qty, baseUnit: 'ml' };
}

function toMaterial(material: RawMaterial): MaterialRow {
    const unit = (material.base_unit as BaseUnit) ?? 'ml';

    return {
        id: material.id,
        name: material.name,
        unit,
        stock: toNumber(material.current_stock),
        minStock: toNumber(material.min_stock_alert),
    };
}

function formatNumber(value: number): string {
    return (Number.isInteger(value) ? value : Math.round(value * 100) / 100).toLocaleString('id-ID');
}

function materialStatus(material: MaterialRow): StockStatus {
    return material.stock <= material.minStock ? 'menipis' : 'aman';
}

const Gudang: ResolvedComponent = ({ materials: materialRows, products, restock_requests }: Props) => {
    const materials = useMemo(() => materialRows.map(toMaterial), [materialRows]);
    const [error, setError] = useState<string | null>(null);

    const [formOpen, setFormOpen] = useState(false);
    const [saving, setSaving] = useState(false);
    const [draftName, setDraftName] = useState('');
    const [draftStockQty, setDraftStockQty] = useState('5');
    const [draftStockUnit, setDraftStockUnit] = useState<StockUnit>('Liter');
    const [draftMinStock, setDraftMinStock] = useState('500');
    const [bulkDose, setBulkDose] = useState('120');
    const [rows, setRows] = useState<RecipeRow[]>([]);

    const [editTarget, setEditTarget] = useState<MaterialRow | null>(null);
    const [editName, setEditName] = useState('');
    const [editMinStock, setEditMinStock] = useState('');
    const [editing, setEditing] = useState(false);

    const [restockTarget, setRestockTarget] = useState<MaterialRow | null>(null);
    const [restockQty, setRestockQty] = useState('');
    const [restocking, setRestocking] = useState(false);
    const [fulfillingId, setFulfillingId] = useState<string | null>(null);

    const modalOpen = formOpen || editTarget !== null || restockTarget !== null;

    useEffect(() => {
        if (!modalOpen) {
            return;
        }

        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setFormOpen(false);
                setEditTarget(null);
                setRestockTarget(null);
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [modalOpen]);

    const baseStock = useMemo(
        () => toBase(Number(draftStockQty) || 0, draftStockUnit),
        [draftStockQty, draftStockUnit],
    );

    const allChecked = rows.length > 0 && rows.every((row) => row.checked);
    function openForm() {
        setDraftName('');
        setDraftStockQty('5');
        setDraftStockUnit('Liter');
        setDraftMinStock('500');
        setBulkDose('120');
        setRows(
            products.map((product) => ({
                productId: product.id,
                name: product.name,
                dose: defaultDose,
                checked: true,
            })),
        );
        setError(null);
        setFormOpen(true);
    }

    function openEdit(material: MaterialRow) {
        setEditName(material.name);
        setEditMinStock(String(material.minStock));
        setError(null);
        setEditTarget(material);
    }

    function openRestock(material: MaterialRow) {
        setRestockQty('');
        setError(null);
        setRestockTarget(material);
    }

    const toggleRow = useCallback((productId: string) => {
        setRows((current) =>
            current.map((row) =>
                row.productId === productId
                    ? { ...row, checked: !row.checked, dose: row.dose > 0 ? row.dose : defaultDose }
                    : row,
            ),
        );
    }, []);

    const updateDose = useCallback((productId: string, value: string) => {
        const dose = Math.max(0, Number(value) || 0);

        setRows((current) => current.map((row) => (row.productId === productId ? { ...row, dose } : row)));
    }, []);

    const applyBulk = useCallback(() => {
        const dose = Math.max(0, Number(bulkDose) || 0);

        setRows((current) => current.map((row) => (row.checked ? { ...row, dose } : row)));
    }, [bulkDose]);

    const toggleAll = useCallback(() => {
        const nextChecked = !allChecked;

        setRows((current) => current.map((row) => ({ ...row, checked: nextChecked })));
    }, [allChecked]);

    function handleSave() {
        const name = draftName.trim();

        if (!name) {
            setError('Nama bahan baku wajib diisi.');

            return;
        }

        setSaving(true);
        setError(null);

        const grouped = new Map<number, string[]>();
        for (const row of rows) {
            if (!row.checked || row.dose <= 0) {
                continue;
            }

            const ids = grouped.get(row.dose) ?? [];
            ids.push(row.productId);
            grouped.set(row.dose, ids);
        }

        const recipes = [...grouped.entries()].map(([quantity, productIds]) => ({
            product_ids: productIds,
            quantity_required: quantity,
        }));

        router.post(
            '/gudang',
            {
                name,
                base_unit: baseStock.baseUnit,
                current_stock: baseStock.value,
                min_stock_alert: Number(draftMinStock) || 0,
                recipes,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSaving(false);
                    setFormOpen(false);
                    setRows([]);
                },
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setError(Object.values(errors)[0] ?? 'Bahan baku tidak dapat disimpan.');
                },
            },
        );
    }

    function handleEdit() {
        if (editTarget === null) {
            return;
        }

        const name = editName.trim();

        if (!name) {
            setError('Nama bahan baku wajib diisi.');

            return;
        }

        setEditing(true);
        setError(null);

        router.put(
            `/gudang/${editTarget.id}`,
            { name, min_stock_alert: Number(editMinStock) || 0 },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setEditing(false);
                    setEditTarget(null);
                },
                onError: (errors: Record<string, string>) => {
                    setEditing(false);
                    setError(Object.values(errors)[0] ?? 'Bahan baku tidak dapat diperbarui.');
                },
            },
        );
    }

    function handleRestock() {
        if (restockTarget === null) {
            return;
        }

        const quantity = Number(restockQty) || 0;

        if (quantity <= 0) {
            setError('Jumlah restock harus lebih dari 0.');

            return;
        }

        setRestocking(true);
        setError(null);

        router.post(
            `/gudang/${restockTarget.id}/restock`,
            { quantity },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setRestocking(false);
                    setRestockTarget(null);
                },
                onError: (errors: Record<string, string>) => {
                    setRestocking(false);
                    setError(Object.values(errors)[0] ?? 'Stok tidak dapat ditambah.');
                },
            },
        );
    }

    function handleFulfil(request: RestockRequestRow) {
        if (fulfillingId !== null) {
            return;
        }

        setFulfillingId(request.id);
        setError(null);

        router.post(
            `/gudang/restock-requests/${request.id}/fulfill`,
            {},
            {
                preserveScroll: true,
                onSuccess: () => {
                    setFulfillingId(null);
                },
                onError: (errors: Record<string, string>) => {
                    setFulfillingId(null);
                    setError(Object.values(errors)[0] ?? 'Pengajuan restock tidak dapat ditandai selesai.');
                },
                onFinish: () => {
                    setFulfillingId(null);
                },
            },
        );
    }
    return (
        <>
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">Daftar Bahan Baku</h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        Stok bahan adalah sumber kebenaran untuk pemotongan otomatis dan HPP tiap menu.
                    </p>
                </div>
                <button
                    className="inline-flex items-center gap-1.5 px-4 py-2 bg-primary-container hover:bg-primary text-on-primary rounded-lg font-label-lg text-label-lg transition-all duration-150 active:scale-95 shadow-sm self-start"
                    type="button"
                    onClick={openForm}
                >
                    <span className="material-symbols-outlined text-[18px]">add</span>
                    Tambah Bahan Baku
                </button>
            </div>
            {error && !modalOpen && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
                <div className="px-6 py-4 border-b border-outline-variant flex items-center justify-between bg-surface-container-low">
                    <span className="font-title-md text-title-md text-on-surface">Daftar Bahan Baku Utama</span>
                    <span className="font-label-md text-label-md text-on-surface-variant">
                        {materials.length} item ditampilkan
                    </span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left border-collapse">
                        <thead>
                            <tr className="bg-surface-container-low border-b border-outline-variant">
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Nama Bahan Baku
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Stok Tersedia
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Status
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Aksi Cepat
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-outline-variant">
                            {materials.map((material) => {
                                const badge = materialStatus(material);

                                return (
                                    <tr
                                        className="hover:bg-surface-container-low/50 transition-colors"
                                        key={material.id}
                                    >
                                        <td className="py-4 px-6">
                                            <button
                                                className="font-body-md text-body-md font-medium text-on-surface hover:text-primary-container transition-colors"
                                                type="button"
                                                onClick={() => openEdit(material)}
                                            >
                                                {material.name}
                                            </button>
                                        </td>
                                        <td className="py-4 px-6 font-body-md text-body-md text-on-surface tabular-nums">
                                            {formatNumber(material.stock)} {unitLabel[material.unit]}
                                        </td>
                                        <td className="py-4 px-6">
                                            <span
                                                className={`px-2.5 py-1 rounded-lg font-label-md text-label-md ${statusBadge[badge]}`}
                                            >
                                                {badge === 'aman' ? 'Aman' : 'Menipis'}
                                            </span>
                                        </td>
                                        <td className="py-4 px-6 text-right">
                                            <button
                                                className="px-3 py-1.5 rounded-lg border border-outline-variant bg-surface-container-lowest text-on-surface font-label-md text-label-md hover:bg-surface-container-low transition-colors"
                                                type="button"
                                                onClick={() => openRestock(material)}
                                            >
                                                Quick Restock
                                            </button>
                                        </td>
                                    </tr>
                                );
                            })}
                            {materials.length === 0 && (
                                <tr>
                                    <td
                                        className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={4}
                                    >
                                        Belum ada bahan baku. Tekan “Tambah Bahan Baku” untuk memulai.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
            <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
                <div className="px-6 py-4 border-b border-outline-variant flex flex-col sm:flex-row sm:items-center justify-between gap-3 bg-surface-container-low">
                    <div>
                        <span className="font-title-md text-title-md text-on-surface">
                            Pengajuan Restock dari Kasir
                        </span>
                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                            Daftar bahan yang diminta kasir untuk segera dibeli.
                        </p>
                    </div>
                    <span className="font-label-md text-label-md text-on-surface-variant">
                        {restock_requests.length} menunggu
                    </span>
                </div>
                <div className="overflow-x-auto">
                    <table className="w-full text-left border-collapse">
                        <thead>
                            <tr className="bg-surface-container-low border-b border-outline-variant">
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Bahan Baku
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Jumlah Diminta
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Urgensi
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Diminta Oleh
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Catatan
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                    Waktu
                                </th>
                                <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                    Aksi
                                </th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-outline-variant/60">
                            {restock_requests.map((request) => (
                                <tr className="hover:bg-surface-container-low/60 transition-colors" key={request.id}>
                                    <td className="py-4 px-6 font-body-md text-body-md font-medium text-on-surface">
                                        {request.material_name}
                                    </td>
                                    <td className="py-4 px-6 font-body-md text-body-md text-on-surface tabular-nums">
                                        {formatNumber(toNumber(request.requested_qty))} {unitLabel[request.unit]}
                                    </td>
                                    <td className="py-4 px-6">
                                        <span
                                            className={`px-2.5 py-1 rounded-lg font-label-md text-label-md ${urgencyBadge[request.urgency]}`}
                                        >
                                            {urgencyLabel[request.urgency]}
                                        </span>
                                    </td>
                                    <td className="py-4 px-6 font-body-md text-body-md text-on-surface-variant">
                                        {request.requested_by_name ?? '—'}
                                    </td>
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant">
                                        {request.note ?? '—'}
                                    </td>
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                        {formatClock(request.created_at)}
                                    </td>
                                    <td className="py-4 px-6 text-right">
                                        {request.status === 'PENDING' ? (
                                            <button
                                                className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-[6px] bg-primary-container hover:bg-primary text-on-primary font-label-md text-label-md transition-all duration-150 active:scale-95 shadow-sm disabled:opacity-60 disabled:cursor-not-allowed"
                                                type="button"
                                                disabled={fulfillingId !== null}
                                                onClick={() => handleFulfil(request)}
                                            >
                                                <span className="material-symbols-outlined text-[16px]">
                                                    {fulfillingId === request.id ? 'progress_activity' : 'check'}
                                                </span>
                                                {fulfillingId === request.id ? 'Menyimpan...' : 'Selesai'}
                                            </button>
                                        ) : (
                                            <span
                                                className={`inline-flex items-center gap-1 px-2.5 py-1 rounded-[6px] font-label-md text-label-md ${request.status === 'FULFILLED' ? 'bg-primary-fixed/60 text-on-primary-fixed' : 'bg-error-container text-on-error-container'}`}
                                            >
                                                <span className="material-symbols-outlined text-[16px]">
                                                    {request.status === 'FULFILLED' ? 'check_circle' : 'block'}
                                                </span>
                                                {request.status === 'FULFILLED' ? 'Selesai' : 'Ditolak'}
                                            </span>
                                        )}
                                    </td>
                                </tr>
                            ))}
                            {restock_requests.length === 0 && (
                                <tr>
                                    <td
                                        className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                        colSpan={7}
                                    >
                                        Tidak ada pengajuan restock yang menunggu.
                                    </td>
                                </tr>
                            )}
                        </tbody>
                    </table>
                </div>
            </section>
            {formOpen && (
                <div
                    aria-modal="true"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-on-background/30 backdrop-blur-[2px] p-4"
                    role="dialog"
                    onClick={() => setFormOpen(false)}
                >
                    <div
                        className="w-full max-w-[880px] bg-surface-container-lowest border border-outline-variant rounded-xl shadow-2xl overflow-hidden flex flex-col max-h-[92vh]"
                        onClick={(event) => event.stopPropagation()}
                    >
                        <div className="px-6 py-4 border-b border-outline-variant flex items-center justify-between bg-surface-container-lowest shrink-0">
                            <div className="flex items-center gap-3">
                                <div className="w-9 h-9 rounded-lg bg-primary-fixed/50 text-primary-container flex items-center justify-center">
                                    <span className="material-symbols-outlined text-xl">science</span>
                                </div>
                                <div>
                                    <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                        Tambah Bahan Baku &amp; Atur Takaran Resep
                                    </h2>
                                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                                        Hubungkan stok gudang langsung ke menu POS untuk hitung HPP otomatis
                                    </p>
                                </div>
                            </div>
                            <button
                                aria-label="Tutup"
                                className="w-8 h-8 rounded-lg flex items-center justify-center text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-colors"
                                type="button"
                                onClick={() => setFormOpen(false)}
                            >
                                <span className="material-symbols-outlined text-xl">close</span>
                            </button>
                        </div>
                        <div className="flex flex-col md:flex-row flex-1 overflow-y-auto">
                            <div className="w-full md:w-[38%] bg-surface-container-low border-b md:border-b-0 md:border-r border-outline-variant p-6 flex flex-col gap-5 shrink-0">
                                <span className="font-label-sm text-label-sm text-on-surface-variant uppercase tracking-wider">
                                    Detail Bahan Baku
                                </span>
                                <div className="flex flex-col gap-1.5">
                                    <label
                                        className="font-label-lg text-label-lg text-on-surface"
                                        htmlFor="ingredient-name"
                                    >
                                        Nama Bahan Baku
                                    </label>
                                    <input
                                        className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none transition-all"
                                        id="ingredient-name"
                                        placeholder="Contoh: Susu UHT Full Cream"
                                        type="text"
                                        value={draftName}
                                        onChange={(event) => setDraftName(event.target.value)}
                                    />
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <label className="font-label-lg text-label-lg text-on-surface" htmlFor="stock-qty">
                                        Stok Awal Gudang
                                    </label>
                                    <div className="flex gap-2">
                                        <input
                                            className="w-1/2 h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none transition-all"
                                            id="stock-qty"
                                            min={0}
                                            step="any"
                                            type="number"
                                            value={draftStockQty}
                                            onChange={(event) => setDraftStockQty(event.target.value)}
                                        />
                                        <select
                                            className="w-1/2 h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none transition-all"
                                            id="stock-unit"
                                            value={draftStockUnit}
                                            onChange={(event) => setDraftStockUnit(event.target.value as StockUnit)}
                                        >
                                            {stockUnits.map((unit) => (
                                                <option key={unit} value={unit}>
                                                    {unit}
                                                </option>
                                            ))}
                                        </select>
                                    </div>
                                    <div className="mt-1.5 px-3 py-2.5 rounded-lg bg-primary-fixed/50 border border-primary-fixed-dim/60 flex items-center gap-2">
                                        <span
                                            className="material-symbols-outlined text-primary-container text-lg shrink-0"
                                            style={{ fontVariationSettings: "'FILL' 1" }}
                                        >
                                            check_circle
                                        </span>
                                        <p className="font-body-sm text-body-sm text-on-primary-fixed tabular-nums">
                                            Tersimpan dalam satuan dasar:{' '}
                                            <strong className="font-semibold">
                                                {formatNumber(baseStock.value)} {unitLabel[baseStock.baseUnit]}
                                            </strong>
                                        </p>
                                    </div>
                                </div>
                                <div className="flex flex-col gap-1.5">
                                    <label className="font-label-lg text-label-lg text-on-surface" htmlFor="min-stock">
                                        Batas Peringatan Stok Kritis
                                    </label>
                                    <div className="relative flex items-center">
                                        <input
                                            className="w-full h-10 pl-3 pr-14 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none transition-all"
                                            id="min-stock"
                                            min={0}
                                            type="number"
                                            value={draftMinStock}
                                            onChange={(event) => setDraftMinStock(event.target.value)}
                                        />
                                        <span className="absolute right-3 font-label-md text-label-md text-on-surface-variant pointer-events-none">
                                            {unitLabel[baseStock.baseUnit]}
                                        </span>
                                    </div>
                                    <span className="font-body-sm text-body-sm text-on-surface-variant">
                                        Notifikasi muncul saat stok di bawah batas ini.
                                    </span>
                                </div>
                            </div>
                            <div className="w-full md:w-[62%] bg-surface-container-lowest p-6 flex flex-col gap-4">
                                <div className="p-3.5 rounded-xl bg-primary-fixed/40 border border-primary-fixed-dim/50 flex flex-wrap items-center justify-between gap-3">
                                    <span className="font-label-lg text-label-lg text-on-primary-fixed">
                                        Terapkan Takaran Massal ke Produk Terpilih:
                                    </span>
                                    <div className="flex items-center gap-2">
                                        <div className="relative flex items-center">
                                            <input
                                                className="w-24 h-9 pl-3 pr-8 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-secondary focus:ring-2 focus:ring-secondary/15 focus:outline-none"
                                                id="bulk-dose-input"
                                                min={0}
                                                type="number"
                                                value={bulkDose}
                                                onChange={(event) => setBulkDose(event.target.value)}
                                            />
                                            <span className="absolute right-2.5 font-label-md text-label-md text-on-surface-variant pointer-events-none">
                                                {unitLabel[baseStock.baseUnit]}
                                            </span>
                                        </div>
                                        <button
                                            className="h-9 px-4 rounded-lg bg-secondary text-on-secondary font-label-lg text-label-lg hover:bg-on-secondary-fixed-variant transition-colors active:scale-95"
                                            id="apply-bulk-btn"
                                            type="button"
                                            onClick={applyBulk}
                                        >
                                            Terapkan
                                        </button>
                                    </div>
                                </div>
                                <div className="border border-outline-variant rounded-xl overflow-hidden flex-1">
                                    <table className="w-full text-left border-collapse">
                                        <thead>
                                            <tr className="bg-surface-container-low border-b border-outline-variant">
                                                <th className="py-2.5 pl-4 pr-2 w-10">
                                                    <input
                                                        aria-label="Pilih semua produk"
                                                        checked={allChecked}
                                                        className="w-4 h-4 shrink-0 rounded border-outline-variant accent-[#1b4332] cursor-pointer"
                                                        id="select-all-products"
                                                        type="checkbox"
                                                        onChange={toggleAll}
                                                    />
                                                </th>
                                                <th className="py-2.5 px-2 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                                    Produk Menu
                                                </th>
                                                <th className="py-2.5 px-2 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                                    Takaran / Porsi
                                                </th>
                                                <th className="py-2.5 pl-2 pr-4 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                                    Estimasi
                                                </th>
                                            </tr>
                                        </thead>
                                        <tbody className="divide-y divide-outline-variant">
                                            {rows.map((row) => {
                                                const portions =
                                                    row.dose > 0 ? Math.floor(baseStock.value / row.dose) : 0;

                                                return (
                                                    <tr
                                                        className={`transition-colors ${
                                                            row.checked
                                                                ? 'bg-primary-fixed/30'
                                                                : 'bg-surface-container-lowest'
                                                        }`}
                                                        key={row.productId}
                                                    >
                                                        <td className="py-3 pl-4 pr-2">
                                                            <input
                                                                aria-label={`Gunakan ${row.name}`}
                                                                checked={row.checked}
                                                                className="w-4 h-4 shrink-0 rounded border-outline-variant accent-[#1b4332] cursor-pointer"
                                                                type="checkbox"
                                                                onChange={() => toggleRow(row.productId)}
                                                            />
                                                        </td>
                                                        <td
                                                            className={`py-3 px-2 font-body-md text-body-md font-medium ${
                                                                row.checked
                                                                    ? 'text-on-surface'
                                                                    : 'text-on-surface-variant'
                                                            }`}
                                                        >
                                                            {row.name}
                                                        </td>
                                                        <td className="py-3 px-2">
                                                            <div className="relative inline-flex items-center">
                                                                <input
                                                                    className={`dose-input w-24 h-8 pl-2.5 pr-7 rounded-lg border border-outline-variant font-body-sm text-body-sm tabular-nums focus:border-primary-container focus:outline-none ${
                                                                        row.checked
                                                                            ? 'bg-surface-container-lowest text-on-surface'
                                                                            : 'bg-surface-container-low text-on-surface-variant cursor-not-allowed'
                                                                    }`}
                                                                    disabled={!row.checked}
                                                                    min={0}
                                                                    type="number"
                                                                    value={row.dose}
                                                                    onChange={(event) =>
                                                                        updateDose(row.productId, event.target.value)
                                                                    }
                                                                />
                                                                <span className="absolute right-2 font-label-sm text-label-sm text-on-surface-variant">
                                                                    {unitLabel[baseStock.baseUnit]}
                                                                </span>
                                                            </div>
                                                        </td>
                                                        <td className="py-3 pl-2 pr-4 text-right">
                                                            {row.checked ? (
                                                                <span
                                                                    className={`inline-flex items-center px-2.5 py-1 rounded-full font-label-md text-label-md tabular-nums ${
                                                                        row.dose >= 120
                                                                            ? 'bg-secondary/10 text-secondary'
                                                                            : 'bg-primary-fixed/70 text-on-primary-fixed'
                                                                    }`}
                                                                >
                                                                    Estimasi: {portions} porsi
                                                                </span>
                                                            ) : (
                                                                <span className="font-body-sm text-body-sm text-on-surface-variant">
                                                                    Tidak memakai bahan ini
                                                                </span>
                                                            )}
                                                        </td>
                                                    </tr>
                                                );
                                            })}
                                            {rows.length === 0 && (
                                                <tr>
                                                    <td
                                                        className="py-6 px-4 text-center font-body-sm text-body-sm text-on-surface-variant"
                                                        colSpan={4}
                                                    >
                                                        Belum ada produk untuk dipetakan.
                                                    </td>
                                                </tr>
                                            )}
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        </div>
                        {error && (
                            <div
                                className="mx-6 mt-4 rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        <div className="px-6 py-4 border-t border-outline-variant bg-surface-container-lowest flex items-center justify-end gap-3 shrink-0">
                            <button
                                className="px-4 py-2.5 rounded-lg text-primary-container font-label-lg text-label-lg hover:bg-primary-fixed/40 transition-colors"
                                type="button"
                                onClick={() => setFormOpen(false)}
                            >
                                Batal
                            </button>
                            <button
                                className="px-5 py-2.5 rounded-lg bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors shadow-sm active:scale-95 disabled:opacity-70"
                                type="button"
                                disabled={saving}
                                onClick={() => handleSave()}
                            >
                                {saving ? 'Menyimpan...' : 'Simpan Bahan & Aktifkan Resep'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
            {editTarget && (
                <div
                    aria-modal="true"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-on-background/30 backdrop-blur-[2px] p-4"
                    role="dialog"
                    onClick={() => setEditTarget(null)}
                >
                    <div
                        className="w-full max-w-[440px] bg-surface-container-lowest border border-outline-variant rounded-xl shadow-2xl p-6"
                        onClick={(event) => event.stopPropagation()}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <div>
                                <h2 className="font-headline-sm text-headline-sm text-on-surface">Ubah Bahan Baku</h2>
                                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">
                                    Perbarui nama dan batas peringatan stok kritis.
                                </p>
                            </div>
                            <button
                                aria-label="Tutup"
                                className="p-1 rounded-lg text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface"
                                type="button"
                                onClick={() => setEditTarget(null)}
                            >
                                <span className="material-symbols-outlined text-[20px]">close</span>
                            </button>
                        </div>
                        {error && (
                            <div
                                className="mt-4 rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        <div className="mt-4 space-y-4">
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="edit-name"
                                >
                                    Nama Bahan Baku
                                </label>
                                <input
                                    className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                    id="edit-name"
                                    type="text"
                                    value={editName}
                                    onChange={(event) => setEditName(event.target.value)}
                                />
                            </div>
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="edit-min"
                                >
                                    Batas Peringatan Stok Kritis
                                </label>
                                <div className="relative flex items-center">
                                    <input
                                        className="w-full h-10 pl-3 pr-14 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                        id="edit-min"
                                        min={0}
                                        type="number"
                                        value={editMinStock}
                                        onChange={(event) => setEditMinStock(event.target.value)}
                                    />
                                    <span className="absolute right-3 font-label-md text-label-md text-on-surface-variant pointer-events-none">
                                        {unitLabel[editTarget.unit]}
                                    </span>
                                </div>
                            </div>
                            <p className="font-body-sm text-body-sm text-on-surface-variant">
                                Stok saat ini: {formatNumber(editTarget.stock)} {unitLabel[editTarget.unit]}
                            </p>
                        </div>
                        <div className="mt-6 flex items-center justify-end gap-2">
                            <button
                                className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={() => setEditTarget(null)}
                            >
                                Batal
                            </button>
                            <button
                                className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors disabled:opacity-70"
                                type="button"
                                disabled={editing}
                                onClick={() => handleEdit()}
                            >
                                {editing ? 'Menyimpan...' : 'Simpan Perubahan'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
            {restockTarget && (
                <div
                    aria-modal="true"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-on-background/30 backdrop-blur-[2px] p-4"
                    role="dialog"
                    onClick={() => setRestockTarget(null)}
                >
                    <div
                        className="w-full max-w-[400px] bg-surface-container-lowest border border-outline-variant rounded-xl shadow-2xl p-6"
                        onClick={(event) => event.stopPropagation()}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <div>
                                <h2 className="font-headline-sm text-headline-sm text-on-surface">Quick Restock</h2>
                                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">
                                    {restockTarget.name}
                                </p>
                            </div>
                            <button
                                aria-label="Tutup"
                                className="p-1 rounded-lg text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface"
                                type="button"
                                onClick={() => setRestockTarget(null)}
                            >
                                <span className="material-symbols-outlined text-[20px]">close</span>
                            </button>
                        </div>
                        {error && (
                            <div
                                className="mt-4 rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        <div className="mt-4 rounded-lg bg-surface-container-low px-3 py-2.5 font-body-sm text-body-sm text-on-surface-variant">
                            Stok saat ini:{' '}
                            <strong className="font-semibold text-on-surface">
                                {formatNumber(restockTarget.stock)} {unitLabel[restockTarget.unit]}
                            </strong>
                        </div>
                        <div className="mt-4">
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="restock-qty"
                            >
                                Jumlah Masuk
                            </label>
                            <div className="relative flex items-center">
                                <input
                                    autoFocus
                                    className="w-full h-10 pl-3 pr-14 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                    id="restock-qty"
                                    min={0}
                                    placeholder="0"
                                    step="any"
                                    type="number"
                                    value={restockQty}
                                    onChange={(event) => setRestockQty(event.target.value)}
                                />
                                <span className="absolute right-3 font-label-md text-label-md text-on-surface-variant pointer-events-none">
                                    {unitLabel[restockTarget.unit]}
                                </span>
                            </div>
                        </div>
                        <div className="mt-6 flex items-center justify-end gap-2">
                            <button
                                className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={() => setRestockTarget(null)}
                            >
                                Batal
                            </button>
                            <button
                                className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors disabled:opacity-70"
                                type="button"
                                disabled={restocking}
                                onClick={() => handleRestock()}
                            >
                                {restocking ? 'Menyimpan...' : 'Tambah Stok'}
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </>
    );
};

Gudang.layout = (page: ReactNode) => (
    <OwnerLayout active="gudang" section="Gudang Bahan Baku" title="Daftar Bahan Baku">
        {page}
    </OwnerLayout>
);

export default Gudang;

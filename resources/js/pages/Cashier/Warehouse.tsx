import { useState } from 'react';
import { router } from '@inertiajs/react';

import CashierLayout from '@/app/layouts/CashierLayout';
import WarehouseKpiCards from '@/components/cashiers/WarehouseKpiCards';
import WarehouseStockTable from '@/components/cashiers/WarehouseStockTable';
import Dialog from '@/shared/components/ui/Dialog';
import { toNumber } from '@/shared/lib/format';
import type { AdjustmentKind, CashierMaterial, RestockUrgency, WarehouseSummary } from '@/shared/lib/types';

type Props = {
    materials: CashierMaterial[];
    summary: WarehouseSummary;
};

const adjustmentOptions: { value: AdjustmentKind; label: string; hint: string }[] = [
    { value: 'IN', label: 'Barang Masuk', hint: 'Menambah stok fisik yang baru dibeli.' },
    { value: 'DAMAGE', label: 'Rusak / Tumpah', hint: 'Mengurangi stok yang rusak atau tumpah.' },
    { value: 'OPNAME', label: 'Koreksi Opname', hint: 'Menyetel stok ke jumlah hasil hitung fisik.' },
];

const urgencyOptions: { value: RestockUrgency; label: string }[] = [
    { value: 'LOW', label: 'Rendah' },
    { value: 'NORMAL', label: 'Normal' },
    { value: 'HIGH', label: 'Tinggi' },
    { value: 'URGENT', label: 'Mendesak' },
];

const unitLabel: Record<CashierMaterial['unit'], string> = { gram: 'gr', ml: 'ml', pcs: 'pcs' };

function formatStock(value: number): string {
    return (Number.isInteger(value) ? value : Math.round(value * 100) / 100).toLocaleString('id-ID');
}

export default function Warehouse({ materials, summary }: Props) {
    const [adjustTarget, setAdjustTarget] = useState<CashierMaterial | null>(null);
    const [adjustKind, setAdjustKind] = useState<AdjustmentKind>('IN');
    const [adjustQty, setAdjustQty] = useState('');
    const [adjustNote, setAdjustNote] = useState('');
    const [restockTarget, setRestockTarget] = useState<CashierMaterial | null>(null);
    const [restockQty, setRestockQty] = useState('');
    const [restockUrgency, setRestockUrgency] = useState<RestockUrgency>('NORMAL');
    const [restockNote, setRestockNote] = useState('');
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);

    function closeDialogs() {
        setAdjustTarget(null);
        setRestockTarget(null);
        setError(null);
    }

    function openAdjust(material: CashierMaterial) {
        setAdjustTarget(material);
        setAdjustKind('IN');
        setAdjustQty('');
        setAdjustNote('');
        setError(null);
    }

    function openRestock(material: CashierMaterial) {
        setRestockTarget(material);
        setRestockQty('');
        setRestockUrgency('NORMAL');
        setRestockNote('');
        setError(null);
    }

    function submitAdjust() {
        if (adjustTarget === null || saving) {
            return;
        }

        const quantity = Number(adjustQty) || 0;
        const note = adjustNote.trim();

        if (note === '') {
            setError('Catatan wajib diisi.');

            return;
        }
        if (adjustKind !== 'OPNAME' && quantity <= 0) {
            setError('Jumlah harus lebih dari 0.');

            return;
        }
        if (adjustKind === 'OPNAME' && quantity < 0) {
            setError('Jumlah hasil hitung fisik tidak boleh negatif.');

            return;
        }

        setSaving(true);
        setError(null);

        router.post(
            '/cashier/warehouse/adjust',
            {
                ingredient_id: adjustTarget.id,
                adjustment_type: adjustKind,
                quantity,
                note,
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSaving(false);
                    setAdjustTarget(null);
                },
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setError(Object.values(errors)[0] ?? 'Stok tidak dapat diperbarui.');
                },
            },
        );
    }

    function submitRestock() {
        if (restockTarget === null || saving) {
            return;
        }

        const quantity = Number(restockQty) || 0;

        if (quantity <= 0) {
            setError('Jumlah restock harus lebih dari 0.');

            return;
        }

        const note = restockNote.trim();

        setSaving(true);
        setError(null);

        router.post(
            '/cashier/restock-requests',
            {
                ingredient_id: restockTarget.id,
                requested_qty: quantity,
                urgency: restockUrgency,
                ...(note === '' ? {} : { note }),
            },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSaving(false);
                    setRestockTarget(null);
                },
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setError(Object.values(errors)[0] ?? 'Pengajuan restock tidak dapat dikirim.');
                },
            },
        );
    }

    return (
        <CashierLayout
            active="gudang"
            section="Gudang"
            title="Stok Bahan Baku"
            subtitle="Catat stok fisik dan ajukan restock ke Owner."
        >
            <div>
                <h1 className="font-headline-lg text-headline-lg text-on-surface">Stok Bahan Baku</h1>
                <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                    Stok fisik yang Anda catat langsung masuk ke buku besar gudang.
                </p>
            </div>
            <WarehouseKpiCards summary={summary} />
            <WarehouseStockTable materials={materials} onAdjust={openAdjust} onRestock={openRestock} />
            {adjustTarget && (
                <Dialog
                    description={`${adjustTarget.name} • stok saat ini ${formatStock(toNumber(adjustTarget.current_stock))} ${unitLabel[adjustTarget.unit]}`}
                    icon="tune"
                    title="Sesuaikan Stok Fisik"
                    onClose={closeDialogs}
                >
                    <div className="space-y-4">
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="adjust-kind"
                            >
                                Jenis Penyesuaian
                            </label>
                            <select
                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                id="adjust-kind"
                                value={adjustKind}
                                onChange={(event) => setAdjustKind(event.target.value as AdjustmentKind)}
                            >
                                {adjustmentOptions.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                            <p className="mt-1 font-body-sm text-body-sm text-on-surface-variant">
                                {adjustmentOptions.find((option) => option.value === adjustKind)?.hint}
                            </p>
                        </div>
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="adjust-qty"
                            >
                                {adjustKind === 'OPNAME' ? 'Jumlah Hasil Hitung Fisik' : 'Jumlah'}
                            </label>
                            <div className="relative flex items-center">
                                <input
                                    className="w-full h-10 pl-3 pr-14 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md tabular-nums focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                    id="adjust-qty"
                                    min={0}
                                    placeholder="0"
                                    step="any"
                                    type="number"
                                    value={adjustQty}
                                    onChange={(event) => setAdjustQty(event.target.value)}
                                />
                                <span className="absolute right-3 font-label-md text-label-md text-on-surface-variant pointer-events-none">
                                    {unitLabel[adjustTarget.unit]}
                                </span>
                            </div>
                        </div>
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="adjust-note"
                            >
                                Catatan
                            </label>
                            <input
                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                id="adjust-note"
                                maxLength={255}
                                placeholder={
                                    adjustKind === 'DAMAGE'
                                        ? 'Contoh: Tumpah saat persiapan'
                                        : 'Contoh: Setoran supplier pagi'
                                }
                                type="text"
                                value={adjustNote}
                                onChange={(event) => setAdjustNote(event.target.value)}
                            />
                        </div>
                        {error && (
                            <div
                                className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        <div className="flex items-center justify-end gap-2 pt-2">
                            <button
                                className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={closeDialogs}
                            >
                                Batal
                            </button>
                            <button
                                className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors disabled:opacity-70"
                                disabled={saving}
                                type="button"
                                onClick={() => submitAdjust()}
                            >
                                {saving ? 'Menyimpan...' : 'Simpan Penyesuaian'}
                            </button>
                        </div>
                    </div>
                </Dialog>
            )}
            {restockTarget && (
                <Dialog
                    description={`${restockTarget.name} • stok saat ini ${formatStock(toNumber(restockTarget.current_stock))} ${unitLabel[restockTarget.unit]}`}
                    icon="add_shopping_cart"
                    title="Ajukan Restock ke Owner"
                    onClose={closeDialogs}
                >
                    <div className="space-y-4">
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="restock-qty"
                            >
                                Jumlah Diminta
                            </label>
                            <div className="relative flex items-center">
                                <input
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
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="restock-urgency"
                            >
                                Urgensi
                            </label>
                            <select
                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                id="restock-urgency"
                                value={restockUrgency}
                                onChange={(event) => setRestockUrgency(event.target.value as RestockUrgency)}
                            >
                                {urgencyOptions.map((option) => (
                                    <option key={option.value} value={option.value}>
                                        {option.label}
                                    </option>
                                ))}
                            </select>
                        </div>
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="restock-note"
                            >
                                Catatan (opsional)
                            </label>
                            <input
                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface font-body-md text-body-md focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                                id="restock-note"
                                maxLength={255}
                                placeholder="Contoh: Sisa cukup untuk besok pagi"
                                type="text"
                                value={restockNote}
                                onChange={(event) => setRestockNote(event.target.value)}
                            />
                        </div>
                        {error && (
                            <div
                                className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        <div className="flex items-center justify-end gap-2 pt-2">
                            <button
                                className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={closeDialogs}
                            >
                                Batal
                            </button>
                            <button
                                className="px-4 py-2 rounded-lg bg-secondary text-on-secondary hover:bg-on-secondary-fixed-variant font-label-lg text-label-lg transition-colors disabled:opacity-70"
                                disabled={saving}
                                type="button"
                                onClick={() => submitRestock()}
                            >
                                {saving ? 'Mengirim...' : 'Kirim Pengajuan'}
                            </button>
                        </div>
                    </div>
                </Dialog>
            )}
        </CashierLayout>
    );
}

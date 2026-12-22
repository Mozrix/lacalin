import { useState } from 'react';
import { router } from '@inertiajs/react';

import Dialog from '@/shared/components/ui/Dialog';
import type { AdminTenant, SubscriptionTier, TenantStatus } from '@/shared/lib/types';

type SubscriptionDialogProps = {
    tenant: AdminTenant;
    onClose: () => void;
};

const tierOptions: { value: SubscriptionTier; label: string; hint: string }[] = [
    { value: 'PRO', label: 'Pro — Rp 30.000/bln', hint: 'Gudang, HPP, & laporan keuangan.' },
    { value: 'PREMIUM', label: 'Premium — Rp 80.000/bln', hint: 'Semua fitur Pro plus auto-sync ojol & pairing.' },
];

const statusOptions: { value: TenantStatus; label: string }[] = [
    { value: 'ACTIVE', label: 'Aktif' },
    { value: 'SUSPENDED', label: 'Ditangguhkan' },
];

export default function SubscriptionDialog({ tenant, onClose }: SubscriptionDialogProps) {
    const [tier, setTier] = useState<SubscriptionTier>(tenant.subscription_tier === 'PREMIUM' ? 'PREMIUM' : 'PRO');
    const [status, setStatus] = useState<TenantStatus>(tenant.status);
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);

    function submit() {
        if (saving) {
            return;
        }

        setSaving(true);
        setError(null);

        router.patch(
            `/admin/tenants/${tenant.id}/subscription`,
            { subscription_tier: tier, status },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSaving(false);
                    onClose();
                },
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setError(Object.values(errors)[0] ?? 'Langganan tenant tidak dapat disimpan.');
                },
            },
        );
    }

    return (
        <Dialog
            description={`${tenant.business_name}${tenant.owner_name ? ` • ${tenant.owner_name}` : ''}`}
            icon="workspace_premium"
            title="Ubah Paket & Status Tenant"
            onClose={onClose}
        >
            <div className="space-y-4">
                <div>
                    <label className="block font-label-lg text-label-lg text-on-surface mb-1.5" htmlFor="tenant-tier">
                        Paket Langganan
                    </label>
                    <select
                        className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                        id="tenant-tier"
                        value={tier}
                        onChange={(event) => setTier(event.target.value as SubscriptionTier)}
                    >
                        {tierOptions.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <p className="mt-1 font-body-sm text-body-sm text-on-surface-variant">
                        {tierOptions.find((option) => option.value === tier)?.hint}
                    </p>
                </div>
                <div>
                    <label className="block font-label-lg text-label-lg text-on-surface mb-1.5" htmlFor="tenant-status">
                        Status Tenant
                    </label>
                    <select
                        className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 focus:outline-none"
                        id="tenant-status"
                        value={status}
                        onChange={(event) => setStatus(event.target.value as TenantStatus)}
                    >
                        {statusOptions.map((option) => (
                            <option key={option.value} value={option.value}>
                                {option.label}
                            </option>
                        ))}
                    </select>
                    <p className="mt-1 font-body-sm text-body-sm text-on-surface-variant">
                        Tenant ditangguhkan tidak dapat membuka halaman toko maupun memanggil API.
                    </p>
                </div>
                {error !== null && (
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
                        onClick={onClose}
                    >
                        Batal
                    </button>
                    <button
                        className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors disabled:opacity-70"
                        disabled={saving}
                        type="button"
                        onClick={() => submit()}
                    >
                        {saving ? 'Menyimpan...' : 'Simpan Langganan'}
                    </button>
                </div>
            </div>
        </Dialog>
    );
}

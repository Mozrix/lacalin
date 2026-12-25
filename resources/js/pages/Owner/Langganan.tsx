import { usePage } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import BillingCard from '@/components/owner/BillingCard';
import type { BillingStatus, PageProps, Tenant } from '@/shared/lib/types';

type Props = {
    tenant: Tenant;
    billing: BillingStatus;
};

const planPrice: Record<string, string> = {
    PREMIUM: 'Rp 80.000',
    PRO: 'Rp 30.000',
    FREE: 'Rp 0',
};

const planBenefits: Record<string, string[]> = {
    FREE: ['Kasir POS dengan PIN', 'Manajemen produk dasar', 'Laporan penjualan harian'],
    PRO: ['Semua fitur Free', 'Gudang bahan baku & resep', 'Lapkeu & laba bersih', 'Riwayat pesanan & void'],
    PREMIUM: ['Semua fitur Pro', 'Device pairing kasir', 'Sinkronisasi ojol', 'Dukungan prioritas'],
};

// OwnerLangganan is the shop's own billing screen: the current plan, what each
// tier unlocks, and the QRIS invoice that extends it. It reuses BillingCard, so
// the benefit modal and the QR polling stay in one place.
export default function OwnerLangganan({ tenant, billing }: Props) {
    const plan = usePage<PageProps>().props.auth?.plan ?? null;
    const tier = tenant.subscription_tier;

    return (
        <OwnerLayout active="langganan">
            <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm p-6 flex flex-col lg:flex-row lg:items-center justify-between gap-4">
                <div className="flex flex-col gap-1">
                    <h2 className="font-title-md text-title-md text-on-surface">Paket Saat Ini</h2>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        Paket {tier} • {planPrice[tier] ?? 'Rp 0'} per bulan
                    </p>
                    {plan?.is_trial === true && (
                        <p className="font-body-sm text-body-sm text-primary-container">
                            Uji coba Premium aktif • {plan.days_left} hari tersisa.
                        </p>
                    )}
                </div>
                <div className="flex flex-wrap gap-2">
                    {(planBenefits[tier] ?? []).map((benefit) => (
                        <span
                            className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-surface-container-high text-on-surface-variant font-label-sm text-label-sm"
                            key={benefit}
                        >
                            <span className="material-symbols-outlined text-[16px]">check_circle</span>
                            {benefit}
                        </span>
                    ))}
                </div>
            </section>

            <BillingCard
                billing={billing}
                expiresAt={tenant.subscription_expires_at}
                tier={tenant.subscription_tier}
            />
        </OwnerLayout>
    );
}

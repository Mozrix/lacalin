import { formatRupiah } from '@/shared/lib/format';
import type { AdminDashboard } from '@/shared/lib/types';

export default function AdminKpiCards({ dashboard }: { dashboard: AdminDashboard }) {
    const paidTenants = dashboard.tier_counts.pro + dashboard.tier_counts.premium;

    return (
        <section aria-label="Ringkasan Metrik Utama" className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-5">
            <div className="bg-primary-container text-on-primary rounded-[10px] p-5 shadow-sm flex flex-col justify-between">
                <div className="flex items-start justify-between gap-2 mb-3">
                    <p className="font-label-md text-label-md text-primary-fixed">Pendapatan Langganan Bulanan (MRR)</p>
                    <span className="material-symbols-outlined text-primary-fixed-dim">payments</span>
                </div>
                <div>
                    <p className="font-display-lg text-display-lg tabular-nums tracking-tight mb-3">
                        {formatRupiah(dashboard.mrr)}
                    </p>
                    <span className="inline-flex items-center gap-1 px-2 py-1 rounded-[6px] bg-primary-fixed text-on-primary-fixed font-label-md text-label-md">
                        <span className="material-symbols-outlined" style={{ fontSize: 16 }}>
                            verified
                        </span>
                        <span>{paidTenants} tenant berpaket</span>
                    </span>
                </div>
            </div>
            <div className="bg-surface-container-lowest border border-outline-variant rounded-[10px] p-5 shadow-sm flex flex-col justify-between">
                <div className="flex items-start justify-between gap-2 mb-3">
                    <p className="font-label-md text-label-md text-on-surface-variant">Total UMKM Aktif</p>
                    <span className="material-symbols-outlined text-on-surface-variant">storefront</span>
                </div>
                <div>
                    <p className="font-display-lg text-display-lg tabular-nums text-on-surface mb-3">
                        {dashboard.active_tenants} Gerai
                    </p>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        {dashboard.tier_counts.pro} Paket Pro • {dashboard.tier_counts.premium} Paket Premium
                    </p>
                </div>
            </div>
            <div className="bg-surface-container-lowest border border-outline-variant rounded-[10px] p-5 shadow-sm flex flex-col justify-between">
                <div className="flex items-start justify-between gap-2 mb-3">
                    <p className="font-label-md text-label-md text-on-surface-variant">
                        Pengguna Uji Coba (Free Trial 14 Hari)
                    </p>
                    <span className="material-symbols-outlined text-secondary">hourglass_top</span>
                </div>
                <div>
                    <p className="font-display-lg text-display-lg tabular-nums text-on-surface mb-3">
                        {dashboard.trial_tenants} Gerai
                    </p>
                    <p className="font-label-md text-label-md text-secondary">
                        {dashboard.trial_ending_soon} gerai berakhir dalam 3 hari
                    </p>
                </div>
            </div>
            <div className="bg-surface-container-lowest border border-outline-variant border-l-4 border-l-tertiary-container rounded-[10px] p-5 shadow-sm flex flex-col justify-between">
                <div className="flex items-start justify-between gap-2 mb-3">
                    <p className="font-label-md text-label-md text-on-surface-variant">Tenant Ditangguhkan</p>
                    <span className="material-symbols-outlined text-tertiary-container">pending_actions</span>
                </div>
                <div>
                    <p className="font-display-lg text-display-lg tabular-nums text-on-surface mb-3">
                        {dashboard.suspended_tenants} Tenant
                    </p>
                    <span
                        className={`inline-flex items-center gap-1 px-2 py-1 rounded-[6px] font-label-md text-label-md ${
                            dashboard.suspended_tenants > 0
                                ? 'bg-tertiary-fixed text-on-tertiary-fixed'
                                : 'bg-primary-fixed text-on-primary-fixed'
                        }`}
                    >
                        <span className="material-symbols-outlined" style={{ fontSize: 16 }}>
                            {dashboard.suspended_tenants > 0 ? 'priority_high' : 'check_circle'}
                        </span>
                        <span>{dashboard.suspended_tenants > 0 ? 'Perlu Tindakan' : 'Semua tenant aktif'}</span>
                    </span>
                </div>
            </div>
        </section>
    );
}

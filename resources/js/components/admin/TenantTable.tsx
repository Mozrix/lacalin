import { formatDate } from '@/shared/lib/format';
import type { AdminTenant } from '@/shared/lib/types';
import { StatusBadge, TierBadge } from './TenantBadges';

type TenantTableProps = {
    tenants: AdminTenant[];
    onManage: (tenant: AdminTenant) => void;
};

export default function TenantTable({ tenants, onManage }: TenantTableProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-6 py-4 border-b border-outline-variant bg-surface-container-low flex items-center justify-between gap-3">
                <h2 className="font-title-md text-title-md text-on-surface">Daftar Tenant Platform</h2>
                <span className="font-label-md text-label-md text-on-surface-variant">
                    {tenants.length} tenant ditampilkan
                </span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Toko &amp; Owner
                            </th>
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Paket
                            </th>
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Status
                            </th>
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase">
                                Bergabung
                            </th>
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Aksi
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {tenants.map((tenant) => (
                            <tr className="hover:bg-surface-container-low/60 transition-colors" key={tenant.id}>
                                <td className="py-4 px-6">
                                    <div className="font-body-md text-body-md font-medium text-on-surface">
                                        {tenant.business_name}
                                    </div>
                                    <div className="font-label-sm text-label-sm text-on-surface-variant">
                                        {tenant.owner_name ?? 'Tanpa owner'}
                                    </div>
                                </td>
                                <td className="py-4 px-6">
                                    <TierBadge tier={tenant.subscription_tier} />
                                </td>
                                <td className="py-4 px-6">
                                    <StatusBadge status={tenant.status} />
                                </td>
                                <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                    {formatDate(tenant.created_at)}
                                </td>
                                <td className="py-4 px-6 text-right">
                                    <button
                                        className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg border border-outline-variant bg-surface-container-lowest text-on-surface font-label-md text-label-md hover:bg-surface-container-low active:scale-95 transition-all"
                                        type="button"
                                        onClick={() => onManage(tenant)}
                                    >
                                        <span className="material-symbols-outlined text-[16px]">tune</span>
                                        Kelola
                                    </button>
                                </td>
                            </tr>
                        ))}
                        {tenants.length === 0 && (
                            <tr>
                                <td
                                    className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={5}
                                >
                                    Tidak ada tenant yang cocok dengan filter.
                                </td>
                            </tr>
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

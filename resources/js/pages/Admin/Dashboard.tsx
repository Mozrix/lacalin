import AdminLayout from '@/app/layouts/AdminLayout';
import AdminKpiCards from '@/components/admin/AdminKpiCards';
import FollowUpQueue from '@/components/admin/FollowUpQueue';
import GrowthChart from '@/components/admin/GrowthChart';
import RecentTenantsTable from '@/components/admin/RecentTenantsTable';
import type { AdminDashboard as AdminDashboardData } from '@/shared/lib/types';

type Props = {
    dashboard: AdminDashboardData;
};

export default function AdminDashboard({ dashboard }: Props) {
    function exportMrrCsv() {
        const header = ['Bulan', 'Tenant Pro', 'Tenant Premium', 'Total Tenant'];
        const rows = dashboard.monthly_growth.map((month) => [
            month.month,
            String(month.pro),
            String(month.premium),
            String(month.pro + month.premium),
        ]);
        const csv = [header, ...rows]
            .map((row) => row.map((cell) => `"${cell.replace(/"/g, '""')}"`).join(','))
            .join('\n');
        const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8;' }));
        const link = document.createElement('a');

        link.href = url;
        link.download = 'laporan-mrr-larisa.csv';
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        URL.revokeObjectURL(url);
    }

    return (
        <AdminLayout
            active="dashboard"
            title="Ringkasan Performa Platform Larisa"
            subtitle="Pantau pendapatan langganan, pertumbuhan gerai, dan antrean uji coba."
            headerActions={
                <button
                    className="inline-flex items-center gap-2 px-4 py-2 rounded-[6px] border border-secondary text-secondary bg-surface-container-lowest hover:bg-secondary-fixed/40 font-label-lg text-label-lg transition-all duration-150 active:scale-95"
                    type="button"
                    onClick={exportMrrCsv}
                >
                    <span className="material-symbols-outlined">download</span>
                    <span>Ekspor Laporan MRR</span>
                </button>
            }
        >
            <AdminKpiCards dashboard={dashboard} />
            <section className="grid grid-cols-1 lg:grid-cols-12 gap-5 items-stretch">
                <GrowthChart growth={dashboard.monthly_growth} />
                <FollowUpQueue followUps={dashboard.follow_ups} />
            </section>
            <RecentTenantsTable tenants={dashboard.recent_tenants} />
        </AdminLayout>
    );
}

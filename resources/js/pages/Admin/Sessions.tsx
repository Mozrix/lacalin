import AdminLayout from '@/app/layouts/AdminLayout';
import SessionTable from '@/components/admin/SessionTable';
import type { AdminSession, AdminSessionFilters } from '@/shared/lib/types';

type Props = {
    sessions: AdminSession[];
    filters: AdminSessionFilters;
};

// AdminSessions lists every recorded sign-in that still works, with a Force
// Logout button per row. Revoking a session ends the token or browser cookie
// behind it on its next request.
export default function AdminSessions({ sessions, filters }: Props) {
    return (
        <AdminLayout
            active="sessions"
            title="Sesi Aktif"
            subtitle="Pantau perangkat yang sedang masuk dan cabut sesi yang mencurigakan."
        >
            <SessionTable sessions={sessions} />
            <p className="font-body-sm text-body-sm text-on-surface-variant">
                {filters.active === 'all'
                    ? 'Menampilkan seluruh sesi, termasuk yang sudah dicabut.'
                    : 'Hanya sesi yang masih berlaku yang ditampilkan.'}
            </p>
        </AdminLayout>
    );
}

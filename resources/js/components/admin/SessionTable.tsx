import { useState } from 'react';
import { router } from '@inertiajs/react';

import { formatDateTime } from '@/shared/lib/format';
import type { AdminSession } from '@/shared/lib/types';

type SessionTableProps = {
    sessions: AdminSession[];
};

const roleLabels: Record<AdminSession['role'], string> = {
    SUPER_ADMIN: 'Super Admin',
    OWNER: 'Pemilik',
    CASHIER: 'Kasir',
};

export default function SessionTable({ sessions }: SessionTableProps) {
    const [revoking, setRevoking] = useState<string | null>(null);

    function forceLogout(session: AdminSession) {
        setRevoking(session.id);
        router.post(
            `/admin/sessions/${session.id}/revoke`,
            {},
            {
                preserveScroll: true,
                onFinish: () => setRevoking(null),
            },
        );
    }

    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-6 py-4 border-b border-outline-variant bg-surface-container-low flex items-center justify-between gap-3">
                <h2 className="font-title-md text-title-md text-on-surface">Sesi Aktif</h2>
                <span className="font-label-md text-label-md text-on-surface-variant">
                    {sessions.length} sesi ditampilkan
                </span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            {['Pengguna', 'Toko', 'Peran', 'IP', 'Aktif Terakhir'].map((heading) => (
                                <th
                                    className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                    key={heading}
                                >
                                    {heading}
                                </th>
                            ))}
                            <th className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase text-right">
                                Aksi
                            </th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {sessions.length === 0 ? (
                            <tr>
                                <td
                                    className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={6}
                                >
                                    Belum ada sesi aktif yang tercatat.
                                </td>
                            </tr>
                        ) : (
                            sessions.map((session) => (
                                <SessionRow
                                    key={session.id}
                                    revoking={revoking === session.id}
                                    session={session}
                                    onRevoke={() => forceLogout(session)}
                                />
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}


type SessionRowProps = {
    session: AdminSession;
    revoking: boolean;
    onRevoke: () => void;
};

function SessionRow({ session, revoking, onRevoke }: SessionRowProps) {
    return (
        <tr className="hover:bg-surface-container-low/60 transition-colors">
            <td className="py-4 px-6">
                <div className="font-body-md text-body-md font-medium text-on-surface">
                    {session.user_name ?? 'Pengguna terhapus'}
                </div>
                <div className="font-label-sm text-label-sm text-on-surface-variant">
                    {session.user_email ?? '—'}
                </div>
            </td>
            <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant">
                {session.tenant_name ?? '—'}
            </td>
            <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant">
                {roleLabels[session.role] ?? session.role}
            </td>
            <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                {session.ip_address ?? '—'}
            </td>
            <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                {formatDateTime(session.last_active_at)}
            </td>
            <td className="py-4 px-6 text-right">
                <button
                    className="inline-flex items-center gap-1.5 px-3 py-2 rounded-lg border border-error text-error hover:bg-error-container/60 font-label-md text-label-md transition-colors duration-150 active:scale-[0.98] disabled:opacity-50"
                    disabled={revoking}
                    type="button"
                    onClick={onRevoke}
                >
                    <span className="material-symbols-outlined text-[18px]">logout</span>
                    <span>{revoking ? 'Mencabut...' : 'Force Logout'}</span>
                </button>
            </td>
        </tr>
    );
}

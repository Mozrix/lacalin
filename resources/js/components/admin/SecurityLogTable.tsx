import { formatDateTime } from '@/shared/lib/format';
import type { AdminSecurityLog, SecurityEventType } from '@/shared/lib/types';

type SecurityLogTableProps = {
    logs: AdminSecurityLog[];
};

const eventLabels: Record<SecurityEventType, string> = {
    LOGIN_FAILED: 'Gagal Masuk',
    PIN_LOCKOUT: 'PIN Terkunci',
    RATE_LIMITED: 'Kena Rate Limit',
    SQLI_SUSPECT: 'Indikasi SQLi',
};

const eventTone: Record<SecurityEventType, string> = {
    LOGIN_FAILED: 'bg-surface-container-high text-on-surface-variant',
    PIN_LOCKOUT: 'bg-error-container text-on-error-container',
    RATE_LIMITED: 'bg-secondary-container text-on-secondary-container',
    SQLI_SUSPECT: 'bg-error-container text-on-error-container',
};

export default function SecurityLogTable({ logs }: SecurityLogTableProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-6 py-4 border-b border-outline-variant bg-surface-container-low flex items-center justify-between gap-3">
                <h2 className="font-title-md text-title-md text-on-surface">Log Keamanan</h2>
                <span className="font-label-md text-label-md text-on-surface-variant">
                    {logs.length} baris ditampilkan
                </span>
            </div>
            <div className="overflow-x-auto">
                <table className="w-full text-left border-collapse">
                    <thead>
                        <tr className="bg-surface-container-low border-b border-outline-variant">
                            {['Waktu', 'Tipe', 'IP', 'Identitas', 'Path'].map((heading) => (
                                <th
                                    className="py-3 px-6 font-label-sm text-label-sm text-on-surface-variant uppercase"
                                    key={heading}
                                >
                                    {heading}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-outline-variant/60">
                        {logs.length === 0 ? (
                            <tr>
                                <td
                                    className="py-8 px-6 text-center font-body-sm text-body-sm text-on-surface-variant"
                                    colSpan={5}
                                >
                                    Tidak ada log yang cocok dengan filter ini.
                                </td>
                            </tr>
                        ) : (
                            logs.map((log) => (
                                <tr
                                    className="hover:bg-surface-container-low/60 transition-colors"
                                    key={log.id}
                                >
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums whitespace-nowrap">
                                        {formatDateTime(log.created_at)}
                                    </td>
                                    <td className="py-4 px-6">
                                        <span
                                            className={`inline-block px-2.5 py-1 rounded-full font-label-sm text-label-sm ${eventTone[log.event_type] ?? 'bg-surface-container-high text-on-surface-variant'}`}
                                        >
                                            {eventLabels[log.event_type] ?? log.event_type}
                                        </span>
                                    </td>
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                        {log.ip_address ?? '—'}
                                    </td>
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant">
                                        {log.identifier ?? '—'}
                                    </td>
                                    <td className="py-4 px-6 font-body-sm text-body-sm text-on-surface-variant break-all">
                                        {log.path ?? '—'}
                                    </td>
                                </tr>
                            ))
                        )}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

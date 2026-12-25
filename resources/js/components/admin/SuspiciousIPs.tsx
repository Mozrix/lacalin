import type { SuspiciousIP } from '@/shared/lib/types';

type SuspiciousIPsProps = {
    suspicious: SuspiciousIP[];
    window: string;
};

// SuspiciousIPs is the console's at-a-glance list: the sources that kept failing
// inside the recent window, which is what a brute-force run looks like.
export default function SuspiciousIPs({ suspicious, window }: SuspiciousIPsProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm overflow-hidden">
            <div className="px-6 py-4 border-b border-outline-variant bg-surface-container-low flex items-center justify-between gap-3">
                <h2 className="font-title-md text-title-md text-on-surface">IP Mencurigakan</h2>
                <span className="font-label-md text-label-md text-on-surface-variant">
                    {window} terakhir
                </span>
            </div>
            {suspicious.length === 0 ? (
                <p className="px-6 py-6 font-body-sm text-body-sm text-on-surface-variant">
                    Tidak ada sumber yang gagal berulang dalam {window} terakhir.
                </p>
            ) : (
                <ul className="divide-y divide-outline-variant/60">
                    {suspicious.map((source) => (
                        <li
                            className="px-6 py-4 flex items-center justify-between gap-4"
                            key={source.ip_address}
                        >
                            <div className="min-w-0">
                                <p className="font-body-md text-body-md font-medium text-on-surface tabular-nums">
                                    {source.ip_address}
                                </p>
                                <p className="font-label-sm text-label-sm text-on-surface-variant">
                                    Terakhir terlihat {source.last_seen_at}
                                </p>
                            </div>
                            <span className="shrink-0 px-3 py-1 rounded-full bg-error-container text-on-error-container font-label-md text-label-md tabular-nums">
                                {source.failures} kegagalan
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </section>
    );
}

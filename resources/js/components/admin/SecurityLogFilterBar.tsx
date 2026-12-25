import { useState } from 'react';
import type { FormEvent } from 'react';
import { router } from '@inertiajs/react';

import type { AdminSecurityLogFilters } from '@/shared/lib/types';

const typeOptions = [
    { value: '', label: 'Semua Tipe' },
    { value: 'LOGIN_FAILED', label: 'Gagal Masuk' },
    { value: 'PIN_LOCKOUT', label: 'PIN Terkunci' },
    { value: 'RATE_LIMITED', label: 'Kena Rate Limit' },
    { value: 'SQLI_SUSPECT', label: 'Indikasi SQLi' },
];

const sinceOptions = [
    { value: '', label: 'Semua Waktu' },
    { value: '1h', label: '1 Jam Terakhir' },
    { value: '24h', label: '24 Jam Terakhir' },
    { value: '168h', label: '7 Hari Terakhir' },
];

// SecurityLogFilterBar narrows the audit table by IP, event type, and how far
// back to look. Each change reloads the page with the filters in the query
// string, so the view is shareable.
export default function SecurityLogFilterBar({ filters }: { filters: AdminSecurityLogFilters }) {
    const [ip, setIp] = useState(filters.ip);
    const [type, setType] = useState(filters.type);
    const [since, setSince] = useState(filters.since);

    function apply(next: AdminSecurityLogFilters) {
        router.get(
            '/admin/security-logs',
            { ip: next.ip, type: next.type, since: next.since },
            { preserveState: true, preserveScroll: true, replace: true },
        );
    }

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        apply({ ...filters, ip, type, since });
    }

    return (
        <form
            className="bg-surface-container-lowest border border-outline-variant rounded-xl shadow-sm p-5 flex flex-col lg:flex-row lg:items-end gap-4"
            onSubmit={submit}
        >
            <label className="flex-1 flex flex-col gap-1.5">
                <span className="font-label-md text-label-md text-on-surface-variant">Alamat IP</span>
                <input
                    className="w-full px-3 py-2.5 rounded-lg border border-outline-variant bg-surface-container-lowest font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container"
                    placeholder="mis. 203.0.113.7"
                    type="text"
                    value={ip}
                    onChange={(event) => setIp(event.target.value)}
                />
            </label>
            <label className="flex flex-col gap-1.5">
                <span className="font-label-md text-label-md text-on-surface-variant">Tipe</span>
                <select
                    className="px-3 py-2.5 rounded-lg border border-outline-variant bg-surface-container-lowest font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container"
                    value={type}
                    onChange={(event) => {
                        setType(event.target.value);
                        apply({ ...filters, ip, type: event.target.value, since });
                    }}
                >
                    {typeOptions.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            </label>
            <label className="flex flex-col gap-1.5">
                <span className="font-label-md text-label-md text-on-surface-variant">Waktu</span>
                <select
                    className="px-3 py-2.5 rounded-lg border border-outline-variant bg-surface-container-lowest font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container"
                    value={since}
                    onChange={(event) => {
                        setSince(event.target.value);
                        apply({ ...filters, ip, type, since: event.target.value });
                    }}
                >
                    {sinceOptions.map((option) => (
                        <option key={option.value} value={option.value}>
                            {option.label}
                        </option>
                    ))}
                </select>
            </label>
            <button
                className="inline-flex items-center justify-center gap-1.5 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                type="submit"
            >
                <span className="material-symbols-outlined text-[18px]">filter_alt</span>
                <span>Cari</span>
            </button>
        </form>
    );
}

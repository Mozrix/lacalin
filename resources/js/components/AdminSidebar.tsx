import { useState } from 'react';

type AdminTab = 'mrr' | 'umkm' | 'verifikasi' | 'parser' | 'audit';

type AdminNavItem = {
    id: AdminTab;
    icon: string;
    label: string;
    badge?: string;
};

const items: AdminNavItem[] = [
    { id: 'mrr', icon: 'monitoring', label: 'Ringkasan SaaS (MRR)' },
    { id: 'umkm', icon: 'storefront', label: 'Data UMKM & Paket' },
    { id: 'verifikasi', icon: 'verified_user', label: 'Verifikasi Pembayaran', badge: '4' },
    { id: 'parser', icon: 'hub', label: 'Global Parser Ojol' },
    { id: 'audit', icon: 'security', label: 'Log Sistem & Audit' },
];

export default function AdminSidebar() {
    const [active, setActive] = useState<AdminTab>('mrr');

    return (
        <aside className="admin-shell w-[230px] shrink-0 bg-primary-container flex flex-col justify-between p-4 border-r border-outline-variant">
            <div className="space-y-6">
                {/* Top Wordmark + Super Admin Badge */}
                <div className="flex items-center justify-between px-2 pt-1">
                    <span className="font-headline-md text-headline-md text-on-primary tracking-tight">Larisa</span>
                    <span className="px-2 py-0.5 rounded-lg bg-secondary text-on-secondary font-label-sm text-label-sm">
                        Super Admin
                    </span>
                </div>
                {/* Navigation Menu List */}
                <nav aria-label="Super Admin Navigation" className="space-y-1.5">
                    {items.map((item) => {
                        const isActive = item.id === active;
                        const layout = item.badge
                            ? 'w-full flex items-center justify-between px-3 py-2.5'
                            : 'w-full flex items-center gap-3 px-3 py-2.5';
                        const state = isActive
                            ? 'bg-primary-fixed text-on-primary-fixed font-semibold'
                            : 'text-on-primary-container hover:text-on-primary hover:bg-primary';

                        return (
                            <button
                                className={`${layout} rounded-lg font-label-lg text-label-lg transition-colors duration-150 ${state}`}
                                key={item.id}
                                type="button"
                                onClick={() => setActive(item.id)}
                            >
                                {item.badge ? (
                                    <span className="flex items-center justify-between w-full">
                                        <span className="flex items-center gap-3 truncate">
                                            <span className="material-symbols-outlined">{item.icon}</span>
                                            <span className="truncate">{item.label}</span>
                                        </span>
                                        <span className="px-2 py-0.5 rounded-lg bg-tertiary-container text-on-tertiary font-label-sm text-label-sm tabular-nums">
                                            {item.badge}
                                        </span>
                                    </span>
                                ) : (
                                    <>
                                        <span className="material-symbols-outlined">{item.icon}</span>
                                        <span className="truncate">{item.label}</span>
                                    </>
                                )}
                            </button>
                        );
                    })}
                </nav>
            </div>
            {/* Subtle Platform Footer */}
            <div className="px-3 py-2.5 rounded-lg bg-primary/60 border border-on-primary-container/15">
                <p className="font-label-sm text-label-sm text-on-primary-container">CLUSTER STATUS</p>
                <p className="font-body-sm text-body-sm text-on-primary mt-0.5 flex items-center gap-1.5">
                    <span className="w-2 h-2 rounded-full bg-primary-fixed"></span>
                    ap-southeast-1 • Normal
                </p>
            </div>
        </aside>
    );
}

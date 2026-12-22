import type { ReactNode } from 'react';
import { Link, usePage } from '@inertiajs/react';

import CashierSidebar from '@/components/pos/CashierSidebar';
import type { CashierTab } from '@/components/pos/CashierSidebar';
import FlashToast from '@/app/components/FlashToast';
import type { PageProps } from '@/shared/lib/types';

type CashierLayoutProps = {
    active: CashierTab;
    section: string;
    title: string;
    subtitle?: string;
    headerActions?: ReactNode;
    children: ReactNode;
};

// CashierLayout is the shell every cashier screen shares: the icon rail, the
// top bar with the store and the signed-in cashier, and the scrollable canvas.
export default function CashierLayout({
    active,
    section,
    title,
    subtitle,
    headerActions,
    children,
}: CashierLayoutProps) {
    const account = usePage<PageProps>().props.auth ?? null;
    const businessName = account?.tenant.business_name ?? 'Toko Anda';
    const cashierName = account?.user.full_name ?? 'Kasir';

    return (
        <div className="cashier-shell flex h-screen overflow-hidden bg-surface text-on-surface font-body-md text-body-md antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            <CashierSidebar active={active} />
            <div className="flex flex-1 min-w-0 flex-col h-screen">
                <header className="flex justify-between items-center w-full px-6 py-3 bg-surface-container-lowest border-b border-outline-variant shadow-sm z-30">
                    <div className="min-w-0">
                        <div className="flex items-center gap-2 font-body-sm text-body-sm text-on-surface-variant">
                            <span>{section}</span>
                            <span className="material-symbols-outlined text-[16px] text-outline">chevron_right</span>
                            <span className="font-semibold text-on-surface">{title}</span>
                        </div>
                        {subtitle !== undefined && (
                            <p className="font-label-md text-label-md text-on-surface-variant mt-0.5">{subtitle}</p>
                        )}
                    </div>
                    <div className="flex items-center gap-3 shrink-0">
                        <span className="hidden md:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-surface-container-low border border-outline-variant font-label-md text-label-md text-on-surface-variant">
                            <span className="w-2 h-2 rounded-full bg-primary-container"></span>
                            {businessName}
                        </span>
                        <span className="hidden sm:inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-secondary-fixed text-on-secondary-fixed font-label-md text-label-md">
                            <span className="material-symbols-outlined text-[16px]">person</span>
                            {cashierName}
                        </span>
                        {headerActions}
                        <Link
                            className="w-9 h-9 flex items-center justify-center rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-all duration-150 active:scale-95"
                            href="/cashier/lock"
                            title="Kunci Layar Kasir"
                        >
                            <span className="material-symbols-outlined text-[20px]">lock</span>
                        </Link>
                    </div>
                </header>
                <main className="flex-1 overflow-y-auto bg-surface">
                    <div className="p-6 lg:p-8 max-w-[1600px] mx-auto flex flex-col gap-6">{children}</div>
                </main>
            </div>
            <FlashToast />
        </div>
    );
}

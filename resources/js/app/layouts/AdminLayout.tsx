import type { ReactNode } from 'react';
import { router, usePage } from '@inertiajs/react';

import AppSidebar from '@/app/components/AppSidebar';
import FlashToast from '@/app/components/FlashToast';
import { adminNav } from '@/app/navigation';
import type { PageProps } from '@/shared/lib/types';

type AdminLayoutProps = {
    active: string;
    title: string;
    subtitle?: string;
    headerActions?: ReactNode;
    children: ReactNode;
};

// AdminLayout is the super admin console shell: the shared platform sidebar,
// a sticky header with optional actions, and the shared flash toast. It never
// renders the owner or cashier navigation.
export default function AdminLayout({ active, title, subtitle, headerActions, children }: AdminLayoutProps) {
    const account = usePage<PageProps>().props.auth ?? null;
    const userName = account?.user.full_name ?? 'Super Admin';
    const initials = userName
        .split(' ')
        .slice(0, 2)
        .map((part) => part.charAt(0))
        .join('')
        .toUpperCase();

    function logout() {
        router.post('/logout');
    }

    const footer = (
        <div className="flex items-center justify-between gap-2">
            <div className="flex items-center gap-2.5 min-w-0">
                <div className="w-8 h-8 rounded-[6px] bg-on-primary-fixed-variant flex items-center justify-center text-primary-fixed font-label-md text-label-md font-semibold shrink-0">
                    {initials}
                </div>
                <div className="min-w-0">
                    <p className="font-label-md text-label-md text-on-primary truncate">{userName}</p>
                    <p className="font-body-sm text-body-sm text-on-primary-container truncate">
                        Super Admin • Production
                    </p>
                </div>
            </div>
            <button
                aria-label="Keluar"
                className="shrink-0 w-8 h-8 rounded-[6px] flex items-center justify-center text-on-primary-container hover:text-on-primary hover:bg-primary transition-colors duration-150"
                title="Keluar"
                type="button"
                onClick={logout}
            >
                <span className="material-symbols-outlined text-[18px]">logout</span>
            </button>
        </div>
    );

    return (
        <div className="admin-shell min-h-screen bg-surface text-on-surface font-body-md text-body-md antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            <AppSidebar
                active={active}
                brand={{ icon: 'eco', name: 'Larisa Admin', badge: 'Super Admin' }}
                footer={footer}
                items={adminNav}
            />
            <div className="ml-[220px] flex min-w-0 flex-col">
                <header className="sticky top-0 z-30 bg-surface-container-lowest shadow-sm flex items-center justify-between gap-4 px-8 py-4">
                    <div className="min-w-0">
                        <h1 className="font-headline-md text-headline-md font-semibold text-on-surface tracking-tight">
                            {title}
                        </h1>
                        {subtitle !== undefined && (
                            <p className="font-body-sm text-body-sm text-on-surface-variant mt-0.5">{subtitle}</p>
                        )}
                    </div>
                    {headerActions !== undefined && (
                        <div className="flex items-center gap-3 shrink-0">{headerActions}</div>
                    )}
                </header>
                <main className="p-8 w-full max-w-[1440px] mx-auto flex flex-col gap-6">{children}</main>
            </div>
            <FlashToast />
        </div>
    );
}

import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { Link, router } from '@inertiajs/react';

import ApiStatusListener from '../components/ApiStatusListener';
import { currentSession, refreshSession } from '../lib/api';
import type { Plan } from '../lib/api';
import { formatRupiah } from '../lib/format';
import { canReach, currentRole, homeForRole, ownerNav } from '../lib/rbac';
import type { Role } from '../lib/rbac';

const planPrice: Record<string, number> = {
    PREMIUM: 80000,
    PRO: 30000,
    FREE: 0,
};

type OwnerLayoutProps = {
    children: ReactNode;
    active?: string;
    section?: string;
    title?: string;
};

export default function OwnerLayout({
    children,
    active = 'dashboard',
    section = 'Dashboard',
    title = 'Ringkasan Usaha Hari Ini',
}: OwnerLayoutProps) {
    const [collapsed, setCollapsed] = useState(false);
    const [plan, setPlan] = useState<Plan | null>(() => currentSession()?.plan ?? null);
    const [role, setRole] = useState<Role>(() => currentRole(currentSession()));
    const [userName, setUserName] = useState(() => currentSession()?.user.full_name ?? 'Pemilik');
    const [businessName, setBusinessName] = useState(() => currentSession()?.tenant.business_name ?? 'Toko Anda');

    useEffect(() => {
        if (currentSession() === null) {
            router.visit('/login');

            return;
        }

        void refreshSession().then((session) => {
            if (session === null) {
                return;
            }

            const nextRole = currentRole(session);
            setPlan(session.plan);
            setRole(nextRole);
            setUserName(session.user.full_name);
            setBusinessName(session.tenant.business_name);

            if (nextRole === 'CASHIER') {
                router.visit('/kasir');

                return;
            }

            const item = ownerNav.find((nav) => nav.key === active);

            if (item && !canReach(item, session.plan, nextRole)) {
                router.visit(homeForRole(nextRole, session.plan));
            }
        });
    }, [active]);

    const textClass = collapsed ? 'hidden' : '';
    const ojolConnected = plan?.ojol_sync === true;
    const initials = userName
        .split(' ')
        .slice(0, 2)
        .map((part) => part.charAt(0))
        .join('')
        .toUpperCase();
    const price = plan ? (planPrice[plan.tier] ?? 0) : 0;

    return (
        <div className="owner-shell">
            {/* Persistent Left Sidebar (SideNavBar) */}
            <aside
                className={`sidebar-transition fixed top-0 left-0 h-screen bg-primary-container dark:bg-primary border-r border-outline-variant dark:border-outline-variant flex flex-col justify-between p-4 z-40 overflow-hidden ${
                    collapsed ? 'w-[72px]' : 'w-[230px]'
                }`}
            >
                {/* Top Section: Brand + Store Identity + Navigation */}
                <div className="flex flex-col gap-5">
                    {/* Brand Header */}
                    <div className="flex items-center justify-between px-1">
                        <div className="flex items-center gap-2.5 overflow-hidden">
                            <div className="w-8 h-8 rounded-xl bg-primary-fixed flex items-center justify-center shrink-0">
                                <span className="font-headline-sm text-headline-sm text-on-primary-fixed font-bold">
                                    L
                                </span>
                            </div>
                            <div className={`min-w-0 leading-none ${textClass}`}>
                                <div className="font-headline-sm text-headline-sm text-on-primary tracking-tight leading-none">
                                    Larisa
                                </div>
                                <div className="font-label-sm text-label-sm text-on-primary-container mt-0.5 truncate">
                                    Laba Riil Usaha
                                </div>
                            </div>
                        </div>
                        <button
                            aria-label="Toggle Sidebar"
                            className="p-1.5 rounded-lg text-on-primary-container hover:text-on-primary hover:bg-primary transition-colors duration-150 shrink-0"
                            type="button"
                            onClick={() => setCollapsed((value) => !value)}
                        >
                            <span className="material-symbols-outlined">
                                {collapsed ? 'dock_to_left' : 'dock_to_right'}
                            </span>
                        </button>
                    </div>
                    {/* Store Selector Card */}
                    <button
                        className="w-full bg-primary/40 border border-on-primary-container/20 rounded-lg p-2.5 flex items-center gap-2.5 overflow-hidden text-left hover:bg-primary/60 transition-colors duration-150 active:scale-[0.99]"
                        title={businessName}
                        type="button"
                    >
                        <div className="w-8 h-8 rounded-lg bg-primary-fixed/15 text-primary-fixed flex items-center justify-center shrink-0">
                            <span className="material-symbols-outlined">storefront</span>
                        </div>
                        <div className={`min-w-0 flex-1 ${textClass}`}>
                            <p className="font-label-lg text-label-lg text-on-primary truncate">{businessName}</p>
                            <p className="font-label-sm text-label-sm text-on-primary-container truncate">
                                {plan?.label ?? 'Memuat paket...'}
                            </p>
                        </div>
                        <span
                            className={`material-symbols-outlined text-on-primary-container shrink-0 ${textClass}`}
                            style={{ fontSize: 18 }}
                        >
                            expand_more
                        </span>
                    </button>
                    {/* Navigation Menu List */}
                    <nav aria-label="Main Navigation" className="flex flex-col gap-1">
                        {ownerNav.map((item) => {
                            const isActive = item.key === active;
                            const unlocked = canReach(item, plan, role);
                            const itemClass = `flex items-center gap-3 px-3 py-2.5 rounded-lg transition-colors duration-150 active:scale-[0.98] ${
                                !unlocked
                                    ? 'text-on-primary-container/50 cursor-not-allowed'
                                    : isActive
                                      ? 'bg-primary-fixed dark:bg-primary-fixed text-on-primary-fixed dark:text-on-primary-fixed font-semibold'
                                      : 'text-on-primary-container dark:text-on-primary-container hover:text-on-primary dark:hover:text-on-primary hover:bg-primary dark:hover:bg-primary-container'
                            }`;
                            const label = (
                                <>
                                    <span
                                        className="material-symbols-outlined shrink-0"
                                        style={isActive ? { fontVariationSettings: "'FILL' 1" } : undefined}
                                    >
                                        {item.icon}
                                    </span>
                                    <span className={`font-label-lg text-label-lg whitespace-nowrap ${textClass}`}>
                                        {item.label}
                                    </span>
                                    {!unlocked && (
                                        <span className={`material-symbols-outlined ml-auto shrink-0 ${textClass}`}>
                                            lock
                                        </span>
                                    )}
                                </>
                            );

                            if (item.href && unlocked) {
                                return (
                                    <Link
                                        aria-current={isActive ? 'page' : undefined}
                                        className={itemClass}
                                        href={item.href}
                                        key={item.key}
                                    >
                                        {label}
                                    </Link>
                                );
                            }

                            return (
                                <a
                                    aria-current={isActive ? 'page' : undefined}
                                    className={itemClass}
                                    href="#"
                                    key={item.key}
                                    onClick={(event) => {
                                        if (!unlocked) {
                                            event.preventDefault();
                                        }
                                    }}
                                >
                                    {label}
                                </a>
                            );
                        })}
                    </nav>
                </div>
                {/* Bottom Subscription Footer Card */}
                <div className="pt-3 border-t border-on-primary-container/20">
                    <div className="bg-primary/50 border border-on-primary-container/25 rounded-xl p-3 flex flex-col gap-2 overflow-hidden">
                        <div className="flex items-center gap-2">
                            <span className="inline-flex items-center gap-1.5 px-2 py-1 rounded-lg bg-secondary text-on-secondary font-label-md text-label-md whitespace-nowrap">
                                <span className="material-symbols-outlined" style={{ fontSize: 15 }}>
                                    workspace_premium
                                </span>
                                <span className={textClass}>
                                    {plan?.label ?? 'Memuat...'}
                                    {price > 0 ? ` • ${formatRupiah(price)}` : ''}
                                </span>
                            </span>
                        </div>
                        {plan?.is_trial ? (
                            <div className={`flex items-center gap-1.5 px-0.5 ${textClass}`}>
                                <span className="w-2 h-2 rounded-full bg-tertiary-fixed animate-pulse shrink-0"></span>
                                <span className="font-label-sm text-label-sm text-tertiary-fixed truncate">
                                    Uji coba aktif • {plan.days_left} hari tersisa
                                </span>
                            </div>
                        ) : (
                            <div className={`flex items-center gap-1.5 px-0.5 ${textClass}`}>
                                <span
                                    className={`w-2 h-2 rounded-full shrink-0 ${
                                        ojolConnected ? 'bg-primary-fixed animate-pulse' : 'bg-outline'
                                    }`}
                                ></span>
                                <span
                                    className={`font-label-sm text-label-sm truncate ${
                                        ojolConnected ? 'text-primary-fixed' : 'text-on-primary-container/70'
                                    }`}
                                >
                                    {ojolConnected ? 'Auto-Sync Ojol Aktif' : 'Auto-Sync Ojol Tidak Aktif'}
                                </span>
                            </div>
                        )}
                    </div>
                </div>
            </aside>
            {/* Fixed Top Header Bar (TopNavBar) */}
            <header
                className={`sidebar-transition fixed top-0 right-0 h-16 bg-surface-container-lowest dark:bg-inverse-surface border-b border-outline-variant dark:border-outline-variant shadow-sm dark:shadow-none flex items-center justify-between px-6 z-30 ${
                    collapsed ? 'left-[72px]' : 'left-[230px]'
                }`}
            >
                {/* Left Side: Dynamic Breadcrumb & Title */}
                <div className="flex items-center gap-2">
                    <span className="font-body-sm text-body-sm text-on-surface-variant">{section}</span>
                    <span className="text-outline-variant">/</span>
                    <h1 className="font-headline-sm text-headline-sm text-on-surface">{title}</h1>
                </div>
                {/* Right Utility Cluster */}
                <div className="flex items-center gap-3">
                    {/* Live Sync Status Pill */}
                    {ojolConnected ? (
                        <div className="hidden lg:flex items-center gap-2 px-3 py-1.5 rounded-lg bg-primary-fixed/60 border border-primary-fixed-dim/50 text-on-primary-fixed">
                            <span className="w-2 h-2 rounded-full bg-primary-container animate-pulse"></span>
                            <span className="material-symbols-outlined text-primary-container" style={{ fontSize: 16 }}>
                                sync
                            </span>
                            <span className="font-label-md text-label-md">GoFood • Grab • Shopee Terhubung</span>
                        </div>
                    ) : (
                        <Link
                            className="hidden lg:flex items-center gap-2 px-3 py-1.5 rounded-lg bg-surface-container-low border border-outline-variant text-on-surface-variant hover:bg-surface-container"
                            href="/pengaturan"
                        >
                            <span className="material-symbols-outlined" style={{ fontSize: 16 }}>
                                sync_disabled
                            </span>
                            <span className="font-label-md text-label-md">Auto-Sync Ojol Nonaktif</span>
                        </Link>
                    )}
                    {/* Quick Action Button */}
                    <Link
                        className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-primary-container hover:bg-primary text-on-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                        href="/pengaturan/kasir"
                    >
                        <span className="material-symbols-outlined" style={{ fontSize: 18 }}>
                            manage_accounts
                        </span>
                        <span>Akses Kasir</span>
                    </Link>
                    {/* User Profile Dropdown Trigger */}
                    <button
                        className="flex items-center gap-2.5 pl-2 pr-2.5 py-1.5 rounded-lg hover:bg-surface-container-low transition-colors duration-150"
                        type="button"
                    >
                        <div className="w-8 h-8 rounded-full bg-primary-container text-on-primary flex items-center justify-center font-label-md text-label-md font-semibold shrink-0">
                            {initials}
                        </div>
                        <div className="hidden sm:flex flex-col items-start text-left">
                            <span className="font-label-lg text-label-lg text-on-surface leading-tight">
                                {userName}
                            </span>
                            <span className="font-label-sm text-label-sm text-on-surface-variant leading-tight">
                                {plan?.label ?? 'Owner'}
                            </span>
                        </div>
                        <span className="material-symbols-outlined text-on-surface-variant" style={{ fontSize: 18 }}>
                            expand_more
                        </span>
                    </button>
                </div>
            </header>
            {/* Main Content Canvas */}
            <main
                className={`sidebar-transition pt-16 min-h-screen bg-background ${collapsed ? 'ml-[72px]' : 'ml-[230px]'}`}
            >
                <div className="p-8 max-w-[1440px] mx-auto flex flex-col gap-6">{children}</div>
            </main>
            <ApiStatusListener />
        </div>
    );
}

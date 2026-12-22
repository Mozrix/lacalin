import type { ReactNode } from 'react';
import { Link } from '@inertiajs/react';

export type AppSidebarBrand = {
    icon: string;
    name: string;
    badge?: string;
};

export type AppSidebarItem = {
    key: string;
    icon: string;
    label: string;
    href: string;
};

type AppSidebarProps = {
    brand: AppSidebarBrand;
    items: AppSidebarItem[];
    active: string;
    footer?: ReactNode;
};

// AppSidebar is the shared platform sidebar: brand, active-link rail, and an
// optional footer. Menus live in navigation config, so one component serves the
// whole console without copying markup per page.
export default function AppSidebar({ brand, items, active, footer }: AppSidebarProps) {
    return (
        <aside className="admin-shell fixed left-0 top-0 z-40 h-screen w-[220px] shrink-0 bg-primary-container text-on-primary border-r border-outline-variant flex flex-col justify-between px-4 py-6">
            <div>
                <div className="px-2 mb-8">
                    <div className="flex items-center gap-2.5 mb-2">
                        <div className="w-8 h-8 rounded-[6px] bg-primary flex items-center justify-center border border-on-primary-fixed-variant">
                            <span
                                className="material-symbols-outlined text-primary-fixed"
                                style={{ fontVariationSettings: "'FILL' 1" }}
                            >
                                {brand.icon}
                            </span>
                        </div>
                        <span className="font-headline-md text-headline-md font-bold text-on-primary tracking-tight">
                            {brand.name}
                        </span>
                    </div>
                    {brand.badge !== undefined && (
                        <span className="inline-flex items-center px-2 py-0.5 rounded-[6px] bg-secondary text-on-secondary font-label-sm text-label-sm">
                            {brand.badge}
                        </span>
                    )}
                </div>
                <nav aria-label={`${brand.name} Navigation`} className="space-y-1.5">
                    {items.map((item) => {
                        const isActive = item.key === active;

                        return (
                            <Link
                                aria-current={isActive ? 'page' : undefined}
                                className={`flex items-center gap-3 px-3 py-2.5 rounded-[6px] transition-colors duration-150 ${
                                    isActive
                                        ? 'bg-primary text-on-primary font-semibold border-l-2 border-secondary-container'
                                        : 'text-on-primary-container hover:bg-primary hover:text-on-primary'
                                }`}
                                href={item.href}
                                key={item.key}
                            >
                                <span className="material-symbols-outlined">{item.icon}</span>
                                <span className="font-label-md text-label-md">{item.label}</span>
                            </Link>
                        );
                    })}
                </nav>
            </div>
            {footer !== undefined && (
                <div className="pt-4 border-t border-on-primary-fixed-variant/40 px-2">{footer}</div>
            )}
        </aside>
    );
}

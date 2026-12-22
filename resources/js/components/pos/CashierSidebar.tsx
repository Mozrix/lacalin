import { Link } from '@inertiajs/react';

export type CashierTab = 'kasir' | 'gudang' | 'riwayat';

const tabs: { id: CashierTab; icon: string; label: string; href: string }[] = [
    { id: 'kasir', icon: 'point_of_sale', label: 'Kasir', href: '/cashier' },
    { id: 'gudang', icon: 'inventory_2', label: 'Gudang', href: '/cashier/warehouse' },
    { id: 'riwayat', icon: 'receipt_long', label: 'Riwayat', href: '/cashier/transactions' },
];

export default function CashierSidebar({ active }: { active: CashierTab }) {
    return (
        <aside className="cashier-shell w-[76px] shrink-0 bg-primary-container flex flex-col items-center justify-between py-5 border-r border-outline-variant">
            {/* Top Monogram Logo */}
            <div className="flex flex-col items-center gap-6 w-full">
                <div className="w-11 h-11 rounded-lg bg-primary flex items-center justify-center border border-on-primary-container/20 shadow-sm">
                    <span className="font-headline-md text-headline-md text-on-primary font-bold">L</span>
                </div>
                {/* 3 Operational Icon Links */}
                <nav aria-label="Cashier Navigation" className="flex flex-col items-center gap-3 w-full px-2.5">
                    {tabs.map((tab) => {
                        const isActive = tab.id === active;

                        return (
                            <Link
                                aria-current={isActive ? 'page' : undefined}
                                className={`w-full py-2.5 rounded-lg flex flex-col items-center justify-center gap-1 transition-all duration-150 active:scale-95 ${
                                    isActive
                                        ? 'bg-primary-fixed text-on-primary-fixed'
                                        : 'text-on-primary-container hover:text-on-primary hover:bg-primary'
                                }`}
                                href={tab.href}
                                key={tab.id}
                                title={tab.label}
                            >
                                <span
                                    className="material-symbols-outlined"
                                    style={isActive ? { fontVariationSettings: "'FILL' 1" } : undefined}
                                >
                                    {tab.icon}
                                </span>
                                <span className="font-label-sm text-label-sm">{tab.label}</span>
                            </Link>
                        );
                    })}
                </nav>
            </div>
            {/* Bottom Lock Button */}
            <Link
                className="w-11 h-11 rounded-lg text-on-primary-container hover:text-on-primary hover:bg-primary flex items-center justify-center transition-all duration-150 active:scale-95"
                href="/cashier/lock"
                title="Kunci Layar (PIN)"
            >
                <span className="material-symbols-outlined">lock</span>
            </Link>
        </aside>
    );
}

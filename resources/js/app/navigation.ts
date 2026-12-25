import type { Account, Plan } from '@/shared/lib/types';

export type Role = 'SUPER_ADMIN' | 'OWNER' | 'CASHIER';

export type Capability =
    | 'pos'
    | 'manage_products'
    | 'manage_stock'
    | 'view_finance'
    | 'settings'
    | 'ojol_sync'
    | 'device_pairing';

export type NavItem = {
    key: string;
    icon: string;
    label: string;
    href?: string;
    capability?: Capability;
    roles?: Role[];
};

// ownerNav is the single source of truth for the owner shell. Each item declares
// the role and the plan capability that unlock it, so components stay free of
// repeated permission branches.
export const ownerNav: NavItem[] = [
    {
        key: 'dashboard',
        icon: 'dashboard',
        label: 'Dashboard',
        href: '/dashboard',
        capability: 'view_finance',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'gudang',
        icon: 'inventory_2',
        label: 'Gudang Bahan Baku',
        href: '/gudang',
        capability: 'manage_stock',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'produk',
        icon: 'restaurant_menu',
        label: 'Produk & HPP',
        href: '/produk',
        capability: 'manage_products',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'riwayat',
        icon: 'history',
        label: 'Riwayat Pesanan',
        href: '/riwayat',
        capability: 'view_finance',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'lapkeu',
        icon: 'account_balance_wallet',
        label: 'Lapkeu',
        href: '/lapkeu',
        capability: 'view_finance',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'pengaturan',
        icon: 'settings',
        label: 'Pengaturan',
        href: '/pengaturan',
        capability: 'settings',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'langganan',
        icon: 'workspace_premium',
        label: 'Langganan',
        href: '/langganan',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
    {
        key: 'kasir-akses',
        icon: 'manage_accounts',
        label: 'Akses Kasir',
        href: '/pengaturan/kasir',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
];

// adminNav is the super admin console's own menu; it never mixes with the
// operational owner and cashier entries above.
export type AdminNavItem = {
    key: string;
    icon: string;
    label: string;
    href: string;
};

export const adminNav: AdminNavItem[] = [
    { key: 'dashboard', icon: 'dashboard', label: 'Ringkasan SaaS', href: '/admin/dashboard' },
    { key: 'tenants', icon: 'storefront', label: 'Data UMKM & Paket', href: '/admin/tenants' },
    { key: 'sessions', icon: 'devices', label: 'Sesi Aktif', href: '/admin/sessions' },
    { key: 'security-logs', icon: 'shield', label: 'Log Keamanan', href: '/admin/security-logs' },
];

// currentRole narrows the signed-in account to the role the owner shell knows.
export function currentRole(account: Account | null): Role {
    const role = account?.user.role;

    return role === 'SUPER_ADMIN' || role === 'CASHIER' ? role : 'OWNER';
}

export function canReach(item: NavItem, plan: Plan | null, role: Role): boolean {
    if (item.roles && !item.roles.includes(role)) {
        return false;
    }
    if (!item.capability) {
        return true;
    }

    return plan?.[item.capability] === true;
}

export function homeForRole(role: Role, plan: Plan | null): string {
    if (role === 'CASHIER') {
        return '/cashier';
    }
    if (role === 'SUPER_ADMIN') {
        return '/admin/dashboard';
    }
    if (plan?.manage_products === true || plan?.view_finance === true) {
        return '/dashboard';
    }

    return '/pengaturan/kasir';
}

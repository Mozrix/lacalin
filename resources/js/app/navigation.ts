import type { Plan, Session } from './api';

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
        key: 'kasir-akses',
        icon: 'manage_accounts',
        label: 'Akses Kasir',
        href: '/pengaturan/kasir',
        roles: ['OWNER', 'SUPER_ADMIN'],
    },
];

export function currentRole(session: Session | null): Role {
    const role = session?.user.role;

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
        return '/kasir';
    }
    if (role === 'SUPER_ADMIN') {
        return '/dashboard';
    }
    if (plan?.manage_products === true || plan?.view_finance === true) {
        return '/dashboard';
    }

    return '/pengaturan/kasir';
}

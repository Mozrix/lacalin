import type { SubscriptionTier, TenantStatus } from '@/shared/lib/types';

const tierLabel: Record<SubscriptionTier, string> = {
    PREMIUM: 'Premium',
    PRO: 'Pro',
    FREE: 'Gratis',
};

const tierClass: Record<SubscriptionTier, string> = {
    PREMIUM: 'bg-secondary-fixed text-on-secondary-fixed-variant',
    PRO: 'bg-primary-fixed text-on-primary-fixed',
    FREE: 'bg-surface-container-high text-on-surface-variant',
};

export function TierBadge({ tier }: { tier: SubscriptionTier }) {
    return (
        <span
            className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md ${tierClass[tier]}`}
        >
            {tierLabel[tier]}
        </span>
    );
}

export function StatusBadge({ status }: { status: TenantStatus }) {
    const active = status === 'ACTIVE';

    return (
        <span
            className={`inline-flex items-center px-2.5 py-1 rounded-lg font-label-md text-label-md ${
                active ? 'bg-primary-fixed text-on-primary-fixed' : 'bg-error-container text-on-error-container'
            }`}
        >
            {active ? 'Aktif' : 'Ditangguhkan'}
        </span>
    );
}

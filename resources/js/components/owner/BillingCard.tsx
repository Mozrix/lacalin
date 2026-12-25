import { useMemo, useState } from 'react';

import type { BillingInvoice, SubscriptionTier } from '@/shared/lib/types';
import { formatRupiah, toNumber } from '@/shared/lib/format';
import { qrisImage } from '@/shared/lib/qris';

type Props = {
    tier: string;
    expiresAt: string | null;
};

const plans: { tier: SubscriptionTier; label: string; price: string }[] = [
    { tier: 'PRO', label: 'Pro', price: '30000' },
    { tier: 'PREMIUM', label: 'Premium', price: '80000' },
];

// BillingCard opens a Larisa subscription invoice: the invoice carries a unique
// three-digit code folded into its price so the listener can match the transfer
// back to this shop, and paying it extends the plan automatically.
export default function BillingCard({ tier, expiresAt }: Props) {
    const [invoice, setInvoice] = useState<BillingInvoice | null>(null);
    const [qr, setQr] = useState<string | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState<SubscriptionTier | null>(null);

    const currentTier = (['FREE', 'PRO', 'PREMIUM'].includes(tier) ? tier : 'FREE') as SubscriptionTier;

    const expiryLabel = useMemo(() => {
        if (expiresAt === null) {
            return 'Belum aktif berbayar';
        }

        return new Date(expiresAt).toLocaleDateString('id-ID', { day: '2-digit', month: 'long', year: 'numeric' });
    }, [expiresAt]);

    async function subscribe(plan: SubscriptionTier) {
        setError(null);
        setBusy(plan);

        try {
            const response = await fetch('/api/v1/owner/billing/subscribe', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify({ plan }),
            });
            const body = await response.json();

            if (!response.ok) {
                setError(typeof body.message === 'string' ? body.message : 'Gagal membuat tagihan langganan.');

                return;
            }

            const created = body.data as BillingInvoice;
            setInvoice(created);
            setQr(await qrisImage(created.dynamic_qris));
        } catch (subscribeError) {
            setError(subscribeError instanceof Error ? subscribeError.message : 'Gagal membuat tagihan langganan.');
        } finally {
            setBusy(null);
        }
    }


    return (
        <section className="w-full bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-4">
            <div>
                <h2 className="font-headline-sm text-headline-sm text-on-surface">Langganan Larisa</h2>
                <p className="font-body-sm text-body-sm text-on-surface-variant mt-1">
                    Paket aktif: <span className="font-label-lg text-label-lg text-on-surface">{currentTier}</span> •
                    Berlaku sampai {expiryLabel}
                </p>
            </div>

            {error !== null && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}

            <div className="flex flex-wrap gap-2">
                {plans.map((plan) => (
                    <button
                        className="inline-flex items-center gap-2 px-4 py-2 rounded-lg border border-outline-variant text-on-surface font-label-lg text-label-lg hover:bg-surface-container transition-colors duration-150 active:scale-[0.98] disabled:opacity-60"
                        disabled={busy !== null}
                        key={plan.tier}
                        type="button"
                        onClick={() => void subscribe(plan.tier)}
                    >
                        <span>{busy === plan.tier ? 'Menyiapkan...' : `Bayar ${plan.label}`}</span>
                        <span className="font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                            {formatRupiah(toNumber(plan.price))} / bln
                        </span>
                    </button>
                ))}
            </div>

            {invoice !== null && qr !== null && (
                <div className="rounded-lg border border-outline-variant bg-surface-container-low p-4 flex flex-col gap-3">
                    <div className="flex items-start justify-between gap-3">
                        <div>
                            <p className="font-label-lg text-label-lg text-on-surface">
                                Tagihan {invoice.plan} • {invoice.merchant || 'Larisa'}
                            </p>
                            <p className="font-body-sm text-body-sm text-on-surface-variant">
                                Nominal harus persis, termasuk kode unik {invoice.intent.unique_code}.
                            </p>
                        </div>
                        <span className="font-headline-sm text-headline-sm text-on-surface tabular-nums whitespace-nowrap">
                            {formatRupiah(toNumber(invoice.intent.final_amount))}
                        </span>
                    </div>
                    <img
                        alt="QRIS tagihan langganan"
                        className="w-48 h-48 rounded-lg bg-white p-2 self-center"
                        src={qr}
                    />
                    <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                        Pindai dengan e-wallet atau m-banking. Paket aktif otomatis setelah notifikasi pembayaran cocok.
                    </p>
                </div>
            )}
        </section>
    );
}

import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link, router, usePage } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import BillingCard from '@/components/owner/BillingCard';
import QrisPaymentCard from '@/components/owner/QrisPaymentCard';
import { formatPercent, parsePercent } from '@/shared/lib/format';
import type { BillingStatus, PageProps, QRISPaymentConfig, Tenant } from '@/shared/lib/types';

const planPrice: Record<string, string> = {
    PREMIUM: 'Rp 80.000',
    PRO: 'Rp 30.000',
    FREE: 'Rp 0',
};

type TaxRowProps = {
    label: string;
    description: string;
    enabled: boolean;
    rate: string;
    onToggle: () => void;
    onRateChange: (value: string) => void;
};

function TaxRow({ label, description, enabled, rate, onToggle, onRateChange }: TaxRowProps) {
    return (
        <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-4 rounded-xl bg-surface-container-low/60 border border-outline-variant/60">
            <div className="flex items-start gap-3">
                <button
                    aria-checked={enabled}
                    className={`relative inline-flex h-6 w-11 shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-container/20 mt-0.5 ${
                        enabled ? 'bg-primary-container' : 'bg-outline-variant'
                    }`}
                    role="switch"
                    type="button"
                    onClick={onToggle}
                >
                    <span
                        className={`pointer-events-none inline-block h-5 w-5 transform rounded-full bg-surface-container-lowest shadow-sm transition duration-200 ease-in-out ${
                            enabled ? 'translate-x-5' : 'translate-x-0'
                        }`}
                    ></span>
                </button>
                <div>
                    <span className="block font-title-md text-title-md text-on-surface">{label}</span>
                    <span className="block font-body-sm text-body-sm text-on-surface-variant">{description}</span>
                </div>
            </div>
            <div className="w-full sm:w-24 shrink-0">
                <input
                    className={`w-full h-10 px-3 text-right tabular-nums border border-outline-variant rounded-lg font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors ${
                        enabled ? 'bg-surface-container-lowest' : 'bg-surface-container-low opacity-50'
                    }`}
                    disabled={!enabled}
                    type="text"
                    value={rate}
                    onChange={(event) => onRateChange(event.target.value)}
                />
            </div>
        </div>
    );
}

type Props = {
    tenant: Tenant;
    qris_config: QRISPaymentConfig;
    billing: BillingStatus;
};

export default function Pengaturan({ tenant, qris_config, billing }: Props) {
    const plan = usePage<PageProps>().props.auth?.plan ?? null;
    const [businessName, setBusinessName] = useState(tenant.business_name);
    const [pb1Enabled, setPb1Enabled] = useState(Number(tenant.pb1_tax_pct) > 0);
    const [pb1Rate, setPb1Rate] = useState(formatPercent(tenant.pb1_tax_pct));
    const [pphEnabled, setPphEnabled] = useState(Number(tenant.pph_final_pct) > 0);
    const [pphRate, setPphRate] = useState(formatPercent(tenant.pph_final_pct));
    const [gofoodRate, setGofoodRate] = useState(formatPercent(tenant.gofood_commission_pct));
    const [grabfoodRate, setGrabfoodRate] = useState(formatPercent(tenant.grabfood_commission_pct));
    const [shopeefoodRate, setShopeefoodRate] = useState(formatPercent(tenant.shopeefood_commission_pct));
    const [saving, setSaving] = useState(false);
    const [error, setError] = useState<string | null>(null);

    function handleSave(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        setError(null);

        router.put(
            '/pengaturan',
            {
                business_name: businessName,
                pb1_tax_pct: pb1Enabled ? parsePercent(pb1Rate) : 0,
                pph_final_pct: pphEnabled ? parsePercent(pphRate) : 0,
                gofood_commission_pct: parsePercent(gofoodRate),
                grabfood_commission_pct: parsePercent(grabfoodRate),
                shopeefood_commission_pct: parsePercent(shopeefoodRate),
            },
            {
                preserveScroll: true,
                onSuccess: () => setSaving(false),
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setError(Object.values(errors)[0] ?? 'Pengaturan tidak dapat disimpan.');
                },
            },
        );
    }

    return (
        <OwnerLayout active="pengaturan" section="Pengaturan Toko" title="Profil, Pajak & Langganan">
            <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">
                        Pengaturan Toko &amp; Langganan
                    </h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        {tenant.business_name} • Atur profil, pajak, dan komisi kanal ojol yang dipakai di laporan laba.
                    </p>
                </div>
                <Link
                    className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg border border-secondary text-secondary bg-surface-container-lowest hover:bg-secondary-fixed/30 font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                    href="/pengaturan/premium"
                >
                    <span className="material-symbols-outlined text-[18px]">phonelink_lock</span>
                    <span>Pairing HP Operasional</span>
                </Link>
            </div>
            {error !== null && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            <form className="flex flex-col xl:flex-row gap-6" onSubmit={handleSave}>
                <section className="w-full xl:w-[58%] bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-5">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">Profil &amp; Pajak Usaha</h2>
                    <div>
                        <label
                            className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                            htmlFor="business-name"
                        >
                            Nama Usaha / Kedai
                        </label>
                        <input
                            className="w-full h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                            id="business-name"
                            name="business_name"
                            required
                            type="text"
                            value={businessName}
                            onChange={(event) => setBusinessName(event.target.value)}
                        />
                    </div>
                    <TaxRow
                        description="Pajak restoran daerah yang ditambahkan ke setiap transaksi dine-in."
                        enabled={pb1Enabled}
                        label="PB1 / Pajak Restoran"
                        rate={pb1Rate}
                        onRateChange={setPb1Rate}
                        onToggle={() => setPb1Enabled((value) => !value)}
                    />
                    <TaxRow
                        description="PPh Final UMKM yang dipotong dari net payout ojol di laporan laba."
                        enabled={pphEnabled}
                        label="PPh Final UMKM"
                        rate={pphRate}
                        onRateChange={setPphRate}
                        onToggle={() => setPphEnabled((value) => !value)}
                    />
                    <div className="flex justify-end">
                        <button
                            className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98] disabled:opacity-70"
                            disabled={saving}
                            type="submit"
                        >
                            <span className="material-symbols-outlined text-[18px]">save</span>
                            <span>{saving ? 'Menyimpan...' : 'Simpan Pengaturan'}</span>
                        </button>
                    </div>
                </section>
                <section className="w-full xl:w-[42%] bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-5">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">Komisi Kanal Ojol</h2>
                    <TaxRow
                        description="Komisi GoFood terhadap omzet kotor."
                        enabled
                        label="GoFood"
                        rate={gofoodRate}
                        onRateChange={setGofoodRate}
                        onToggle={() => setGofoodRate(gofoodRate)}
                    />
                    <TaxRow
                        description="Komisi GrabFood terhadap omzet kotor."
                        enabled
                        label="GrabFood"
                        rate={grabfoodRate}
                        onRateChange={setGrabfoodRate}
                        onToggle={() => setGrabfoodRate(grabfoodRate)}
                    />
                    <TaxRow
                        description="Komisi ShopeeFood terhadap omzet kotor."
                        enabled
                        label="ShopeeFood"
                        rate={shopeefoodRate}
                        onRateChange={setShopeefoodRate}
                        onToggle={() => setShopeefoodRate(shopeefoodRate)}
                    />
                    <div className="pt-4 border-t border-outline-variant/60 flex flex-col gap-2">
                        <div className="flex items-center justify-between">
                            <span className="font-label-lg text-label-lg text-on-surface-variant">Paket aktif</span>
                            <span className="font-title-md text-title-md text-on-surface">
                                {plan?.label ?? 'Gratis'}
                            </span>
                        </div>
                        <div className="flex items-center justify-between">
                            <span className="font-label-lg text-label-lg text-on-surface-variant">Harga</span>
                            <span className="font-body-md text-body-md text-on-surface tabular-nums">
                                {planPrice[plan?.tier ?? 'FREE'] ?? 'Rp 0'} / bln
                            </span>
                        </div>
                        {plan?.is_trial === true && (
                            <p className="font-body-sm text-body-sm text-primary-container">
                                Uji coba Premium aktif • {plan.days_left} hari tersisa.
                            </p>
                        )}
                    </div>
                </section>
            </form>
            <div className="flex flex-col xl:flex-row gap-6">
                <div className="w-full xl:w-[58%] flex flex-col gap-6">
                    <QrisPaymentCard initial={qris_config} />
                </div>
                <div className="w-full xl:w-[42%] flex flex-col gap-6">
                    <BillingCard
                        billing={billing}
                        expiresAt={tenant.subscription_expires_at}
                        tier={tenant.subscription_tier}
                    />
                </div>
            </div>
        </OwnerLayout>
    );
}

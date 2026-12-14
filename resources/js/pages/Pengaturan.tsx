import { useCallback, useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { Link, router, usePage } from '@inertiajs/react';

import OwnerLayout from '../layouts/OwnerLayout';
import { apiDelete, apiGet, apiPost, apiPut, currentSession, isAuthenticated, refreshSession } from '../lib/api';
import type { DevicePairing, Plan, Tenant } from '../lib/api';
import { formatPercent, parsePercent } from '../lib/format';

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

export default function Pengaturan() {
    const { url } = usePage();
    const premiumView = url.includes('/premium');

    const [, setTenant] = useState<Tenant | null>(null);
    const [plan, setPlan] = useState<Plan | null>(() => currentSession()?.plan ?? null);
    const [businessName, setBusinessName] = useState('');
    const [pb1Enabled, setPb1Enabled] = useState(true);
    const [pb1Rate, setPb1Rate] = useState('0%');
    const [pphEnabled, setPphEnabled] = useState(true);
    const [pphRate, setPphRate] = useState('0,5%');
    const [gofoodRate, setGofoodRate] = useState('20%');
    const [grabfoodRate, setGrabfoodRate] = useState('20%');
    const [shopeefoodRate, setShopeefoodRate] = useState('20%');
    const [toast, setToast] = useState<string | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);
    const [upgradeOpen, setUpgradeOpen] = useState(false);
    const [pairings, setPairings] = useState<DevicePairing[]>([]);
    const [secondsLeft, setSecondsLeft] = useState(0);

    const isPremium = plan?.ojol_sync === true;
    const roleLabel =
        plan?.role === 'SUPER_ADMIN' ? 'Super Admin' : plan?.role === 'CASHIER' ? 'Kasir' : 'Pemilik Usaha';

    const loadPairings = useCallback(async () => {
        const result = await apiGet<DevicePairing[]>('/api/v1/device-pairings');

        if (result.ok) {
            setPairings(result.data.filter((pairing) => !pairing.is_revoked));
        }
    }, []);

    useEffect(() => {
        if (!isAuthenticated()) {
            router.visit('/login');

            return;
        }

        void apiGet<Tenant>('/api/v1/settings').then((result) => {
            if (!result.ok) {
                setError(result.message);

                if (result.message.includes('Sesi berakhir')) {
                    router.visit('/login');
                }

                return;
            }

            const data = result.data;
            setTenant(data);
            setBusinessName(data.business_name);
            setPb1Rate(formatPercent(data.pb1_tax_pct));
            setPphRate(formatPercent(data.pph_final_pct));
            setGofoodRate(formatPercent(data.gofood_commission_pct));
            setGrabfoodRate(formatPercent(data.grabfood_commission_pct));
            setShopeefoodRate(formatPercent(data.shopeefood_commission_pct));
        });

        void refreshSession().then((session) => {
            if (session !== null) {
                setPlan(session.plan);
            }
        });

        if (premiumView) {
            void loadPairings();
        }
    }, [premiumView, loadPairings]);

    useEffect(() => {
        if (toast === null) {
            return;
        }

        const timer = window.setTimeout(() => setToast(null), 3000);

        return () => window.clearTimeout(timer);
    }, [toast]);

    useEffect(() => {
        if (secondsLeft <= 0) {
            return;
        }

        const timer = window.setTimeout(() => setSecondsLeft((current) => Math.max(0, current - 1)), 1000);

        return () => window.clearTimeout(timer);
    }, [secondsLeft]);

    useEffect(() => {
        if (!upgradeOpen) {
            return;
        }

        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                setUpgradeOpen(false);
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [upgradeOpen]);

    const countdown = `${String(Math.floor(secondsLeft / 60)).padStart(2, '0')}:${String(secondsLeft % 60).padStart(2, '0')}`;

    async function handleSave(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSaving(true);
        setError(null);

        const payload: Record<string, unknown> = {
            business_name: businessName,
            pb1_tax_pct: pb1Enabled ? parsePercent(pb1Rate) : 0,
            pph_final_pct: pphEnabled ? parsePercent(pphRate) : 0,
        };

        if (premiumView) {
            payload.gofood_commission_pct = parsePercent(gofoodRate);
            payload.grabfood_commission_pct = parsePercent(grabfoodRate);
            payload.shopeefood_commission_pct = parsePercent(shopeefoodRate);
        }

        const result = await apiPut<Tenant>('/api/v1/settings', payload);

        setSaving(false);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setTenant(result.data);
        setToast('Pengaturan toko & pajak berhasil disimpan.');
    }

    async function generatePairing() {
        const result = await apiPost<{ pairing: DevicePairing; token: string; scope: string }>(
            '/api/v1/device-pairings',
            { device_name: 'HP Kasir Android' },
        );

        if (!result.ok) {
            setError(result.message);

            return;
        }

        const pairing = result.data.pairing;
        setSecondsLeft(Math.max(0, Math.floor((new Date(pairing.expires_at).getTime() - Date.now()) / 1000)));
        void loadPairings();
        setToast(`Kode pairing ${pairing.pairing_code} dibuat.`);
    }

    async function revokePairing(id: string) {
        const result = await apiDelete<DevicePairing>(`/api/v1/device-pairings/${id}`);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setPairings((current) => current.filter((pairing) => pairing.id !== id));
        setToast('Perangkat kasir diputuskan.');
    }

    function confirmUpgrade() {
        setUpgradeOpen(false);
        router.visit('/pengaturan/premium');
    }

    return (
        <OwnerLayout
            active="pengaturan"
            section="Pengaturan Toko"
            title={premiumView ? 'Pairing HP Kasir' : 'Langganan'}
        >
            {/* Page Header */}
            <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-3">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">
                        {premiumView ? 'Pengaturan Toko & Pairing HP Kasir' : 'Pengaturan Toko & Langganan'}
                    </h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1.5">
                        {premiumView
                            ? 'Kelola profil usaha, konfigurasi pajak, tarif komisi ojol, dan sinkronisasi perangkat kasir Android.'
                            : 'Kelola profil usaha, konfigurasi pajak, dan status paket langganan Larisa Anda.'}
                    </p>
                </div>
                <Link
                    className="inline-flex items-center gap-2 self-start sm:self-center px-4 py-2.5 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors duration-150"
                    href="/pengaturan/kasir"
                >
                    <span className="material-symbols-outlined text-[18px]">manage_accounts</span>
                    <span>Manajemen Kasir &amp; Akses POS</span>
                </Link>
            </div>
            {error && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            {/* Two-Column Layout (55% / 45%) */}
            <div className="flex flex-col lg:flex-row gap-5 items-start">
                {/* Left Card: Profile & Tax / Commission Configuration */}
                <section className="w-full lg:w-[55%] bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm">
                    <div className="flex items-center justify-between pb-4 mb-6 border-b border-outline-variant/60">
                        <div>
                            <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                {premiumView
                                    ? 'Konfigurasi Pajak & Tarif Komisi Ojol'
                                    : 'Profil Usaha & Pengaturan Pajak'}
                            </h2>
                            <p className="font-body-sm text-body-sm text-on-surface-variant mt-0.5">
                                {premiumView
                                    ? 'Atur pajak dan tarif komisi default aplikasi ojol.'
                                    : 'Informasi ini akan tampil pada struk transaksi dan laporan keuangan.'}
                            </p>
                        </div>
                        {premiumView && (
                            <span className="material-symbols-outlined text-[20px] text-on-surface-variant">tune</span>
                        )}
                    </div>
                    <form className="space-y-6" onSubmit={handleSave}>
                        {/* Business Name */}
                        <div>
                            <label
                                className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                htmlFor="business-name"
                            >
                                Nama Usaha
                            </label>
                            <input
                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-all"
                                id="business-name"
                                type="text"
                                value={businessName}
                                onChange={(event) => setBusinessName(event.target.value)}
                            />
                        </div>
                        {/* Tax Configuration */}
                        <div className="space-y-4 pt-1">
                            <h3 className="font-title-md text-title-md text-on-surface">Pengaturan Pajak</h3>
                            <TaxRow
                                description={
                                    premiumView
                                        ? 'Dipisahkan dari omzet pemilik'
                                        : 'Ditambahkan otomatis ke total tagihan pelanggan.'
                                }
                                enabled={pb1Enabled}
                                label="Pajak Restoran (PB1)"
                                rate={pb1Rate}
                                onRateChange={setPb1Rate}
                                onToggle={() => setPb1Enabled((value) => !value)}
                            />
                            <TaxRow
                                description={
                                    premiumView
                                        ? 'Tarif pajak penghasilan usaha mikro'
                                        : 'Estimasi pajak penghasilan PP 23 pada laporan laba bersih.'
                                }
                                enabled={pphEnabled}
                                label="PPh Final UMKM"
                                rate={pphRate}
                                onRateChange={setPphRate}
                                onToggle={() => setPphEnabled((value) => !value)}
                            />
                        </div>
                        {/* Premium: Default Ojol Commission Rates */}
                        {premiumView && (
                            <div className="space-y-4 pt-2">
                                <h3 className="font-title-md text-title-md text-on-surface">
                                    Tarif Komisi Default Aplikasi Ojol
                                </h3>
                                <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
                                    {[
                                        { id: 'komisi-gofood', label: 'GoFood', value: gofoodRate, set: setGofoodRate },
                                        {
                                            id: 'komisi-grabfood',
                                            label: 'GrabFood',
                                            value: grabfoodRate,
                                            set: setGrabfoodRate,
                                        },
                                        {
                                            id: 'komisi-shopeefood',
                                            label: 'ShopeeFood',
                                            value: shopeefoodRate,
                                            set: setShopeefoodRate,
                                        },
                                    ].map((field) => (
                                        <div key={field.id}>
                                            <label
                                                className="block font-label-md text-label-md text-on-surface-variant mb-1.5"
                                                htmlFor={field.id}
                                            >
                                                {field.label}
                                            </label>
                                            <input
                                                className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                                                id={field.id}
                                                type="text"
                                                value={field.value}
                                                onChange={(event) => field.set(event.target.value)}
                                            />
                                        </div>
                                    ))}
                                </div>
                            </div>
                        )}
                        {/* Save */}
                        <div className="pt-2 flex items-center justify-end border-t border-outline-variant/60">
                            <button
                                className="inline-flex items-center justify-center gap-2 px-5 py-2.5 bg-primary-container hover:bg-primary text-on-primary font-label-lg text-label-lg rounded-lg transition-all duration-150 active:scale-95 shadow-sm disabled:opacity-70"
                                disabled={saving}
                                type="submit"
                            >
                                <span className="material-symbols-outlined text-[18px]">check</span>
                                {saving ? 'Menyimpan...' : premiumView ? 'Simpan Pengaturan' : 'Simpan Perubahan'}
                            </button>
                        </div>
                    </form>
                </section>
                {/* Right Card: Subscription & Pairing */}
                <section className="w-full lg:w-[45%] bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-6">
                    <div className="flex items-center justify-between pb-4 border-b border-outline-variant/60">
                        <div>
                            <h2 className="font-headline-sm text-headline-sm text-on-surface">
                                {premiumView
                                    ? 'Langganan & Pairing HP Kasir (Paket Premium)'
                                    : 'Status Langganan & Pairing Perangkat'}
                            </h2>
                            <p className="font-body-sm text-body-sm text-on-surface-variant mt-0.5">
                                Kelola paket aktif dan integrasi perangkat kasir Anda.
                            </p>
                        </div>
                        {premiumView && (
                            <span className="material-symbols-outlined text-[20px] text-secondary">
                                qr_code_scanner
                            </span>
                        )}
                    </div>
                    {/* Current Plan Box */}
                    <div className="p-4 rounded-xl bg-primary-fixed/35 border border-primary-fixed-dim/60">
                        <div className="flex items-center justify-between gap-2">
                            <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-primary-container text-on-primary font-label-md text-label-md">
                                <span className="material-symbols-outlined text-[14px]">verified</span>
                                {plan?.label ?? 'Memuat paket...'}
                                {plan?.is_trial ? ' Aktif' : ''}
                            </span>
                            <span className="font-label-md text-label-md text-on-primary-fixed-variant">
                                {plan?.is_trial ? 'Masa Uji Coba' : 'Tagihan Bulanan'}
                            </span>
                        </div>
                        <div className="mt-4">
                            <div className="font-headline-md text-headline-md text-on-surface tabular-nums">
                                {planPrice[plan?.tier ?? 'FREE'] ?? 'Rp 0'}{' '}
                                <span className="font-body-md text-body-md text-on-surface-variant font-normal">
                                    / bulan
                                </span>
                            </div>
                            <p className="font-body-sm text-body-sm text-on-primary-fixed-variant mt-1 flex items-center gap-1.5">
                                <span className="material-symbols-outlined text-[16px]">badge</span>
                                Peran Anda: {roleLabel}
                            </p>
                            <p className="font-body-sm text-body-sm text-on-primary-fixed-variant mt-1 flex items-center gap-1.5">
                                <span className="material-symbols-outlined text-[16px]">event_available</span>
                                {plan?.is_trial
                                    ? `Sisa ${plan.days_left} hari (berakhir ${new Date(plan.trial_ends_at).toLocaleDateString('id-ID')})`
                                    : plan?.tier === 'FREE'
                                      ? `Trial berakhir • hanya akses Kasir • akun aktif ${plan.account_age_days} hari`
                                      : `Paket aktif • akun berumur ${plan?.account_age_days ?? 0} hari`}
                            </p>
                        </div>
                    </div>
                    {premiumView && isPremium ? (
                        <>
                            {/* QR Pairing */}
                            <div className="space-y-4">
                                <p className="font-body-sm text-body-sm text-on-surface-variant leading-relaxed">
                                    Buat kode pairing lalu scan menggunakan aplikasi pendamping{' '}
                                    <span className="font-semibold text-on-surface">Larisa Collector</span> di HP kasir
                                    untuk menarik pesanan GoBiz, GrabMerchant, &amp; Shopee Partner secara real-time
                                    tanpa password pemilik.
                                </p>
                                <div className="p-6 rounded-xl bg-primary-fixed/40 border border-primary-fixed-dim flex flex-col items-center justify-center text-center">
                                    <div className="p-3 bg-surface-container-lowest rounded-xl border border-outline-variant shadow-sm mb-4">
                                        <span className="material-symbols-outlined text-[120px] text-on-surface leading-none">
                                            qr_code_2
                                        </span>
                                    </div>
                                    <p className="font-headline-sm text-headline-sm text-on-surface tracking-wider tabular-nums">
                                        {pairings[0]?.pairing_code ?? 'BELUM ADA'}
                                    </p>
                                    <p className="font-label-md text-label-md text-on-surface-variant tabular-nums mt-1">
                                        Berlaku selama{' '}
                                        <span className="font-semibold text-primary-container">
                                            {secondsLeft > 0 ? countdown : 'kode baru'}
                                        </span>
                                    </p>
                                </div>
                                <button
                                    className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-primary-container hover:bg-primary text-on-primary font-label-lg text-label-lg rounded-lg transition-all active:scale-95 shadow-sm"
                                    type="button"
                                    onClick={() => void generatePairing()}
                                >
                                    <span className="material-symbols-outlined text-[18px]">qr_code_2</span>
                                    Buat Kode Pairing Baru
                                </button>
                            </div>
                            {/* Connected Devices */}
                            <div className="pt-4 border-t border-outline-variant">
                                <h3 className="font-label-sm text-label-sm uppercase text-on-surface-variant mb-2.5">
                                    Perangkat Terhubung
                                </h3>
                                {pairings.length > 0 ? (
                                    <div className="flex flex-col gap-3">
                                        {pairings.map((pairing) => (
                                            <div
                                                className="flex flex-col sm:flex-row sm:items-center justify-between gap-3 p-3 rounded-xl bg-surface-container-low border border-outline-variant"
                                                key={pairing.id}
                                            >
                                                <div className="flex items-center gap-2.5">
                                                    <span className="w-2.5 h-2.5 rounded-full bg-primary-container shrink-0"></span>
                                                    <div>
                                                        <p className="font-label-lg text-label-lg text-on-surface">
                                                            {pairing.device_name}
                                                        </p>
                                                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                                                            Kode {pairing.pairing_code}
                                                        </p>
                                                    </div>
                                                </div>
                                                <button
                                                    className="self-start sm:self-center px-3 py-1.5 rounded-lg border border-error text-error hover:bg-error-container/40 font-label-md text-label-md active:scale-95 transition-all duration-150"
                                                    type="button"
                                                    onClick={() => void revokePairing(pairing.id)}
                                                >
                                                    Putuskan
                                                </button>
                                            </div>
                                        ))}
                                    </div>
                                ) : (
                                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                                        Tidak ada perangkat terhubung.
                                    </p>
                                )}
                            </div>
                        </>
                    ) : (
                        <div className="space-y-4">
                            <div className="flex items-start gap-3">
                                <div className="w-10 h-10 rounded-xl bg-secondary-fixed/50 text-secondary flex items-center justify-center shrink-0">
                                    <span className="material-symbols-outlined text-[22px]">lock</span>
                                </div>
                                <div>
                                    <h3 className="font-title-md text-title-md text-on-surface">
                                        Pairing QR Code HP Kasir (Eksklusif Premium)
                                    </h3>
                                    <p className="font-body-sm text-body-sm text-on-surface-variant mt-1 leading-relaxed">
                                        Aktifkan penarikan pesanan GoBiz, GrabMerchant, &amp; Shopee Partner secara
                                        real-time tanpa input manual.
                                    </p>
                                </div>
                            </div>
                            <button
                                className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 bg-secondary hover:bg-on-secondary-container text-on-secondary font-label-lg text-label-lg rounded-lg transition-all duration-150 active:scale-95 shadow-sm"
                                type="button"
                                onClick={() => setUpgradeOpen(true)}
                            >
                                <span className="material-symbols-outlined text-[18px]">workspace_premium</span>
                                Upgrade ke Paket Premium (Rp 80.000/bln)
                            </button>
                        </div>
                    )}
                </section>
            </div>
            {/* Toast Notification */}
            {toast !== null && (
                <div className="fixed bottom-6 right-6 z-50 flex items-center gap-2.5 px-4 py-3 rounded-xl bg-primary-container text-on-primary shadow-lg font-body-sm text-body-sm">
                    <span className="material-symbols-outlined text-[18px] text-primary-fixed">check_circle</span>
                    <span>{toast}</span>
                </div>
            )}
            {/* Self-Service Upgrade Modal */}
            {upgradeOpen && (
                <div
                    aria-labelledby="upgrade-modal-title"
                    aria-modal="true"
                    className="fixed inset-0 z-50 flex items-center justify-center bg-on-surface/25 backdrop-blur-[1px] p-4"
                    role="dialog"
                    onClick={() => setUpgradeOpen(false)}
                >
                    <div
                        className="w-full max-w-md bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-xl"
                        onClick={(event) => event.stopPropagation()}
                    >
                        <div className="flex items-start justify-between gap-3">
                            <div className="flex items-center gap-2.5">
                                <div className="w-9 h-9 rounded-lg bg-secondary-fixed/60 text-secondary flex items-center justify-center">
                                    <span className="material-symbols-outlined text-[20px]">workspace_premium</span>
                                </div>
                                <div>
                                    <h3
                                        className="font-headline-sm text-headline-sm text-on-surface"
                                        id="upgrade-modal-title"
                                    >
                                        Upgrade ke Paket Premium
                                    </h3>
                                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                                        Rp 80.000 / bulan
                                    </p>
                                </div>
                            </div>
                            <button
                                aria-label="Tutup modal"
                                className="p-1 rounded-lg text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface"
                                type="button"
                                onClick={() => setUpgradeOpen(false)}
                            >
                                <span className="material-symbols-outlined text-[20px]">close</span>
                            </button>
                        </div>
                        <p className="font-body-md text-body-md text-on-surface-variant mt-4">
                            Buka fitur Pairing QR Code HP Kasir untuk sinkronisasi otomatis pesanan GoBiz, GrabMerchant,
                            dan Shopee Partner langsung ke dapur Anda.
                        </p>
                        <div className="mt-6 flex items-center justify-end gap-2">
                            <button
                                className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={() => setUpgradeOpen(false)}
                            >
                                Nanti Saja
                            </button>
                            <button
                                className="px-4 py-2 rounded-lg bg-secondary hover:bg-on-secondary-container text-on-secondary font-label-lg text-label-lg transition-colors"
                                type="button"
                                onClick={confirmUpgrade}
                            >
                                Lanjutkan Pembayaran
                            </button>
                        </div>
                    </div>
                </div>
            )}
        </OwnerLayout>
    );
}

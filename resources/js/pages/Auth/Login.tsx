import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link, router } from '@inertiajs/react';

import { formValue, postJson, storeSession } from '../../lib/api';
import type { Session } from '../../lib/api';

type Mode = 'owner' | 'cashier';

export default function Login() {
    const [mode, setMode] = useState<Mode>('owner');
    const [showPassword, setShowPassword] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [processing, setProcessing] = useState(false);

    const ownerActive = mode === 'owner';

    async function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setError(null);

        if (!ownerActive) {
            setError('Masuk sebagai kasir dengan PIN shift belum tersedia.');

            return;
        }

        const form = new FormData(event.currentTarget);
        const email = formValue(form, 'email');
        const password = formValue(form, 'password');

        setProcessing(true);

        const result = await postJson<Session>('/api/v1/auth/login', { email, password });

        setProcessing(false);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        storeSession(result.data);
        router.visit(result.data.user.role === 'CASHIER' ? '/kasir' : '/dashboard');
    }

    return (
        <div className="bg-background text-on-surface antialiased min-h-screen flex flex-col lg:flex-row">
            {/* Left Editorial Panel (48% width on desktop) */}
            <aside className="w-full lg:w-[48%] bg-primary-container text-on-primary botanical-backdrop relative flex flex-col justify-between p-8 sm:p-10 lg:p-12 lg:min-h-screen overflow-hidden">
                {/* Top Brand & Pill */}
                <div className="relative z-10 flex flex-wrap items-center justify-between gap-3">
                    <div className="flex items-center gap-3">
                        <div className="w-9 h-9 rounded-lg bg-on-primary/10 border border-on-primary/20 flex items-center justify-center">
                            <span className="material-symbols-outlined text-on-primary text-[20px]">eco</span>
                        </div>
                        <span className="font-headline-md text-headline-md font-bold tracking-tight text-on-primary">
                            Larisa
                        </span>
                    </div>
                    <span className="inline-flex items-center px-2.5 py-1 rounded-lg bg-secondary text-on-secondary font-label-md text-label-md">
                        Sistem Kontrol Laba UMKM
                    </span>
                </div>
                {/* Center Editorial Headline & Floating Mini-Card */}
                <div className="relative z-10 my-10 lg:my-0 space-y-8 max-w-lg">
                    <h1 className="font-display-lg-mobile text-display-lg-mobile lg:font-display-lg lg:text-display-lg text-on-primary tracking-tight">
                        Pantau Stok Dapur dan Laba Bersih Riil dalam Satu Layar.
                    </h1>
                    {/* Floating Elevated Mini-Card */}
                    <div className="bg-surface-container-lowest text-on-surface rounded-xl p-5 shadow-lg border border-outline-variant/40">
                        <div className="flex flex-wrap items-start justify-between gap-3 mb-4">
                            <div>
                                <p className="font-label-md text-label-md text-on-surface-variant">Rekap Hari Ini</p>
                                <p className="font-headline-sm text-headline-sm text-on-surface tabular-nums mt-0.5">
                                    Laba Bersih Riil:{' '}
                                    <span className="text-primary-container font-bold">Rp 1.798.000</span>
                                </p>
                            </div>
                            <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg bg-surface-container text-primary-container font-label-md text-label-md tabular-nums">
                                <span className="material-symbols-outlined text-[15px]">trending_up</span>
                                +52,1% Margin
                            </span>
                        </div>
                        <div className="pt-3 border-t border-outline-variant/50 flex flex-wrap items-center gap-2">
                            <span className="px-2.5 py-1 rounded-lg bg-surface-container-low text-on-surface-variant font-label-md text-label-md">
                                Dine-in
                            </span>
                            <span className="px-2.5 py-1 rounded-lg bg-surface-container-low text-on-surface-variant font-label-md text-label-md">
                                GoFood
                            </span>
                            <span className="px-2.5 py-1 rounded-lg bg-surface-container-low text-on-surface-variant font-label-md text-label-md">
                                GrabFood
                            </span>
                            <span className="px-2.5 py-1 rounded-lg bg-surface-container-low text-on-surface-variant font-label-md text-label-md">
                                ShopeeFood
                            </span>
                        </div>
                    </div>
                </div>
                {/* Bottom Testimonial Quote */}
                <div className="relative z-10 pt-6 border-t border-on-primary/15 max-w-lg">
                    <p className="font-body-md text-body-md text-on-primary-container italic">
                        “Tidak ada lagi cerita ramai pesanan tapi modal habis tanpa sisa.”
                    </p>
                </div>
            </aside>
            {/* Right Login Form Area (52% width on desktop) */}
            <main className="w-full lg:w-[52%] bg-surface-container-low flex items-center justify-center p-6 sm:p-10 lg:p-12 min-h-[60vh] lg:min-h-screen">
                <div className="w-full max-w-[440px] bg-surface-container-lowest rounded-xl border border-outline-variant p-7 sm:p-8 shadow-sm">
                    {/* Header */}
                    <div className="mb-6">
                        <h2 className="font-headline-md text-headline-md text-on-surface">Selamat Datang Kembali</h2>
                        <p className="font-body-md text-body-md text-on-surface-variant mt-1.5">
                            Masuk ke akun usaha Anda untuk mengelola kasir dan laporan laba.
                        </p>
                    </div>
                    {/* Role Mode Switcher Pill */}
                    <div
                        aria-label="Mode Masuk"
                        className="grid grid-cols-2 p-1 rounded-lg bg-surface-container mb-6"
                        role="tablist"
                    >
                        <button
                            aria-selected={ownerActive}
                            className={`py-2 px-3 rounded-lg font-label-lg text-label-lg transition-all duration-150 ${
                                ownerActive
                                    ? 'bg-surface-container-lowest text-primary-container shadow-sm'
                                    : 'text-on-surface-variant hover:text-on-surface'
                            }`}
                            role="tab"
                            type="button"
                            onClick={() => setMode('owner')}
                        >
                            Pemilik / Admin
                        </button>
                        <button
                            aria-selected={!ownerActive}
                            className={`py-2 px-3 rounded-lg font-label-lg text-label-lg transition-all duration-150 ${
                                !ownerActive
                                    ? 'bg-surface-container-lowest text-primary-container shadow-sm'
                                    : 'text-on-surface-variant hover:text-on-surface'
                            }`}
                            role="tab"
                            type="button"
                            onClick={() => setMode('cashier')}
                        >
                            Kasir (PIN Shift)
                        </button>
                    </div>
                    {/* Login Form */}
                    <form action="#" className="space-y-4" method="POST" onSubmit={handleSubmit}>
                        {/* Owner / Admin Fields */}
                        <div className={ownerActive ? 'space-y-4' : 'space-y-4 hidden'}>
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="email"
                                >
                                    Email Usaha
                                </label>
                                <input
                                    className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface placeholder:text-outline font-body-md text-body-md focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                    id="email"
                                    name="email"
                                    placeholder="nama@usahakamu.id"
                                    required
                                    type="email"
                                    disabled={!ownerActive}
                                />
                            </div>
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="password"
                                >
                                    Kata Sandi
                                </label>
                                <div className="relative">
                                    <input
                                        className="w-full h-10 pl-3 pr-10 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface placeholder:text-outline font-body-md text-body-md focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                        id="password"
                                        name="password"
                                        placeholder="Masukkan kata sandi"
                                        required
                                        type={showPassword ? 'text' : 'password'}
                                        disabled={!ownerActive}
                                    />
                                    <button
                                        aria-label="Tampilkan kata sandi"
                                        className="absolute inset-y-0 right-0 px-3 flex items-center text-on-surface-variant hover:text-on-surface transition-colors"
                                        type="button"
                                        onClick={() => setShowPassword((value) => !value)}
                                    >
                                        <span className="material-symbols-outlined text-[18px]">
                                            {showPassword ? 'visibility_off' : 'visibility'}
                                        </span>
                                    </button>
                                </div>
                            </div>
                        </div>
                        {/* Cashier PIN Fields (Hidden by default) */}
                        <div className={ownerActive ? 'space-y-4 hidden' : 'space-y-4'}>
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="outlet-code"
                                >
                                    Kode Outlet
                                </label>
                                <input
                                    className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface placeholder:text-outline font-body-md text-body-md focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                    id="outlet-code"
                                    name="outlet_code"
                                    placeholder="Contoh: KOP-JKT01"
                                    type="text"
                                    disabled={ownerActive}
                                />
                            </div>
                            <div>
                                <label
                                    className="block font-label-lg text-label-lg text-on-surface mb-1.5"
                                    htmlFor="pin-shift"
                                >
                                    PIN Shift Kasir (6 Digit)
                                </label>
                                <input
                                    className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface placeholder:text-outline font-body-md text-body-md tracking-widest tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                    id="pin-shift"
                                    inputMode="numeric"
                                    maxLength={6}
                                    name="pin_shift"
                                    placeholder="••••••"
                                    type="password"
                                    disabled={ownerActive}
                                />
                            </div>
                        </div>
                        {/* Utility Row */}
                        <div className="flex items-center justify-between pt-1">
                            <label className="inline-flex items-center gap-2 cursor-pointer select-none">
                                <input
                                    className="w-4 h-4 rounded border-outline-variant text-primary-container focus:ring-primary-container/20"
                                    type="checkbox"
                                />
                                <span className="font-body-sm text-body-sm text-on-surface-variant">
                                    Ingat sesi di perangkat ini
                                </span>
                            </label>
                            <a className="font-label-lg text-label-lg text-secondary hover:underline" href="#">
                                Lupa kata sandi?
                            </a>
                        </div>
                        {error && (
                            <div
                                className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </div>
                        )}
                        {/* Primary CTA Button */}
                        <button
                            className="w-full h-11 rounded-lg bg-primary-container hover:bg-primary text-on-primary font-label-lg text-label-lg font-semibold transition-colors duration-150 flex items-center justify-center gap-2 mt-2 disabled:opacity-70"
                            type="submit"
                            disabled={processing}
                        >
                            <span>Masuk ke Dashboard</span>
                            <span
                                className={`material-symbols-outlined text-[18px] ${processing ? 'animate-spin' : ''}`}
                            >
                                {processing ? 'progress_activity' : 'arrow_forward'}
                            </span>
                        </button>
                    </form>
                    {/* Divider & Footer Link */}
                    <div className="mt-6 pt-5 border-t border-outline-variant/60 text-center">
                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                            Belum mendaftarkan usaha Anda?
                            <Link
                                className="text-primary-container font-semibold hover:underline ml-1"
                                href="/register"
                            >
                                Daftar Gratis 14 Hari
                            </Link>
                        </p>
                    </div>
                </div>
            </main>
        </div>
    );
}

import { useState } from 'react';
import { Link, useForm } from '@inertiajs/react';

export default function Register() {
    const [showPassword, setShowPassword] = useState(false);
    const [showConfirmPassword, setShowConfirmPassword] = useState(false);
    const form = useForm({
        business_name: '',
        full_name: '',
        email: '',
        password: '',
        password_confirmation: '',
    });

    const error =
        form.errors.business_name ?? form.errors.full_name ?? form.errors.email ?? form.errors.password ?? null;

    function handleRegister(event: React.FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (form.processing) {
            return;
        }

        form.post('/register');
    }

    return (
        <div className="bg-background text-on-background min-h-screen flex items-center justify-center p-4 sm:p-6 lg:p-8 antialiased">
            <main className="w-full max-w-6xl mx-auto">
                <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 lg:gap-8 items-stretch">
                    {/* Left Value Proposition Panel (42% -> 5 cols on 12-col grid) */}
                    <section className="lg:col-span-5 bg-surface-container-low border border-outline-variant rounded-xl p-6 sm:p-8 flex flex-col justify-between gap-8">
                        <div className="space-y-6">
                            {/* Top Wordmark & Badge */}
                            <div className="flex flex-wrap items-center justify-between gap-3">
                                <div className="flex items-center gap-2.5">
                                    <div className="w-9 h-9 rounded-xl bg-primary-container text-on-primary flex items-center justify-center shadow-sm">
                                        <span className="material-symbols-outlined text-[20px]">eco</span>
                                    </div>
                                    <span className="font-headline-md text-headline-md text-primary-container font-bold tracking-tight">
                                        Larisa
                                    </span>
                                </div>
                                <span className="inline-flex items-center px-2.5 py-1 rounded-lg bg-secondary-fixed text-on-secondary-fixed-variant font-label-md text-label-md">
                                    Gratis 14 Hari Penuh • Tanpa Kartu Kredit
                                </span>
                            </div>
                            {/* Headline */}
                            <div className="space-y-2">
                                <h1 className="font-headline-lg text-headline-lg text-primary-container">
                                    Mulai Kendalikan Laba Bersih Usaha Anda Hari Ini.
                                </h1>
                            </div>
                            {/* Clean Checkmark Benefit List */}
                            <ul className="space-y-4 pt-1">
                                <li className="flex items-start gap-3">
                                    <span
                                        className="material-symbols-outlined text-primary-container text-[20px] shrink-0 mt-0.5"
                                        style={{ fontVariationSettings: "'FILL' 1" }}
                                    >
                                        check_circle
                                    </span>
                                    <span className="font-body-md text-body-md text-on-surface">
                                        Otomatis potong stok bahan baku gudang setiap pesanan masuk
                                    </span>
                                </li>
                                <li className="flex items-start gap-3">
                                    <span
                                        className="material-symbols-outlined text-primary-container text-[20px] shrink-0 mt-0.5"
                                        style={{ fontVariationSettings: "'FILL' 1" }}
                                    >
                                        check_circle
                                    </span>
                                    <span className="font-body-md text-body-md text-on-surface">
                                        Hitung HPP, pajak PB1/PPh, dan laba bersih harian secara instan
                                    </span>
                                </li>
                                <li className="flex items-start gap-3">
                                    <span
                                        className="material-symbols-outlined text-primary-container text-[20px] shrink-0 mt-0.5"
                                        style={{ fontVariationSettings: "'FILL' 1" }}
                                    >
                                        check_circle
                                    </span>
                                    <span className="font-body-md text-body-md text-on-surface">
                                        Tarik pesanan GoFood, GrabFood, &amp; ShopeeFood real-time (Paket Premium)
                                    </span>
                                </li>
                            </ul>
                        </div>
                        {/* Transparent Pricing Comparison Summary Box */}
                        <div className="bg-surface-container-lowest border border-outline-variant rounded-xl p-5 space-y-3.5 shadow-sm">
                            <div className="flex items-center justify-between gap-4 pb-3 border-b border-outline-variant/60">
                                <span className="font-body-md text-body-md text-on-surface font-medium">
                                    Paket Pro (Operasional Internal)
                                </span>
                                <span className="font-title-md text-title-md text-on-surface font-bold tabular-nums whitespace-nowrap">
                                    Rp 30.000 / bln
                                </span>
                            </div>
                            <div className="flex items-center justify-between gap-4 pb-3 border-b border-outline-variant/60">
                                <span className="font-body-md text-body-md text-on-surface font-medium">
                                    Paket Premium (Omnichannel + Auto Ojol)
                                </span>
                                <span className="font-title-md text-title-md text-secondary font-bold tabular-nums whitespace-nowrap">
                                    Rp 80.000 / bln
                                </span>
                            </div>
                            <p className="font-body-sm text-body-sm text-on-surface-variant leading-relaxed">
                                Setelah masa uji coba 14 hari berakhir, bebas pilih paket sesuai kebutuhan gerai.
                            </p>
                        </div>
                    </section>
                    {/* Right Registration Card (58% -> 7 cols on 12-col grid) */}
                    <section className="lg:col-span-7 bg-surface-container-lowest border border-outline-variant rounded-xl p-6 sm:p-8 lg:p-10 shadow-sm flex flex-col justify-center">
                        <div className="space-y-6">
                            {/* Header */}
                            <div className="space-y-1.5">
                                <h2 className="font-headline-lg text-headline-lg text-on-surface">
                                    Buat Akun Usaha Baru
                                </h2>
                                <p className="font-body-md text-body-md text-on-surface-variant">
                                    Siapkan kasir digital dan gudang bahan baku hanya dalam 2 menit.
                                </p>
                            </div>
                            {/* Registration Form */}
                            <form className="space-y-4" onSubmit={handleRegister}>
                                {/* Input 1: Full Width */}
                                <div className="space-y-1.5">
                                    <label
                                        className="block font-label-lg text-label-lg text-on-surface"
                                        htmlFor="business-name"
                                    >
                                        Nama Usaha / Kedai
                                    </label>
                                    <input
                                        className="w-full h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                        id="business-name"
                                        name="business_name"
                                        placeholder="Contoh: Kopi Senja Bandar Lampung"
                                        required
                                        type="text"
                                        value={form.data.business_name}
                                        onChange={(event) => form.setData('business_name', event.target.value)}
                                    />
                                </div>
                                {/* Input 2 & 3: Half Width */}
                                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                                    <div className="space-y-1.5">
                                        <label
                                            className="block font-label-lg text-label-lg text-on-surface"
                                            htmlFor="owner-name"
                                        >
                                            Nama Lengkap Pemilik
                                        </label>
                                        <input
                                            className="w-full h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                            id="owner-name"
                                            name="full_name"
                                            placeholder="Nama Anda"
                                            required
                                            type="text"
                                            value={form.data.full_name}
                                            onChange={(event) => form.setData('full_name', event.target.value)}
                                        />
                                    </div>
                                    <div className="space-y-1.5">
                                        <label
                                            className="block font-label-lg text-label-lg text-on-surface"
                                            htmlFor="whatsapp"
                                        >
                                            Nomor WhatsApp
                                        </label>
                                        <input
                                            className="w-full h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                            id="whatsapp"
                                            name="whatsapp"
                                            placeholder="0812-xxxx-xxxx"
                                            required
                                            type="tel"
                                        />
                                    </div>
                                </div>
                                {/* Input 4: Full Width */}
                                <div className="space-y-1.5">
                                    <label
                                        className="block font-label-lg text-label-lg text-on-surface"
                                        htmlFor="email"
                                    >
                                        Email Aktif
                                    </label>
                                    <input
                                        className="w-full h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                        id="email"
                                        name="email"
                                        placeholder="pemilik@usahakamu.id"
                                        required
                                        type="email"
                                        value={form.data.email}
                                        onChange={(event) => form.setData('email', event.target.value)}
                                    />
                                </div>
                                {/* Input 5 & 6: Half Width */}
                                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                                    <div className="space-y-1.5">
                                        <label
                                            className="block font-label-lg text-label-lg text-on-surface"
                                            htmlFor="password"
                                        >
                                            Kata Sandi
                                        </label>
                                        <div className="relative">
                                            <input
                                                className="w-full h-10 pl-3.5 pr-10 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                                id="password"
                                                minLength={8}
                                                name="password"
                                                placeholder="Minimal 8 karakter"
                                                required
                                                type={showPassword ? 'text' : 'password'}
                                                value={form.data.password}
                                                onChange={(event) => form.setData('password', event.target.value)}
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
                                    <div className="space-y-1.5">
                                        <label
                                            className="block font-label-lg text-label-lg text-on-surface"
                                            htmlFor="confirm-password"
                                        >
                                            Konfirmasi Kata Sandi
                                        </label>
                                        <div className="relative">
                                            <input
                                                className="w-full h-10 pl-3.5 pr-10 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                                                id="confirm-password"
                                                minLength={8}
                                                name="password_confirmation"
                                                placeholder="Ulangi kata sandi"
                                                required
                                                type={showConfirmPassword ? 'text' : 'password'}
                                                value={form.data.password_confirmation}
                                                onChange={(event) =>
                                                    form.setData('password_confirmation', event.target.value)
                                                }
                                            />
                                            <button
                                                aria-label="Tampilkan konfirmasi kata sandi"
                                                className="absolute inset-y-0 right-0 px-3 flex items-center text-on-surface-variant hover:text-on-surface transition-colors"
                                                type="button"
                                                onClick={() => setShowConfirmPassword((value) => !value)}
                                            >
                                                <span className="material-symbols-outlined text-[18px]">
                                                    {showConfirmPassword ? 'visibility_off' : 'visibility'}
                                                </span>
                                            </button>
                                        </div>
                                    </div>
                                </div>
                                {/* Soft Sage Trial Confirmation Banner */}
                                <div className="bg-primary-fixed/40 border border-primary-fixed-dim rounded-xl p-3.5 flex items-start gap-3">
                                    <span
                                        className="material-symbols-outlined text-primary-container text-[20px] shrink-0 mt-0.5"
                                        style={{ fontVariationSettings: "'FILL' 1" }}
                                    >
                                        auto_awesome
                                    </span>
                                    <p className="font-body-sm text-body-sm text-on-primary-fixed-variant">
                                        Akun baru otomatis mendapatkan akses penuh Paket Premium selama 14 hari pertama.
                                    </p>
                                </div>
                                {error && (
                                    <div
                                        className="rounded-lg border border-error/40 bg-error-container px-3.5 py-2.5 font-body-sm text-body-sm text-on-error-container"
                                        role="alert"
                                    >
                                        {error}
                                    </div>
                                )}
                                {/* Primary Full-Width CTA Button */}
                                <button
                                    className="w-full py-3 px-4 rounded-lg bg-primary-container hover:bg-primary text-on-primary font-label-lg text-label-lg font-semibold transition-all duration-150 active:scale-[0.99] flex items-center justify-center gap-2 shadow-sm disabled:opacity-70"
                                    type="submit"
                                    disabled={form.processing}
                                >
                                    {form.processing && (
                                        <>
                                            <span className="material-symbols-outlined text-[18px] animate-spin">
                                                progress_activity
                                            </span>
                                            <span>Menyiapkan Ruang Kerja Anda...</span>
                                        </>
                                    )}
                                    {!form.processing && (
                                        <>
                                            <span>Daftar &amp; Mulai Uji Coba Gratis 14 Hari</span>
                                            <span className="material-symbols-outlined text-[18px]">arrow_forward</span>
                                        </>
                                    )}
                                </button>
                            </form>
                            {/* Bottom Link */}
                            <div className="text-center pt-1">
                                <p className="font-body-md text-body-md text-on-surface-variant">
                                    Sudah memiliki akun Larisa?
                                    <Link className="text-secondary hover:underline font-medium ml-1" href="/login">
                                        Masuk di sini
                                    </Link>
                                </p>
                            </div>
                        </div>
                    </section>
                </div>
            </main>
        </div>
    );
}

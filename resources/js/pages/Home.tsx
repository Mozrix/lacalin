import { Fragment } from 'react';
import { Link } from '@inertiajs/react';

function Icon({ name, size, className = '' }: { name: string; size: number; className?: string }) {
    return (
        <span className={`material-symbols-outlined ${className}`} style={{ fontSize: size }}>
            {name}
        </span>
    );
}

const trustPoints = [
    { icon: 'credit_card_off', label: 'Tanpa Kartu Kredit', tabular: false },
    { icon: 'support_agent', label: 'Gratis Bantu Input Menu & Resep', tabular: false },
    { icon: 'payments', label: 'Mulai dari Rp 1.000 / Hari', tabular: true },
];

const features = [
    {
        badge: '01 • Kontrol Gudang',
        badgeClass: 'bg-secondary/10 text-secondary',
        title: 'Anti Kebocoran Bahan Baku',
        body: 'Stok susu, kopi, atau bahan dapur otomatis terpotong presisi sesuai takaran resep setiap kali transaksi terjadi—bukan sekadar hitung jumlah gelas terjual.',
    },
    {
        badge: '02 • Laba Riil',
        badgeClass: 'bg-primary-container text-on-primary',
        title: 'Pisahkan Omzet Kotor vs. Untung Bersih',
        body: 'Sistem otomatis menghitung modal HPP, pajak PB1/PPh, serta potongan komisi GoFood, GrabFood, & ShopeeFood 20% sehingga laba bersih harian langsung terlihat.',
    },
    {
        badge: '03 • Satu Layar Terpadu',
        badgeClass: 'bg-secondary/10 text-secondary',
        title: 'Gabung Pesanan Toko & Ojol Real-Time',
        body: 'Tidak perlu lagi rekap manual berjam-jam saat tutup toko. Seluruh pesanan Dine-in, Takeaway, dan aplikasi pesan-antar menyatu otomatis dalam satu laporan.',
    },
];

const steps = [
    {
        badge: 'Langkah 1',
        title: 'Input Stok Gudang & Resep Massal',
        body: 'Masukkan stok bahan sekali dan centang takaran ke banyak menu sekaligus dalam hitungan detik.',
    },
    {
        badge: 'Langkah 2',
        title: 'Jualan di Kasir & Terima Order Ojol',
        body: 'Catat pesanan Dine-in/Takeaway dan biarkan pesanan GoFood, GrabFood, & ShopeeFood masuk otomatis.',
    },
    {
        badge: 'Langkah 3',
        title: 'Pantau Laporan Laba Bersih (Lapkeu)',
        body: 'Cek keuntungan bersih riil kapan saja dari HP atau laptop tanpa perlu keahlian akuntansi.',
    },
];

const liveOrders = [
    {
        reference: '#GF-8821',
        channel: 'GoFood',
        icon: 'delivery_dining',
        iconClass: 'bg-secondary/10 text-secondary',
        badgeClass: 'bg-secondary/10 text-secondary',
        summary: '2x Kopi Susu Aren • 1x Croissant',
        amount: '+Rp 68.800',
    },
    {
        reference: '#DN-0142',
        channel: 'Dine-in Meja 4',
        icon: 'restaurant',
        iconClass: 'bg-primary-fixed text-on-primary-fixed',
        badgeClass: 'bg-primary-fixed text-on-primary-fixed',
        summary: '2x Rice Bowl Ayam • 2x Es Teh',
        amount: '+Rp 84.500',
    },
];

const proFeatures = [
    'Kasir POS Dine-in & Takeaway',
    'Gudang Bahan Baku & Potong Stok Resep',
    'CRUD Produk, Kalkulator HPP & Pajak',
    'Cetak Struk Thermal 58mm/80mm',
    'Laporan Keuangan Internal',
];

const premiumFeatures = [
    'Semua Fitur Lengkap Paket Pro',
    'Tarik Pesanan GoFood, GrabFood, & ShopeeFood Real-Time',
    'Gabung Riwayat Pesanan Offline & Online',
    'Pemisahan Otomatis Komisi & Subsidi Promo',
    'Peringatan Stok Kritis & Rekap Tutup Toko',
];

const footerLinks = [
    { label: 'Kenapa Larisa', href: '#kenapa-larisa' },
    { label: 'Cara Kerja', href: '#cara-kerja' },
    { label: 'Harga Paket', href: '#harga-paket' },
    { label: 'Bantuan Setup', href: '#bantuan-setup' },
];

export default function Home() {
    return (
        <div className="bg-background text-on-surface font-body-md text-body-md antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            {/* 1. Sticky Top Navigation Bar */}
            <header className="sticky top-0 z-50 w-full bg-surface-container-lowest border-b border-outline-variant shadow-sm">
                <div className="flex justify-between items-center w-full max-w-7xl mx-auto px-4 sm:px-8 py-4">
                    {/* Left: Brand Wordmark + Tagline Pill */}
                    <a className="flex items-center gap-3" href="#">
                        <div className="w-9 h-9 rounded-[6px] bg-primary-container flex items-center justify-center text-on-primary shadow-sm">
                            <svg
                                className="w-5 h-5"
                                fill="none"
                                stroke="currentColor"
                                strokeLinecap="round"
                                strokeLinejoin="round"
                                strokeWidth={2.2}
                                viewBox="0 0 24 24"
                            >
                                <path d="M4 19h16"></path>
                                <path d="M6 15l4-6 4 4 5-7"></path>
                                <circle cx="19" cy="6" fill="currentColor" r="1.5"></circle>
                            </svg>
                        </div>
                        <div className="flex items-center gap-2.5">
                            <span className="font-headline-md text-headline-md font-bold text-primary tracking-tight">
                                Larisa
                            </span>
                            <span className="hidden sm:inline-flex items-center px-2 py-0.5 rounded-[6px] bg-surface-container-low border border-outline-variant font-label-sm text-label-sm text-on-surface-variant">
                                Laba Riil Usaha
                            </span>
                        </div>
                    </a>
                    {/* Center: Navigation Links */}
                    <nav className="hidden md:flex items-center gap-7">
                        <a
                            className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary transition-colors duration-200"
                            href="#kenapa-larisa"
                        >
                            Kenapa Larisa
                        </a>
                        <a
                            className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary transition-colors duration-200"
                            href="#cara-kerja"
                        >
                            Cara Kerja
                        </a>
                        <a
                            className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary transition-colors duration-200"
                            href="#harga-paket"
                        >
                            Harga Paket
                        </a>
                        <a
                            className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary transition-colors duration-200"
                            href="#bantuan-setup"
                        >
                            Bantuan Setup
                        </a>
                    </nav>
                    {/* Right: Actions */}
                    <div className="flex items-center gap-3">
                        <Link
                            className="px-4 py-2 rounded-[6px] font-label-lg text-label-lg text-primary hover:bg-surface-container-low transition-colors duration-200"
                            href="/login"
                        >
                            Masuk
                        </Link>
                        <Link
                            className="px-4 py-2 rounded-[6px] bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors duration-200 active:scale-95"
                            href="/register"
                        >
                            Coba Gratis 14 Hari
                        </Link>
                    </div>
                </div>
            </header>
            <main>
                {/* 2. Hero Section & Trust Metrics Strip */}
                <section className="bg-background pt-12 pb-16 lg:pt-20 lg:pb-24">
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-center">
                            {/* Left Column */}
                            <div className="lg:col-span-6 space-y-6">
                                <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-[6px] bg-secondary/10 border border-secondary/20 text-secondary font-label-md text-label-md">
                                    <Icon name="verified" size={16} />
                                    <span>Sistem Anti-Boncos UMKM Kuliner</span>
                                </div>
                                <h1 className="font-display-lg-mobile md:font-display-lg text-display-lg-mobile md:text-display-lg text-on-surface">
                                    Ramai Pesanan Saja Tidak Cukup—Kawal Laba Bersih Riil Setiap Hari
                                </h1>
                                <p className="font-body-lg text-body-lg text-on-surface-variant leading-relaxed">
                                    Otomatiskan pemotongan stok bahan baku sesuai resep dan hitung laba bersih real-time
                                    dari setiap transaksi Dine-in, GoFood, GrabFood, hingga ShopeeFood tanpa rekap
                                    manual.
                                </p>
                                <div className="flex flex-col sm:flex-row items-stretch sm:items-center gap-3.5 pt-2">
                                    <Link
                                        className="inline-flex items-center justify-center gap-2 px-5 py-3 rounded-[6px] bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors duration-200 shadow-sm active:scale-95"
                                        href="/register"
                                    >
                                        <span>Mulai Free Trial 14 Hari</span>
                                        <Icon name="arrow_forward" size={18} />
                                    </Link>
                                    <a
                                        className="inline-flex items-center justify-center gap-2 px-5 py-3 rounded-[6px] bg-surface-container-lowest border border-secondary text-secondary font-label-lg text-label-lg hover:bg-secondary/5 transition-colors duration-200 active:scale-95"
                                        href="#demo-kasir"
                                    >
                                        <Icon name="point_of_sale" size={18} />
                                        <span>Lihat Demo Kasir</span>
                                    </a>
                                </div>
                            </div>
                            {/* Right Column: Elevated Browser Mockup */}
                            <div className="lg:col-span-6">
                                <div className="bg-surface-container-lowest rounded-[10px] border border-outline-variant shadow-[0_12px_32px_rgba(22,33,28,0.08)] overflow-hidden">
                                    {/* Browser Top Bar */}
                                    <div className="bg-surface-container-low border-b border-outline-variant px-4 py-3 flex items-center justify-between">
                                        <div className="flex items-center gap-2">
                                            <span className="w-2.5 h-2.5 rounded-full bg-outline-variant"></span>
                                            <span className="w-2.5 h-2.5 rounded-full bg-outline-variant"></span>
                                            <span className="w-2.5 h-2.5 rounded-full bg-outline-variant"></span>
                                        </div>
                                        <div className="px-3 py-1 rounded-[6px] bg-surface-container-lowest border border-outline-variant font-label-sm text-label-sm text-on-surface-variant">
                                            app.larisa.id/dashboard-laba
                                        </div>
                                        <div className="flex items-center gap-1.5 text-primary-container font-label-sm text-label-sm">
                                            <span className="w-2 h-2 rounded-full bg-primary-container"></span>
                                            <span>Live</span>
                                        </div>
                                    </div>
                                    {/* Dashboard Content */}
                                    <div className="p-5 sm:p-6 space-y-5 bg-surface-container-lowest">
                                        {/* Primary Net Profit Card */}
                                        <div className="p-5 rounded-[10px] bg-surface-container-low border border-outline-variant">
                                            <div className="flex flex-wrap items-start justify-between gap-3">
                                                <div>
                                                    <p className="font-label-md text-label-md text-on-surface-variant">
                                                        Laba Bersih Riil Hari Ini
                                                    </p>
                                                    <p className="font-display-lg text-display-lg text-primary tabular-nums mt-1">
                                                        Rp 1.798.000
                                                    </p>
                                                </div>
                                                <span className="inline-flex items-center gap-1 px-2.5 py-1 rounded-[6px] bg-primary-fixed text-on-primary-fixed font-label-md text-label-md tabular-nums">
                                                    <Icon name="trending_up" size={15} />
                                                    Margin 52,1%
                                                </span>
                                            </div>
                                            <div className="grid grid-cols-3 gap-3 mt-4 pt-4 border-t border-outline-variant">
                                                <div>
                                                    <p className="font-label-sm text-label-sm text-on-surface-variant">
                                                        Omzet Kotor
                                                    </p>
                                                    <p className="font-title-md text-title-md text-on-surface tabular-nums">
                                                        Rp 3.450.000
                                                    </p>
                                                </div>
                                                <div>
                                                    <p className="font-label-sm text-label-sm text-on-surface-variant">
                                                        HPP Bahan
                                                    </p>
                                                    <p className="font-title-md text-title-md text-on-surface tabular-nums">
                                                        Rp 1.180.000
                                                    </p>
                                                </div>
                                                <div>
                                                    <p className="font-label-sm text-label-sm text-on-surface-variant">
                                                        Komisi Ojol
                                                    </p>
                                                    <p className="font-title-md text-title-md text-secondary tabular-nums">
                                                        Rp 472.000
                                                    </p>
                                                </div>
                                            </div>
                                        </div>
                                        {/* Live Order Cards */}
                                        <div className="space-y-2.5">
                                            <div className="flex items-center justify-between">
                                                <p className="font-label-md text-label-md text-on-surface-variant">
                                                    Pesanan Masuk Real-Time
                                                </p>
                                                <span className="font-label-sm text-label-sm text-secondary">
                                                    Sinkronisasi Otomatis
                                                </span>
                                            </div>
                                            {liveOrders.map((order) => (
                                                <div
                                                    className="p-3.5 rounded-[10px] bg-surface-container-lowest border border-outline-variant flex items-center justify-between gap-3"
                                                    key={order.reference}
                                                >
                                                    <div className="flex items-center gap-3">
                                                        <div
                                                            className={`w-9 h-9 rounded-[6px] flex items-center justify-center ${order.iconClass}`}
                                                        >
                                                            <Icon name={order.icon} size={18} />
                                                        </div>
                                                        <div>
                                                            <div className="flex items-center gap-2">
                                                                <span className="font-title-md text-title-md text-on-surface">
                                                                    {order.reference}
                                                                </span>
                                                                <span
                                                                    className={`px-2 py-0.5 rounded-[6px] font-label-sm text-label-sm ${order.badgeClass}`}
                                                                >
                                                                    {order.channel}
                                                                </span>
                                                            </div>
                                                            <p className="font-body-sm text-body-sm text-on-surface-variant">
                                                                {order.summary}
                                                            </p>
                                                        </div>
                                                    </div>
                                                    <div className="text-right">
                                                        <p className="font-title-md text-title-md text-primary tabular-nums">
                                                            {order.amount}
                                                        </p>
                                                        <p className="font-label-sm text-label-sm text-on-surface-variant">
                                                            Laba Riil
                                                        </p>
                                                    </div>
                                                </div>
                                            ))}
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>
                        {/* Bottom Hero Trust Strip */}
                        <div className="mt-12 lg:mt-16 p-4 sm:p-5 rounded-[10px] bg-surface-container border border-outline-variant">
                            <div className="grid grid-cols-1 md:grid-cols-3 gap-4 md:gap-6">
                                {trustPoints.map((point) => (
                                    <div
                                        className="flex items-center justify-center md:justify-start gap-3"
                                        key={point.label}
                                    >
                                        <div className="w-8 h-8 rounded-[6px] bg-surface-container-lowest border border-outline-variant flex items-center justify-center text-primary-container">
                                            <Icon name={point.icon} size={18} />
                                        </div>
                                        <span
                                            className={`font-label-lg text-label-lg text-on-surface ${
                                                point.tabular ? 'tabular-nums' : ''
                                            }`}
                                        >
                                            {point.label}
                                        </span>
                                    </div>
                                ))}
                            </div>
                        </div>
                    </div>
                </section>
                {/* 3. Promotional Value Section — "Kenapa Harus Pakai Larisa?" */}
                <section
                    className="bg-surface-container-lowest py-16 lg:py-24 border-y border-outline-variant"
                    id="kenapa-larisa"
                >
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="max-w-2xl mx-auto text-center space-y-4">
                            <span className="inline-flex items-center px-3 py-1 rounded-[6px] bg-secondary/10 text-secondary font-label-md text-label-md">
                                Solusi Masalah Pedagang Kuliner
                            </span>
                            <h2 className="font-headline-lg text-headline-lg text-on-surface">
                                Kenapa Harus Pakai Larisa?
                            </h2>
                            <p className="font-body-lg text-body-lg text-on-surface-variant">
                                Dirancang khusus untuk menjawab tiga penyebab utama usaha kuliner ramai pembeli tetapi
                                keuntungan bersihnya menghilang.
                            </p>
                        </div>
                        <div className="grid grid-cols-1 md:grid-cols-3 gap-6 mt-12">
                            {features.map((feature) => (
                                <div
                                    className="p-6 rounded-[10px] bg-background border border-outline-variant shadow-[0_1px_3px_rgba(22,33,28,0.04)] flex flex-col justify-between space-y-4"
                                    key={feature.badge}
                                >
                                    <div className="space-y-4">
                                        <span
                                            className={`inline-flex items-center px-2.5 py-1 rounded-[6px] font-label-md text-label-md ${feature.badgeClass}`}
                                        >
                                            {feature.badge}
                                        </span>
                                        <h3 className="font-headline-sm text-headline-sm text-on-surface">
                                            {feature.title}
                                        </h3>
                                        <p className="font-body-md text-body-md text-on-surface-variant leading-relaxed">
                                            {feature.body}
                                        </p>
                                    </div>
                                </div>
                            ))}
                        </div>
                    </div>
                </section>
                {/* 4. How It Works Banner — "Mulai Tertata dalam 3 Langkah Mudah" */}
                <section className="bg-background py-16 lg:py-24" id="cara-kerja">
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="max-w-2xl mx-auto text-center space-y-3 mb-12">
                            <h2 className="font-headline-lg text-headline-lg text-on-surface">
                                Mulai Tertata dalam 3 Langkah Mudah
                            </h2>
                            <p className="font-body-lg text-body-lg text-on-surface-variant">
                                Dari input bahan baku hingga laporan laba bersih harian, semuanya berjalan otomatis.
                            </p>
                        </div>
                        <div className="grid grid-cols-1 lg:grid-cols-11 gap-4 items-stretch">
                            {steps.map((step, index) => (
                                <Fragment key={step.title}>
                                    {index > 0 && (
                                        <div className="hidden lg:flex lg:col-span-1 items-center justify-center text-outline">
                                            <Icon name="arrow_forward" size={24} />
                                        </div>
                                    )}
                                    <div className="lg:col-span-3 p-6 rounded-[10px] bg-surface-container-lowest border border-outline-variant shadow-[0_1px_3px_rgba(22,33,28,0.04)] space-y-3">
                                        <span className="inline-flex items-center px-2.5 py-1 rounded-[6px] bg-primary-fixed text-on-primary-fixed font-label-md text-label-md">
                                            {step.badge}
                                        </span>
                                        <h3 className="font-headline-sm text-headline-sm text-on-surface">
                                            {step.title}
                                        </h3>
                                        <p className="font-body-md text-body-md text-on-surface-variant leading-relaxed">
                                            {step.body}
                                        </p>
                                    </div>
                                </Fragment>
                            ))}
                        </div>
                    </div>
                </section>
                {/* 5. Mid-Page Promotional Callout Banner */}
                <section className="bg-background pb-16 lg:pb-24" id="bantuan-setup">
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="relative overflow-hidden rounded-[10px] bg-primary-container p-8 sm:p-10 lg:p-12 shadow-md">
                            {/* Subtle Botanical Sage Line Art */}
                            <svg
                                className="absolute right-0 top-0 h-full w-64 text-primary-fixed-dim/10 pointer-events-none"
                                fill="none"
                                stroke="currentColor"
                                strokeWidth={1.5}
                                viewBox="0 0 200 200"
                            >
                                <path d="M160 200 C160 120, 100 80, 40 20"></path>
                                <path d="M130 140 C150 110, 175 100, 195 75"></path>
                                <path d="M110 110 C85 100, 70 110, 55 130"></path>
                                <circle cx="195" cy="75" r="4"></circle>
                            </svg>
                            <div className="relative z-10 flex flex-col lg:flex-row lg:items-center justify-between gap-8">
                                <div className="max-w-2xl space-y-4">
                                    <span className="inline-flex items-center px-3 py-1 rounded-[6px] bg-primary-fixed text-on-primary-fixed font-label-md text-label-md">
                                        Promo Mitra UMKM Baru
                                    </span>
                                    <h2 className="font-headline-lg text-headline-lg text-on-primary">
                                        Uji Coba Gratis 14 Hari Penuh + Gratis Setup Menu (30 Menit)
                                    </h2>
                                    <p className="font-body-lg text-body-lg text-primary-fixed-dim">
                                        Tim kami siap membantu menginput daftar menu, stok bahan awal, dan takaran resep
                                        hingga toko Anda siap berjualan.
                                    </p>
                                </div>
                                <div className="shrink-0">
                                    <Link
                                        className="inline-flex items-center justify-center gap-2 px-6 py-3.5 rounded-[6px] bg-surface-container-lowest text-primary font-label-lg text-label-lg font-bold hover:bg-primary-fixed transition-colors duration-200 shadow-sm active:scale-95"
                                        href="/register"
                                    >
                                        <span>Klaim Trial Gratis Sekarang</span>
                                        <Icon name="arrow_forward" size={18} />
                                    </Link>
                                </div>
                            </div>
                        </div>
                    </div>
                </section>
                {/* 6. Pricing Tiers Section — "Pilih Paket Sesuai Skala Usaha" */}
                <section className="bg-background pb-16 lg:pb-24" id="harga-paket">
                    <div className="max-w-7xl mx-auto px-4 sm:px-8">
                        <div className="max-w-2xl mx-auto text-center space-y-3 mb-12">
                            <h2 className="font-headline-lg text-headline-lg text-on-surface">
                                Pilih Paket Sesuai Skala Usaha
                            </h2>
                            <p className="font-body-lg text-body-lg text-on-surface-variant">
                                Harga transparan tanpa biaya tersembunyi. Mulai uji coba gratis 14 hari kapan saja.
                            </p>
                        </div>
                        <div className="grid grid-cols-1 md:grid-cols-2 gap-8 max-w-5xl mx-auto items-stretch">
                            {/* Card 1: Paket Pro */}
                            <div className="p-8 rounded-[10px] bg-surface-container-lowest border border-outline-variant shadow-[0_1px_3px_rgba(22,33,28,0.04)] flex flex-col justify-between space-y-8">
                                <div className="space-y-6">
                                    <div>
                                        <h3 className="font-headline-md text-headline-md text-on-surface">Paket Pro</h3>
                                        <div className="mt-3 flex items-baseline gap-1.5">
                                            <span className="font-display-lg text-display-lg text-on-surface tabular-nums">
                                                Rp 30.000
                                            </span>
                                            <span className="font-body-md text-body-md text-on-surface-variant">
                                                / bulan
                                            </span>
                                        </div>
                                        <p className="mt-1 font-label-md text-label-md text-on-surface-variant tabular-nums">
                                            ± Rp 1.000 / hari • Operasional Internal
                                        </p>
                                    </div>
                                    <ul className="space-y-3.5 pt-4 border-t border-outline-variant">
                                        {proFeatures.map((feature) => (
                                            <li className="flex items-start gap-3" key={feature}>
                                                <Icon
                                                    name="check_circle"
                                                    size={20}
                                                    className="text-primary-container shrink-0"
                                                />
                                                <span className="font-body-md text-body-md text-on-surface">
                                                    {feature}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                                <Link
                                    className="w-full inline-flex items-center justify-center px-5 py-3 rounded-[6px] bg-surface-container-lowest border border-outline-variant text-on-surface font-label-lg text-label-lg hover:bg-surface-container-low transition-colors duration-200 active:scale-95"
                                    href="/register"
                                >
                                    Pilih Paket Pro
                                </Link>
                            </div>
                            {/* Card 2: Paket Premium */}
                            <div className="relative p-8 rounded-[10px] bg-surface-container-lowest border-2 border-primary-container shadow-[0_4px_12px_rgba(22,33,28,0.06)] flex flex-col justify-between space-y-8">
                                <div className="absolute -top-3.5 left-8">
                                    <span className="inline-flex items-center px-3 py-1 rounded-[6px] bg-secondary text-on-secondary font-label-sm text-label-sm shadow-sm">
                                        Paling Diminati • Otomatisasi Ojol
                                    </span>
                                </div>
                                <div className="space-y-6 pt-2">
                                    <div>
                                        <h3 className="font-headline-md text-headline-md text-on-surface">
                                            Paket Premium
                                        </h3>
                                        <div className="mt-3 flex items-baseline gap-1.5">
                                            <span className="font-display-lg text-display-lg text-primary tabular-nums">
                                                Rp 80.000
                                            </span>
                                            <span className="font-body-md text-body-md text-on-surface-variant">
                                                / bulan
                                            </span>
                                        </div>
                                        <p className="mt-1 font-label-md text-label-md text-on-surface-variant tabular-nums">
                                            ± Rp 2.600 / hari • Omnichannel &amp; Laba Riil
                                        </p>
                                    </div>
                                    <ul className="space-y-3.5 pt-4 border-t border-outline-variant">
                                        {premiumFeatures.map((feature, index) => (
                                            <li className="flex items-start gap-3" key={feature}>
                                                <Icon
                                                    name="check_circle"
                                                    size={20}
                                                    className="text-primary-container shrink-0"
                                                />
                                                <span
                                                    className={`font-body-md text-body-md text-on-surface ${
                                                        index === 0 ? 'font-medium' : ''
                                                    }`}
                                                >
                                                    {feature}
                                                </span>
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                                <Link
                                    className="w-full inline-flex items-center justify-center px-5 py-3 rounded-[6px] bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors duration-200 shadow-sm active:scale-95"
                                    href="/register"
                                >
                                    Coba Premium Gratis 14 Hari
                                </Link>
                            </div>
                        </div>
                    </div>
                </section>
            </main>
            {/* 7. Clean Minimalist Footer */}
            <footer className="bg-primary-container text-on-primary">
                <div className="max-w-7xl mx-auto px-4 sm:px-8 py-12">
                    <div className="grid grid-cols-1 md:grid-cols-12 gap-8 pb-10 border-b border-on-primary/15">
                        {/* Brand Column */}
                        <div className="md:col-span-5 space-y-3">
                            <div className="font-headline-md text-headline-md font-bold text-on-primary">
                                Larisa — Laba Riil Usaha
                            </div>
                            <p className="font-body-sm text-body-sm text-primary-fixed-dim max-w-sm leading-relaxed">
                                Platform kasir POS kuliner &amp; pelacakan laba bersih riil untuk UMKM Indonesia.
                                Dikembangkan di Bandar Lampung.
                            </p>
                        </div>
                        {/* Quick Navigation */}
                        <div className="md:col-span-4 space-y-3">
                            <p className="font-label-md text-label-md text-on-primary">Navigasi Cepat</p>
                            <ul className="space-y-2">
                                {footerLinks.map((link) => (
                                    <li key={link.label}>
                                        <a
                                            className="font-body-sm text-body-sm text-primary-fixed-dim hover:text-on-primary transition-colors"
                                            href={link.href}
                                        >
                                            {link.label}
                                        </a>
                                    </li>
                                ))}
                            </ul>
                        </div>
                        {/* WhatsApp Consultation */}
                        <div className="md:col-span-3 space-y-3">
                            <p className="font-label-md text-label-md text-on-primary">Konsultasi &amp; Bantuan</p>
                            <a
                                className="inline-flex items-center gap-2 px-4 py-2.5 rounded-[6px] bg-on-primary/10 border border-on-primary/20 text-on-primary font-label-md text-label-md hover:bg-on-primary/20 transition-colors"
                                href="https://wa.me/6281234567890"
                            >
                                <Icon name="chat" size={18} />
                                <span>Konsultasi via WhatsApp</span>
                            </a>
                        </div>
                    </div>
                    <div className="pt-6 flex flex-col sm:flex-row justify-between items-center gap-4">
                        <p className="font-body-sm text-body-sm text-primary-fixed-dim">
                            © 2025 Larisa (Laba Riil Usaha). Hak cipta dilindungi.
                        </p>
                        <div className="flex items-center gap-6">
                            <a
                                className="font-label-md text-label-md text-primary-fixed-dim hover:text-on-primary transition-colors"
                                href="#"
                            >
                                Kebijakan Privasi
                            </a>
                            <a
                                className="font-label-md text-label-md text-primary-fixed-dim hover:text-on-primary transition-colors"
                                href="#"
                            >
                                Syarat &amp; Ketentuan
                            </a>
                            <a
                                className="font-label-md text-label-md text-primary-fixed-dim hover:text-on-primary transition-colors"
                                href="#"
                            >
                                Kontak
                            </a>
                        </div>
                    </div>
                </div>
            </footer>
        </div>
    );
}

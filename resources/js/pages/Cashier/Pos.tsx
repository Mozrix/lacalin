import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';

import CashierSidebar from '@/components/pos/CashierSidebar';
import QrisPaymentDialog from '@/components/pos/QrisPaymentDialog';
import ReceiptDialog from '@/components/pos/ReceiptDialog';
import type { ShownReceipt } from '@/components/pos/ReceiptPaper';
import FlashToast from '@/app/components/FlashToast';
import type { PageProps, POSPaymentStatus, ProductStock, Receipt } from '@/shared/lib/types';
import { formatRupiah, toNumber } from '@/shared/lib/format';
import { productImage } from '@/shared/lib/productImage';

type Category = string;

type Product = {
    id: string;
    name: string;
    category: Category;
    image: string;
    price: number;
    stock: number | null;
};

type ServiceMode = 'dine-in' | 'takeaway';

type CartLine = {
    product: Product;
    qty: number;
};

// PaymentMode picks which counter button ran the sale: a manual settlement opens
// the receipt once it is paid, a QRIS settlement shows the QR dialog.
type PaymentMode = 'manual' | 'qris';

type Props = {
    products: ProductStock[];
    payment: POSPaymentStatus;
    qris_configured: boolean;
};

const CRITICAL_STOCK = 5;

const categories: { value: 'all' | 'Kopi' | 'Non-Kopi'; label: string }[] = [
    { value: 'all', label: 'Semua Menu' },
    { value: 'Kopi', label: 'Kopi' },
    { value: 'Non-Kopi', label: 'Non-Kopi' },
];

const categoryBadge: Record<string, string> = {
    Kopi: 'bg-primary-fixed/50 text-on-primary-fixed',
    'Non-Kopi': 'bg-secondary-fixed/50 text-on-secondary-fixed',
};

const serviceMeta: Record<ServiceMode, { label: string; channel: 'DINE_IN' | 'TAKEAWAY'; reference: string }> = {
    'dine-in': { label: 'Dine-in • Meja 04', channel: 'DINE_IN', reference: 'Meja 04' },
    takeaway: { label: 'Takeaway • Antrian A-12', channel: 'TAKEAWAY', reference: 'Antrian A-12' },
};

function toProduct(product: ProductStock): Product {
    return {
        id: product.id,
        name: product.name,
        category: product.category,
        image: productImage(product.image_url, product.name),
        price: toNumber(product.selling_price),
        stock: product.available_stock,
    };
}

function stockBadge(stock: number | null) {
    if (stock === null) {
        return { className: 'font-label-md text-label-md text-on-surface-variant tabular-nums', label: 'Tersedia' };
    }

    if (stock <= CRITICAL_STOCK) {
        return {
            className:
                'font-label-md text-label-md text-error bg-error-container/60 px-2 py-0.5 rounded-lg tabular-nums font-medium',
            label: `Stok Kritis: ${stock} porsi`,
        };
    }

    return {
        className: 'font-label-md text-label-md text-on-surface-variant tabular-nums',
        label: `Stok: ${stock} porsi`,
    };
}

function roleBadge(role: string): string {
    switch (role) {
        case 'SUPER_ADMIN':
            return 'SUPER ADMIN';
        case 'OWNER':
            return 'OWNER';
        default:
            return 'CASHIER';
    }
}

export default function Kasir({ products: productStock, payment, qris_configured: qrisConfigured }: Props) {
    const page = usePage<PageProps>();
    const account = page.props.auth ?? null;
    const products = useMemo(() => productStock.map(toProduct), [productStock]);
    const [query, setQuery] = useState('');
    const [category, setCategory] = useState<'all' | 'Kopi' | 'Non-Kopi'>('all');
    const [quantities, setQuantities] = useState<Record<string, number>>({});
    const [service, setService] = useState<ServiceMode>('dine-in');
    const [paying, setPaying] = useState<PaymentMode | null>(null);
    const [receipt, setReceipt] = useState<ShownReceipt | null>(null);
    const [error, setError] = useState<string | null>(null);
    const [processing, setProcessing] = useState(false);
    // "Lihat Struk" counts clicks so a closed receipt of a settled sale can be
    // handed over once more without reopening on every re-render.
    const [reopenReceipt, setReopenReceipt] = useState(0);
    const cashierName = account?.user.full_name ?? 'Kasir';
    const roleName = account?.user.role ?? 'CASHIER';
    const businessName = account?.tenant.business_name ?? 'Toko Anda';

    // Receipts already shown or dismissed. A receipt is opened at most once per
    // order, so closing it wins over a late flash carrying the same sale.
    const shownReceipts = useRef(new Set<string>());
    // The last receipt the cashier closed. A late or stale flash carrying that
    // sale must never pop the receipt open again, so a new order owns the screen
    // the moment the old one is dismissed.
    const dismissedReceiptId = useRef<string | null>(null);
    const receiptRef = useRef<ShownReceipt | null>(null);
    // The last receipt shown on this screen, so "Lihat Struk" can hand it over
    // once more without persisting the popup across a route change.
    const lastReceiptRef = useRef<ShownReceipt | null>(null);

    const showReceipt = useCallback((next: ShownReceipt) => {
        receiptRef.current = next;
        lastReceiptRef.current = next;
        setReceipt(next);
    }, []);

    // Leaving /cashier drops the popup state with the component, so a return
    // visit never inherits an open receipt.
    useEffect(() => {
        return () => {
            receiptRef.current = null;
            lastReceiptRef.current = null;
            shownReceipts.current.clear();
            dismissedReceiptId.current = null;
        };
    }, []);

    function buildReceipt(payload: Receipt, nameById: Map<string, string>): ShownReceipt {
        return {
            order: payload.order,
            lines: (payload.items ?? []).map((item) => ({
                name: nameById.get(item.product_id) ?? 'Produk',
                qty: item.quantity,
                unitPrice: toNumber(item.unit_price_snapshot),
            })),
        };
    }

    // The receipt of a finished sale arrives in the page's one-time flash, so
    // the POS shows it once without keeping it in history.
    useEffect(() => {
        const flash = page.flash?.receipt;

        if (flash === null || typeof flash !== 'object') {
            return;
        }

        const payload = flash as Receipt;

        if (shownReceipts.current.has(payload.order.id) || dismissedReceiptId.current === payload.order.id) {
            return;
        }

        shownReceipts.current.add(payload.order.id);

        const nameById = new Map(products.map((product) => [product.id, product.name]));

        showReceipt(buildReceipt(payload, nameById));
    }, [page.flash?.receipt, products, showReceipt]);

    // "Lihat Struk" hands the last receipt over once more without touching the
    // server, so the one-time flash stays one-time.
    useEffect(() => {
        if (reopenReceipt === 0) {
            return;
        }

        const last = lastReceiptRef.current;

        if (last !== null) {
            showReceipt(last);
        }
    }, [reopenReceipt, showReceipt]);

    const visibleProducts = useMemo(() => {
        const term = query.toLowerCase().trim();

        return products.filter((product) => {
            const matchesSearch = product.name.toLowerCase().includes(term);
            const matchesCategory = category === 'all' || product.category === category;

            return matchesSearch && matchesCategory;
        });
    }, [products, query, category]);

    const lines = useMemo<CartLine[]>(
        () =>
            products
                .filter((product) => (quantities[product.id] ?? 0) > 0)
                .map((product) => ({ product, qty: quantities[product.id] })),
        [products, quantities],
    );

    const subtotal = useMemo(() => lines.reduce((total, line) => total + line.product.price * line.qty, 0), [lines]);
    const isEmpty = lines.length === 0;
    // The cart the server prices: only product ids and quantities, never a total.
    const cartItems = useMemo(
        () => lines.map((line) => ({ product_id: line.product.id, quantity: line.qty })),
        [lines],
    );

    const addToCart = useCallback((id: string) => {
        setQuantities((current) => ({ ...current, [id]: (current[id] ?? 0) + 1 }));
    }, []);

    const removeFromCart = useCallback((id: string) => {
        setQuantities((current) => {
            const next = { ...current };
            const value = (next[id] ?? 0) - 1;

            if (value <= 0) {
                delete next[id];
            } else {
                next[id] = value;
            }

            return next;
        });
    }, []);

    // Closing the receipt ends the sale on screen: the drawer, the error, and the
    // processing flag reset so the cashier starts the next order at once, and the
    // cart empties exactly once per receipt. The payment intent itself stays
    // untouched in the database: a PAID sale is never cancelled or deleted here.
    const closeReceipt = useCallback(() => {
        const current = receiptRef.current;

        if (current === null) {
            return;
        }

        receiptRef.current = null;
        dismissedReceiptId.current = current.order.id;
        shownReceipts.current.add(current.order.id);
        setReceipt(null);
        setPaying(null);
        setProcessing(false);
        setError(null);
        setQuantities({});
    }, []);

    // "Lihat Struk" is the only way back: it retires the receipt from the shown
    // and dismissed sets so the local last receipt may be handed over again.
    const reopenLastReceipt = useCallback(() => {
        const orderID = lastReceiptRef.current?.order.id;

        if (orderID === undefined) {
            return;
        }

        dismissedReceiptId.current = null;
        shownReceipts.current.delete(orderID);
        setPaying(null);
        setReopenReceipt((count) => count + 1);
    }, []);

    // A QRIS dialog without a charge is a dead end: the cashier closes it and the
    // cart comes back untouched.
    const closeQris = useCallback(() => setPaying(null), []);

    // Manual settlement records the sale as a draft sold on cash terms and opens
    // its charge; the receipt waits for that charge to settle.
    function payManual() {
        if (isEmpty || processing) {
            return;
        }

        setProcessing(true);
        setPaying('manual');
        setError(null);

        router.post(
            '/cashier/orders',
            {
                channel: serviceMeta[service].channel,
                service_identifier: serviceMeta[service].reference,
                payment_method: 'CASH',
                items: cartItems,
            },
            {
                onSuccess: () => setProcessing(false),
                onError: (errors: Record<string, string>) => {
                    setProcessing(false);
                    setPaying(null);
                    setError(Object.values(errors)[0] ?? 'Pesanan tidak dapat disimpan.');
                },
            },
        );
    }

    // A shop with no sticker saved cannot take a QRIS charge, so the button stays
    // shut and the server would refuse the charge anyway.
    function payQris() {
        if (!qrisConfigured) {
            return;
        }

        setPaying('qris');
    }

    // The QRIS dialog charges the cart on the server, so the page no longer posts
    // the order itself: that would record the sale twice.
    const qrisReady = paying === 'qris' && qrisConfigured;

    return (
        <div className="flex h-screen overflow-hidden bg-surface text-on-surface font-body-md text-body-md antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            <CashierSidebar active="kasir" />
            <FlashToast />
            {/* Main Shell */}
            <div className="flex flex-1 min-w-0 flex-col h-screen">
                {/* Top Header */}
                <header className="flex justify-between items-center w-full px-6 py-3 bg-surface-container-lowest border-b border-outline-variant shadow-sm z-30">
                    <div className="flex items-center gap-4">
                        <h1 className="font-headline-md text-headline-md font-bold text-on-surface tracking-tight">
                            Larisa
                        </h1>
                        <span className="h-4 w-px bg-outline-variant"></span>
                        <span className="font-label-md text-label-md text-on-surface-variant bg-surface-container-low px-2 py-1 rounded-lg border border-outline-variant">
                            Role: {roleBadge(roleName)}
                        </span>
                    </div>
                    {/* Cashier Profile Pill & Lock Button */}
                    <div className="flex items-center gap-2">
                        <div className="flex items-center gap-2 bg-surface-container-low border border-outline-variant rounded-xl px-4 py-1.5">
                            <span className="w-2 h-2 rounded-full bg-primary-container"></span>
                            <span className="font-label-lg text-label-lg text-on-surface font-medium">
                                Kasir: {cashierName} • Shift Aktif
                            </span>
                        </div>
                        <Link
                            className="w-9 h-9 flex items-center justify-center rounded-lg bg-surface-container-lowest border border-outline-variant text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-all duration-150 active:scale-95"
                            href="/cashier/lock"
                            title="Kunci Layar Kasir"
                        >
                            <span className="material-symbols-outlined text-[20px]">lock</span>
                        </Link>
                    </div>
                </header>
                {/* Background Split Workspace */}
                <main className="flex-1 flex overflow-hidden bg-surface-container-low">
                    {/* Left Product Catalog */}
                    <section className="w-[65%] flex flex-col p-6 overflow-y-auto border-r border-outline-variant">
                        {/* Search & Category Row */}
                        <div className="flex flex-col gap-4 mb-6">
                            <div className="relative">
                                <span className="material-symbols-outlined absolute left-3 top-1/2 -translate-y-1/2 text-on-surface-variant text-[20px] pointer-events-none">
                                    search
                                </span>
                                <input
                                    className="w-full h-10 pl-10 pr-4 bg-surface-container-lowest border border-outline-variant rounded-lg font-body-md text-body-md text-on-surface placeholder:text-on-surface-variant focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                                    placeholder="Cari menu kopi, non-kopi, atau kode item..."
                                    type="text"
                                    value={query}
                                    onChange={(event) => setQuery(event.target.value)}
                                />
                            </div>
                            <div className="flex items-center justify-between">
                                <div className="flex items-center gap-2" role="tablist">
                                    {categories.map((option) => {
                                        const isActive = option.value === category;

                                        return (
                                            <button
                                                aria-selected={isActive}
                                                className={`px-4 py-2 rounded-lg font-label-lg text-label-lg transition-all duration-150 ${
                                                    isActive
                                                        ? 'bg-primary-container text-on-primary font-medium'
                                                        : 'bg-surface-container-lowest border border-outline-variant text-on-surface-variant hover:bg-surface-container hover:text-on-surface'
                                                }`}
                                                key={option.value}
                                                role="tab"
                                                type="button"
                                                onClick={() => setCategory(option.value)}
                                            >
                                                {option.label}
                                            </button>
                                        );
                                    })}
                                </div>
                                <span className="font-label-md text-label-md text-on-surface-variant">
                                    {visibleProducts.length} Menu Tersedia
                                </span>
                            </div>
                        </div>
                        {/* Product Grid */}
                        <div className="grid grid-cols-3 gap-5">
                            {visibleProducts.map((product) => {
                                const badge = stockBadge(product.stock);

                                return (
                                    <button
                                        className="text-left bg-surface-container-lowest border border-outline-variant rounded-xl p-4 flex flex-col justify-between gap-4 shadow-sm hover:border-primary-fixed-dim transition-all duration-150 cursor-pointer active:scale-[0.99]"
                                        key={product.id}
                                        type="button"
                                        onClick={() => addToCart(product.id)}
                                    >
                                        <div>
                                            <div className="flex items-start justify-between gap-1">
                                                <h3 className="font-title-md text-title-md text-on-surface">
                                                    {product.name}
                                                </h3>
                                                <span
                                                    className={`font-label-sm text-label-sm px-2 py-0.5 rounded-lg shrink-0 ${
                                                        categoryBadge[product.category] ??
                                                        'bg-surface-container-high text-on-surface-variant'
                                                    }`}
                                                >
                                                    {product.category}
                                                </span>
                                            </div>
                                            <img
                                                alt={product.name}
                                                className="w-full h-24 object-cover rounded-lg mt-2 border border-outline-variant"
                                                loading="lazy"
                                                src={product.image}
                                            />
                                            <p className="font-headline-sm text-headline-sm text-primary-container mt-2 tabular-nums">
                                                {formatRupiah(product.price)}
                                            </p>
                                        </div>
                                        <div className="pt-2 border-t border-surface-container flex items-center justify-between">
                                            <span className={badge.className}>{badge.label}</span>
                                            <span className="w-7 h-7 rounded-lg bg-surface-container-low flex items-center justify-center text-primary-container">
                                                <span className="material-symbols-outlined text-[18px]">add</span>
                                            </span>
                                        </div>
                                    </button>
                                );
                            })}
                            {visibleProducts.length === 0 && (
                                <p className="col-span-3 py-10 text-center font-body-sm text-body-sm text-on-surface-variant">
                                    Belum ada produk. Tambahkan produk di menu Produk &amp; HPP.
                                </p>
                            )}
                        </div>
                    </section>
                    {/* Right Cart Panel */}
                    <aside className="w-[35%] bg-surface-container-lowest flex flex-col justify-between p-6">
                        <div className="flex flex-col gap-4 min-h-0">
                            {/* Service Selector */}
                            <div className="grid grid-cols-2 gap-2 p-1 bg-surface-container-low rounded-xl border border-outline-variant">
                                {(Object.keys(serviceMeta) as ServiceMode[]).map((mode) => {
                                    const isActive = mode === service;

                                    return (
                                        <button
                                            className={`py-2 px-2 rounded-lg font-label-md text-label-md transition-all duration-150 ${
                                                isActive
                                                    ? 'bg-surface-container-lowest text-primary-container font-semibold shadow-sm border border-outline-variant/60'
                                                    : 'text-on-surface-variant hover:text-on-surface'
                                            }`}
                                            key={mode}
                                            type="button"
                                            onClick={() => setService(mode)}
                                        >
                                            {serviceMeta[mode].label}
                                        </button>
                                    );
                                })}
                            </div>
                            <div className="flex items-center justify-between pt-1">
                                <h2 className="font-headline-sm text-headline-sm text-on-surface">Pesanan Aktif</h2>
                                <span className="font-label-md text-label-md text-secondary bg-secondary-fixed/40 px-2 py-0.5 rounded-lg">
                                    {serviceMeta[service].reference}
                                </span>
                            </div>
                            {/* Itemized Cart Rows */}
                            <div className="divide-y divide-surface-container border-t border-b border-surface-container overflow-y-auto">
                                {isEmpty ? (
                                    <div className="py-10 flex flex-col items-center justify-center text-center gap-2">
                                        <span className="material-symbols-outlined text-[32px] text-on-surface-variant">
                                            shopping_cart
                                        </span>
                                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                                            Belum ada item. Pilih menu di katalog untuk memulai pesanan.
                                        </p>
                                    </div>
                                ) : (
                                    lines.map((line) => (
                                        <div
                                            className="py-4 flex items-center justify-between gap-3"
                                            key={line.product.id}
                                        >
                                            <div className="min-w-0">
                                                <p className="font-title-md text-title-md text-on-surface truncate">
                                                    {line.product.name}
                                                </p>
                                                <p className="font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                                    {line.qty}x @ {formatRupiah(line.product.price)}
                                                </p>
                                            </div>
                                            <div className="flex items-center gap-3 shrink-0">
                                                <div className="flex items-center gap-1">
                                                    <button
                                                        aria-label={`Kurangi ${line.product.name}`}
                                                        className="w-6 h-6 rounded-lg bg-surface-container-low flex items-center justify-center text-on-surface-variant hover:bg-error-container hover:text-on-error-container transition-colors"
                                                        type="button"
                                                        onClick={() => removeFromCart(line.product.id)}
                                                    >
                                                        <span className="material-symbols-outlined text-[16px]">
                                                            remove
                                                        </span>
                                                    </button>
                                                    <span className="w-6 text-center font-title-md text-title-md text-on-surface tabular-nums">
                                                        {line.qty}
                                                    </span>
                                                    <button
                                                        aria-label={`Tambah ${line.product.name}`}
                                                        className="w-6 h-6 rounded-lg bg-surface-container-low flex items-center justify-center text-primary-container hover:bg-primary-fixed/40 transition-colors"
                                                        type="button"
                                                        onClick={() => addToCart(line.product.id)}
                                                    >
                                                        <span className="material-symbols-outlined text-[16px]">
                                                            add
                                                        </span>
                                                    </button>
                                                </div>
                                                <p className="font-title-md text-title-md text-on-surface tabular-nums w-20 text-right">
                                                    {formatRupiah(line.product.price * line.qty)}
                                                </p>
                                            </div>
                                        </div>
                                    ))
                                )}
                            </div>
                        </div>
                        {/* Bottom Summary & Payment Buttons */}
                        <div className="flex flex-col gap-4 pt-4">
                            <div className="bg-primary-fixed/40 border border-primary-fixed-dim rounded-xl p-4 flex flex-col gap-1">
                                <div className="flex justify-between font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                    <span>Subtotal</span>
                                    <span>{formatRupiah(subtotal)}</span>
                                </div>
                                <div className="flex justify-between font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                    <span>PB1 &amp; Potongan dihitung otomatis saat bayar</span>
                                </div>
                                <div className="pt-2 mt-1 border-t border-primary-fixed-dim/60 flex justify-between items-center">
                                    <span className="font-title-md text-title-md text-on-primary-fixed">
                                        Estimasi Bayar:
                                    </span>
                                    <span className="font-headline-md text-headline-md text-primary-container font-bold tabular-nums">
                                        {formatRupiah(subtotal)}
                                    </span>
                                </div>
                            </div>
                            {error && (
                                <div
                                    className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                    role="alert"
                                >
                                    {error}
                                </div>
                            )}
                            {/* Two settled side by side: a manual payment opens the receipt
                                once it is taken, a QRIS payment opens the QR dialog. */}
                            <div className="flex flex-row gap-3">
                                <button
                                    className="flex-1 py-3 px-4 rounded-lg bg-primary-container text-on-primary font-label-lg text-label-lg font-semibold hover:bg-primary transition-all duration-150 active:scale-[0.99] flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-primary-container"
                                    disabled={isEmpty || processing}
                                    type="button"
                                    onClick={() => payManual()}
                                >
                                    <span className="material-symbols-outlined text-[20px]">print</span>
                                    Cetak Struk
                                </button>
                                <button
                                    className="flex-1 py-3 px-4 rounded-lg bg-secondary text-on-secondary font-label-lg text-label-lg font-semibold hover:bg-secondary/90 transition-all duration-150 active:scale-[0.99] flex items-center justify-center gap-2 disabled:opacity-50 disabled:cursor-not-allowed disabled:hover:bg-secondary"
                                    disabled={isEmpty || processing || !qrisConfigured}
                                    title={qrisConfigured ? undefined : 'QRIS belum diatur di Pengaturan'}
                                    type="button"
                                    onClick={() => payQris()}
                                >
                                    <span className="material-symbols-outlined text-[20px]">qr_code_2</span>
                                    Bayar QRIS
                                </button>
                            </div>
                            {!qrisConfigured && (
                                <p className="font-body-sm text-body-sm text-on-surface-variant">
                                    QRIS belum diatur di Pengaturan. Pembayaran tunai tetap bisa dicatat lewat Cetak
                                    Struk.
                                </p>
                            )}
                        </div>
                    </aside>
                </main>
            </div>
            {/* The QRIS dialog charges the cart itself; the page only hosts it. */}
            {qrisReady && (
                <QrisPaymentDialog
                    cart={cartItems}
                    channel={serviceMeta[service].channel}
                    initial={payment}
                    onClose={closeQris}
                    onReceiptClosed={reopenLastReceipt}
                    reopenSignal={reopenReceipt}
                    serviceIdentifier={serviceMeta[service].reference}
                    total={subtotal}
                />
            )}
            {/* The receipt only opens once the payment settled. */}
            {receipt && (
                <ReceiptDialog
                    businessName={businessName}
                    cashierName={cashierName}
                    onClose={closeReceipt}
                    receipt={receipt}
                    reference={serviceMeta[service].reference}
                />
            )}
        </div>
    );
}

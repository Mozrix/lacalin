import { useCallback, useEffect, useRef, useState } from 'react';
import { router, usePage } from '@inertiajs/react';

import type { PageProps, POSPaymentStatus, PaymentIntent } from '@/shared/lib/types';
import { formatRupiah, toNumber } from '@/shared/lib/format';
import { qrisImage } from '@/shared/lib/qris';

type Props = {
    initial: POSPaymentStatus;
    total: number;
    // cart is the product ids and quantities behind the total; it is what the
    // server prices, so the charge never trusts a client-side amount.
    cart: { product_id: string; quantity: number }[];
    channel: string;
    serviceIdentifier: string;
    // reopenSignal counts the cashier's clicks on "Lihat Struk", so the last
    // receipt of a settled charge can be shown again after it was closed.
    reopenSignal: number;
    onReceiptClosed: () => void;
    onClose: () => void;
};

const pollInterval = 5000;

// isUnexpired reports whether a charge can still be paid: only a PENDING charge
// inside its payment window may resume, so a settled or expired charge never
// blocks or shadows the next order.
function isUnexpired(intent: PaymentIntent | null): boolean {
    return intent !== null && intent.status === 'PENDING' && new Date(intent.expires_at).getTime() > Date.now();
}

// isStaleStatus keeps a late response from an older order from overwriting the
// charge the cashier is showing now.
function isStaleStatus(
    current: POSPaymentStatus,
    incoming: POSPaymentStatus,
    dismissedReceiptId: string | null,
): boolean {
    if (incoming.intent === null && incoming.receipt !== null && incoming.receipt.order.id === dismissedReceiptId) {
        return true;
    }
    if (current.intent !== null && incoming.intent !== null && current.intent.id !== incoming.intent.id) {
        return incoming.intent.created_at < current.intent.created_at;
    }

    return false;
}

// QrisPaymentDialog drives the QRIS payment at the counter: it opens a dynamic
// charge for the cart total, renders the payload as a QR, and polls its status so
// a matched notification flips it to PAID without the cashier reloading. It sits
// on a blurred backdrop so the counter behind it stays hidden from the buyer.
export default function QrisPaymentDialog({
    initial,
    total,
    cart,
    channel,
    serviceIdentifier,
    reopenSignal,
    onReceiptClosed,
    onClose,
}: Props) {
    const [status, setStatus] = useState<POSPaymentStatus>(initial);
    const [qr, setQr] = useState<string | null>(null);
    const [staticQr, setStaticQr] = useState<string | null>(null);
    const [showStatic, setShowStatic] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [busy, setBusy] = useState(false);

    const intent = status.intent;
    const pending = isUnexpired(intent);
    // The receipt the cashier already dismissed when this dialog opened. A late
    // server snapshot carrying that same sale must not hide the new charge.
    const dismissedReceiptId = useRef<string | null>(initial.receipt?.order.id ?? null);

    useEffect(() => {
        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                onClose();
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [onClose]);

    const payload = intent?.dynamic_qris_string ?? null;

    useEffect(() => {
        if (payload === null) {
            setQr(null);

            return;
        }

        let cancelled = false;
        void qrisImage(payload).then((image) => {
            if (!cancelled) {
                setQr(image);
            }
        });

        return () => {
            cancelled = true;
        };
    }, [payload]);

    const staticPayload = status.static_qris_string ?? null;

    useEffect(() => {
        if (staticPayload === null) {
            setStaticQr(null);

            return;
        }

        let cancelled = false;
        void qrisImage(staticPayload).then((image) => {
            if (!cancelled) {
                setStaticQr(image);
            }
        });

        return () => {
            cancelled = true;
        };
    }, [staticPayload]);

    const inFlight = useRef(false);
    const alive = useRef(true);

    useEffect(() => {
        alive.current = true;

        return () => {
            alive.current = false;
            inFlight.current = false;
        };
    }, []);

    // The charge lives on the page, never in this component: every mutation is
    // an Inertia visit whose redirect re-sends the page's payment prop, and the
    // panel reads the charge from there so the latest server state always wins.
    const page = usePage<PageProps & { payment?: POSPaymentStatus | null }>();
    const pageStatus = page.props.payment;

    useEffect(() => {
        const incoming = pageStatus ?? initial;

        if (incoming === null || incoming === undefined) {
            return;
        }

        setStatus((current) => (isStaleStatus(current, incoming, dismissedReceiptId.current) ? current : incoming));
    }, [pageStatus, initial]);

    const refresh = useCallback(() => {
        inFlight.current = true;
        router.reload({
            only: ['payment'],
            onFinish: () => {
                inFlight.current = false;
            },
        });
    }, []);

    // Poll only while a charge is waiting, so an idle terminal stays quiet. The
    // interval drops the moment the charge is PAID or cancelled: the effect
    // cleanup clears the timer and `pending` is false, so a late response can
    // never flip a closed sale back open.
    useEffect(() => {
        if (!pending) {
            return;
        }

        let cancelled = false;
        const reload = () => {
            if (!cancelled) {
                refresh();
            }
        };
        const timer = window.setInterval(reload, pollInterval);

        return () => {
            cancelled = true;
            window.clearInterval(timer);
        };
    }, [pending, refresh]);

    const openCharge = useCallback(() => {
        if (inFlight.current || cart.length === 0 || total <= 0) {
            return;
        }

        inFlight.current = true;
        setBusy(true);
        setError(null);

        router.post(
            '/cashier/payments/qris',
            { channel, service_identifier: serviceIdentifier, items: cart },
            {
                preserveScroll: true,
                onSuccess: () => {
                    if (alive.current) {
                        setShowStatic(false);
                    }
                },
                onError: (errors: Record<string, string>) => {
                    if (alive.current) {
                        setError(
                            Object.values(errors)[0] ?? 'Gagal membuat tagihan QRIS. Periksa keranjang lalu coba lagi.',
                        );
                    }
                },
                onFinish: () => {
                    inFlight.current = false;
                    if (alive.current) {
                        setBusy(false);
                    }
                },
            },
        );
    }, [cart, channel, serviceIdentifier, total]);

    // A "Bayar QRIS" click starts the new charge at once: when no live pending
    // charge from an earlier order can be resumed, open one on mount instead of
    // making the cashier click again.
    const autoOpened = useRef(false);

    useEffect(() => {
        if (autoOpened.current || !status.configured || total <= 0 || cart.length === 0) {
            return;
        }

        autoOpened.current = true;

        if (pending) {
            return;
        }

        openCharge();
    }, [cart.length, openCharge, pending, status.configured, total]);

    const confirmManual = useCallback(() => {
        if (inFlight.current || intent === null) {
            return;
        }

        inFlight.current = true;
        setBusy(true);
        setError(null);

        router.post(
            `/cashier/payments/${intent.id}/confirm`,
            {},
            {
                preserveScroll: true,
                onError: (errors: Record<string, string>) => {
                    if (alive.current) {
                        setError(Object.values(errors)[0] ?? 'Gagal mengonfirmasi pembayaran.');
                    }
                },
                onFinish: () => {
                    inFlight.current = false;
                    if (alive.current) {
                        setBusy(false);
                    }
                },
            },
        );
    }, [intent]);

    const cancelCharge = useCallback(() => {
        if (inFlight.current || intent === null) {
            return;
        }

        inFlight.current = true;
        setBusy(true);
        setError(null);

        router.post(
            `/cashier/payments/${intent.id}/cancel`,
            {},
            {
                preserveScroll: true,
                onError: (errors: Record<string, string>) => {
                    if (alive.current) {
                        setError(Object.values(errors)[0] ?? 'Gagal membatalkan tagihan QRIS.');
                    }
                },
                onFinish: () => {
                    inFlight.current = false;
                    if (alive.current) {
                        setBusy(false);
                    }
                },
            },
        );
    }, [intent]);

    // The static sticker is a fallback the cashier opts into, never the default:
    // it only shows once a charge exists and the cashier asked for it.
    const activeQr = showStatic ? staticQr : qr;
    const showingStatic = showStatic && staticQr !== null;
    const paid = intent !== null && intent.status === 'PAID';
    // Once the charge is settled, the QR is spent: the panel offers the receipt
    // instead of a payload that can no longer be paid.
    const showQr = activeQr !== null && !paid;
    // A charge carrying a verification code is broken down so the buyer sees
    // why the figure differs from the cart total: the marker is not a price.
    const hasUniqueCode = intent !== null && intent.unique_code > 0;

    const lastReopen = useRef(reopenSignal);

    useEffect(() => {
        if (reopenSignal === lastReopen.current) {
            return;
        }

        lastReopen.current = reopenSignal;

        if (paid) {
            onReceiptClosed();
        }
    }, [reopenSignal, paid, onReceiptClosed]);

    return (
        <div
            aria-modal="true"
            className="fixed inset-0 z-[70] flex items-center justify-center bg-on-surface/40 backdrop-blur-md p-4"
            role="dialog"
            onClick={onClose}
        >
            <div
                className="w-[400px] max-h-[90vh] overflow-y-auto bg-surface-container-lowest rounded-xl border border-outline-variant shadow-2xl flex flex-col"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="px-6 py-4 border-b border-outline-variant flex items-center justify-between">
                    <div className="flex items-center gap-2">
                        <h2 className="font-title-md text-title-md text-on-surface">Pembayaran QRIS</h2>
                        {status.auto_verify && (
                            <span className="font-label-sm text-label-sm px-2 py-0.5 rounded-lg bg-secondary-fixed/40 text-secondary">
                                Auto-verify
                            </span>
                        )}
                    </div>
                    <button
                        aria-label="Tutup pembayaran QRIS"
                        className="text-on-surface-variant hover:text-on-surface rounded-lg p-1 transition-colors"
                        type="button"
                        onClick={onClose}
                    >
                        <span className="material-symbols-outlined text-[20px]">close</span>
                    </button>
                </div>

                <div className="px-6 py-4 flex flex-col gap-3">
                    <p className="font-label-sm text-label-sm text-on-surface-variant text-center">
                        Total tagihan{' '}
                        <span className="font-label-lg text-label-lg text-on-surface tabular-nums">
                            {formatRupiah(total)}
                        </span>
                    </p>

                    {status.order !== null && pending && (
                        <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                            Draft {status.order.order_number} •{' '}
                            {status.order.service_identifier ?? status.order.channel}
                        </p>
                    )}

                    {error !== null && (
                        <div
                            className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                            role="alert"
                        >
                            {error}
                        </div>
                    )}

                    {!status.configured && (
                        <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                            Toko belum mengunggah QRIS statis. Pemilik dapat menambahkannya di halaman Pengaturan.
                        </p>
                    )}

                    {showQr && activeQr !== null && (
                        <div className="flex flex-col items-center gap-2">
                            <img
                                alt={showingStatic ? 'QRIS statis toko' : 'QRIS tagihan'}
                                className="w-52 h-52 rounded-lg bg-white p-2"
                                src={activeQr}
                            />
                            {intent !== null && !showingStatic && hasUniqueCode && (
                                <dl className="w-full flex flex-col gap-1 rounded-lg bg-surface-container px-3 py-2 font-body-sm text-body-sm">
                                    <div className="flex items-center justify-between gap-2">
                                        <dt className="text-on-surface-variant">Subtotal</dt>
                                        <dd className="text-on-surface tabular-nums">
                                            {formatRupiah(toNumber(intent.base_amount))}
                                        </dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-2">
                                        <dt className="text-on-surface-variant">Kode Unik Verifikasi</dt>
                                        <dd className="text-on-surface tabular-nums">+{intent.unique_code}</dd>
                                    </div>
                                    <div className="flex items-center justify-between gap-2 border-t border-outline-variant pt-1">
                                        <dt className="font-label-md text-label-md text-on-surface">
                                            Total Bayar QRIS
                                        </dt>
                                        <dd className="font-label-lg text-label-lg text-on-surface tabular-nums">
                                            {formatRupiah(toNumber(intent.final_amount))}
                                        </dd>
                                    </div>
                                </dl>
                            )}
                            {intent !== null && !showingStatic && !hasUniqueCode && (
                                <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                                    Bayar persis{' '}
                                    <span className="font-label-lg text-label-lg text-on-surface tabular-nums">
                                        {formatRupiah(toNumber(intent.final_amount))}
                                    </span>
                                </p>
                            )}
                            {showingStatic && (
                                <p className="font-body-sm text-body-sm text-on-surface-variant text-center">
                                    Pindai QRIS statis, lalu masukkan nominal manual di aplikasi pembayaran.
                                </p>
                            )}
                        </div>
                    )}

                    {paid && status.receipt !== null && (
                        <div className="flex flex-col gap-2">
                            <p className="font-label-lg text-label-lg text-secondary text-center">
                                Pembayaran diterima.
                            </p>
                            <button
                                className="w-full px-3 py-2 rounded-lg bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors duration-150 active:scale-[0.98]"
                                type="button"
                                onClick={onReceiptClosed}
                            >
                                Lihat Struk
                            </button>
                        </div>
                    )}

                    <div className="flex flex-col gap-2">
                        <button
                            className="w-full px-3 py-2 rounded-lg bg-primary-container text-on-primary font-label-lg text-label-lg hover:bg-primary transition-colors duration-150 active:scale-[0.98] disabled:opacity-60"
                            disabled={busy || !status.configured || total <= 0}
                            type="button"
                            onClick={openCharge}
                        >
                            {busy ? 'Menyiapkan QR...' : pending ? 'Buat QR Baru' : 'Tampilkan QR Dinamis'}
                        </button>

                        {pending && (
                            <button
                                className="w-full px-3 py-2 rounded-lg border border-secondary text-secondary bg-surface-container-lowest hover:bg-secondary-fixed/30 font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98] disabled:opacity-60"
                                disabled={busy}
                                type="button"
                                onClick={confirmManual}
                            >
                                Konfirmasi Manual (Sudah Bayar)
                            </button>
                        )}

                        {pending && (
                            <button
                                className="w-full px-3 py-2 rounded-lg border border-outline-variant text-on-surface-variant font-label-md text-label-md hover:bg-surface-container transition-colors duration-150 active:scale-[0.98] disabled:opacity-60"
                                disabled={busy}
                                type="button"
                                onClick={cancelCharge}
                            >
                                Batalkan Tagihan
                            </button>
                        )}

                        {pending && staticQr !== null && (
                            <button
                                className="w-full px-3 py-2 rounded-lg border border-outline-variant text-on-surface-variant font-label-md text-label-md hover:bg-surface-container transition-colors duration-150 active:scale-[0.98]"
                                type="button"
                                onClick={() => setShowStatic((value) => !value)}
                            >
                                {showStatic ? 'Kembali ke QR Dinamis' : 'Pakai QRIS Statis'}
                            </button>
                        )}
                    </div>
                </div>
            </div>
        </div>
    );
}

import { useCallback, useEffect, useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';

import type { PageProps } from '@/shared/lib/types';
import PinKeypad from '@/shared/components/PinKeypad';

const PIN_LENGTH = 6;

const dotSlots = Array.from({ length: PIN_LENGTH }, (_, index) => index);

export default function KasirLock() {
    const [pin, setPin] = useState('');
    const [shake, setShake] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [checking, setChecking] = useState(false);
    const account = usePage<PageProps>().props.auth ?? null;
    const businessName = account?.tenant.business_name ?? 'Toko Anda';
    const cashierName = account?.user.full_name ?? 'Kasir';

    const addDigit = useCallback((digit: string) => {
        setPin((current) => (current.length < PIN_LENGTH ? current + digit : current));
    }, []);

    const removeDigit = useCallback(() => {
        setPin((current) => current.slice(0, -1));
    }, []);

    const refusePin = useCallback((message: string) => {
        setShake(true);
        setError(message);
        setPin('');
        window.setTimeout(() => setShake(false), 400);
    }, []);

    const submitPin = useCallback(() => {
        if (pin.length < PIN_LENGTH) {
            refusePin('PIN harus 6 digit.');

            return;
        }
        if (checking) {
            return;
        }

        setChecking(true);
        setError(null);

        router.post(
            '/cashier/unlock',
            { pin },
            {
                preserveScroll: true,
                onFinish: () => setChecking(false),
                onError: (errors: Record<string, string>) => {
                    refusePin(errors.pin ?? 'PIN kasir salah.');
                },
            },
        );
    }, [checking, pin, refusePin]);

    useEffect(() => {
        function handleKeydown(event: KeyboardEvent) {
            if (event.key >= '0' && event.key <= '9') {
                addDigit(event.key);
            } else if (event.key === 'Backspace') {
                removeDigit();
            } else if (event.key === 'Enter') {
                submitPin();
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [addDigit, removeDigit, submitPin]);

    return (
        <div className="bg-surface-container-low text-on-surface min-h-screen flex items-center justify-center p-4 relative overflow-hidden antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            {/* Subtle Botanical Sage Geometric Accents */}
            <div className="pointer-events-none fixed inset-0 overflow-hidden z-0">
                <div className="absolute -top-32 -right-32 w-96 h-96 rounded-full bg-primary-fixed/30 blur-3xl"></div>
                <div className="absolute -bottom-40 -left-40 w-[28rem] h-[28rem] rounded-full bg-primary-fixed-dim/20 blur-3xl"></div>
                <div className="absolute top-12 left-12 w-24 h-24 border border-outline-variant/40 rounded-xl rotate-12 hidden md:block"></div>
                <div className="absolute bottom-16 right-16 w-32 h-32 border border-outline-variant/30 rounded-full hidden md:block"></div>
            </div>
            {/* Centered Elevated Card */}
            <main className="relative z-10 w-full max-w-[400px] bg-surface-container-lowest border border-outline-variant/70 rounded-xl shadow-[0_4px_20px_rgba(24,28,27,0.05)] p-6 sm:p-8 flex flex-col items-center">
                {/* Top Store Branding */}
                <div className="flex flex-col items-center text-center mb-4">
                    <div className="flex items-center gap-2 mb-1">
                        <div className="w-8 h-8 rounded-lg bg-primary-container flex items-center justify-center text-on-primary shadow-sm">
                            <span className="material-symbols-outlined text-[18px]">eco</span>
                        </div>
                        <span className="font-headline-md text-headline-md font-bold tracking-tight text-on-surface">
                            Larisa
                        </span>
                    </div>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">{businessName}</p>
                </div>
                {/* Active Shift Pill */}
                <div className="w-full flex justify-center mb-4">
                    <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-primary-fixed/50 border border-primary-fixed-dim/50 text-on-primary-fixed-variant">
                        <span className="w-2 h-2 rounded-full bg-primary-container animate-pulse"></span>
                        <span className="font-label-md text-label-md">Terminal Terkunci • {cashierName}</span>
                    </div>
                </div>
                {/* Instruction Text */}
                <p className="font-body-sm text-body-sm text-on-surface-variant text-center max-w-[290px] mb-6">
                    Masukkan 6 Digit PIN Kasir untuk membuka layar transaksi atau ganti shift.
                </p>
                {/* 6 PIN Indicator Dots */}
                <div
                    aria-label="Indikator 6 Digit PIN"
                    className={`flex items-center justify-center gap-3.5 mb-6 ${shake ? 'animate-shake' : ''}`}
                >
                    {dotSlots.map((slot) => (
                        <span
                            className={`w-3.5 h-3.5 rounded-full border-2 transition-all duration-150 ${
                                slot < pin.length
                                    ? 'bg-primary-container border-primary-container'
                                    : 'bg-transparent border-outline-variant'
                            }`}
                            key={slot}
                        ></span>
                    ))}
                </div>
                {/* 3x4 Tactile Numeric Keypad Grid */}
                <div className="w-full mb-6">
                    <PinKeypad disabled={checking} onBackspace={removeDigit} onDigit={addDigit} onSubmit={submitPin} />
                </div>
                {error !== null && (
                    <p className="font-body-sm text-body-sm text-error text-center mb-4" role="alert">
                        {error}
                    </p>
                )}
                {/* Bottom Subtle Link */}
                <Link
                    className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary-container transition-colors duration-150 underline-offset-4 hover:underline"
                    href="/login"
                >
                    Ganti Akun Kasir / Login Pemilik
                </Link>
            </main>
        </div>
    );
}

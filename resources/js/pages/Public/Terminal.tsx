import { useCallback, useEffect, useState } from 'react';
import { Link, router } from '@inertiajs/react';

import PinKeypad from '@/shared/components/PinKeypad';
import CashierPicker from '@/components/pos/CashierPicker';
import TerminalErrorState from '@/components/pos/TerminalErrorState';
import { clearTerminalToken, consumeTokenFromURL, fetchTerminalInfo, readTerminalToken } from '@/shared/lib/terminal';
import type { TerminalCashier } from '@/shared/lib/types';

const PIN_LENGTH = 6;
const dotSlots = Array.from({ length: PIN_LENGTH }, (_, index) => index);

type Phase = 'loading' | 'ready' | 'error';

export default function PosTerminal() {
    const [phase, setPhase] = useState<Phase>('loading');
    const [token, setToken] = useState<string | null>(null);
    const [businessName, setBusinessName] = useState('');
    const [cashiers, setCashiers] = useState<TerminalCashier[]>([]);
    const [selectedId, setSelectedId] = useState<string | null>(null);
    const [pin, setPin] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [shake, setShake] = useState(false);

    const selectedCashier = cashiers.find((cashier) => cashier.id === selectedId) ?? null;

    const load = useCallback(async (value: string) => {
        setPhase('loading');
        setError(null);

        const result = await fetchTerminalInfo(value);

        if (!result.ok) {
            if (result.status === 401 || result.status === 404) {
                clearTerminalToken();
            }

            setPhase('error');
            setError(result.message);

            return;
        }

        setBusinessName(result.data.business_name);
        setCashiers(result.data.cashiers);
        setPhase('ready');
    }, []);

    useEffect(() => {
        const fromUrl = consumeTokenFromURL();
        const stored = fromUrl ?? readTerminalToken();

        if (stored === null) {
            setPhase('error');
            setError('Terminal belum terhubung. Minta pemilik usaha membuat token terminal.');

            return;
        }

        setToken(stored);
        void load(stored);
    }, [load]);

    const addDigit = useCallback((digit: string) => {
        setPin((current) => (current.length < PIN_LENGTH ? current + digit : current));
    }, []);

    const removeDigit = useCallback(() => {
        setPin((current) => current.slice(0, -1));
    }, []);

    const rejectPin = useCallback((message: string) => {
        setPin('');
        setShake(true);
        window.setTimeout(() => setShake(false), 400);
        setError(message);
    }, []);

    const submitPin = useCallback(() => {
        if (token === null || selectedId === null || submitting) {
            return;
        }

        if (!/^\d{6}$/.test(pin)) {
            rejectPin('PIN wajib 6 digit angka.');

            return;
        }

        setSubmitting(true);
        setError(null);

        router.post(
            '/pos/terminal/shift',
            { terminal_token: token, cashier_id: selectedId, pin },
            {
                onError: (errors) =>
                    rejectPin(
                        errors.pin ??
                            errors.cashier_id ??
                            errors.terminal_token ??
                            'PIN kasir salah atau terminal tidak dikenali.',
                    ),
                onFinish: () => setSubmitting(false),
            },
        );
    }, [pin, rejectPin, selectedId, submitting, token]);

    useEffect(() => {
        if (phase !== 'ready' || selectedCashier === null) {
            return;
        }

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
    }, [addDigit, phase, removeDigit, selectedCashier, submitPin]);

    function selectCashier(cashierId: string) {
        setSelectedId(cashierId);
        setPin('');
        setError(null);
    }

    function changeTerminal() {
        clearTerminalToken();
        window.location.assign('/pos/terminal');
    }

    return (
        <div className="bg-surface-container-low text-on-surface min-h-screen flex items-center justify-center p-4 relative overflow-hidden antialiased selection:bg-primary-fixed selection:text-on-primary-fixed">
            <div className="pointer-events-none fixed inset-0 overflow-hidden z-0">
                <div className="absolute -top-32 -right-32 w-96 h-96 rounded-full bg-primary-fixed/30 blur-3xl"></div>
                <div className="absolute -bottom-40 -left-40 w-[28rem] h-[28rem] rounded-full bg-primary-fixed-dim/20 blur-3xl"></div>
                <div className="absolute top-12 left-12 w-24 h-24 border border-outline-variant/40 rounded-xl rotate-12 hidden md:block"></div>
                <div className="absolute bottom-16 right-16 w-32 h-32 border border-outline-variant/30 rounded-full hidden md:block"></div>
            </div>
            <main className="relative z-10 w-full max-w-[440px] bg-surface-container-lowest border border-outline-variant/70 rounded-xl shadow-[0_4px_20px_rgba(24,28,27,0.05)] p-6 sm:p-8 flex flex-col items-center">
                <div className="flex flex-col items-center text-center mb-4">
                    <div className="flex items-center gap-2 mb-1">
                        <div className="w-8 h-8 rounded-lg bg-primary-container flex items-center justify-center text-on-primary shadow-sm">
                            <span className="material-symbols-outlined text-[18px]">eco</span>
                        </div>
                        <span className="font-headline-md text-headline-md font-bold tracking-tight text-on-surface">
                            Larisa
                        </span>
                    </div>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        {businessName === '' ? 'Terminal Kasir' : businessName}
                    </p>
                </div>
                <div className="w-full flex justify-center mb-4">
                    <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-primary-fixed/50 border border-primary-fixed-dim/50 text-on-primary-fixed-variant">
                        <span className="w-2 h-2 rounded-full bg-primary-container animate-pulse"></span>
                        <span className="font-label-md text-label-md">
                            {selectedCashier === null
                                ? 'Terminal POS • Keamanan 2 Lapis'
                                : `Shift • ${selectedCashier.full_name}`}
                        </span>
                    </div>
                </div>
                {phase === 'loading' && (
                    <div className="py-10 flex flex-col items-center gap-3">
                        <span className="material-symbols-outlined text-[28px] text-primary-container animate-spin">
                            progress_activity
                        </span>
                        <p className="font-body-sm text-body-sm text-on-surface-variant">Memuat data terminal...</p>
                    </div>
                )}
                {phase === 'error' && (
                    <TerminalErrorState
                        message={error ?? 'Terminal tidak dapat dimuat.'}
                        onRetry={token === null ? undefined : () => void load(token)}
                    />
                )}
                {phase === 'ready' && selectedCashier === null && (
                    <div className="w-full flex flex-col gap-4">
                        <p className="font-body-sm text-body-sm text-on-surface-variant text-center max-w-[320px] mx-auto">
                            Pilih akun kasir Anda, lalu masukkan PIN 6 digit untuk membuka layar transaksi.
                        </p>
                        <CashierPicker cashiers={cashiers} selectedId={selectedId} onSelect={selectCashier} />
                    </div>
                )}
                {phase === 'ready' && selectedCashier !== null && (
                    <div className="w-full flex flex-col items-center">
                        <div className="w-full flex items-center justify-between gap-2 px-3 py-2 mb-4 rounded-lg bg-primary-fixed/40 border border-primary-fixed-dim/50">
                            <div className="min-w-0">
                                <p className="font-label-sm text-label-sm text-on-primary-fixed-variant uppercase">
                                    Kasir dipilih
                                </p>
                                <p className="font-body-sm text-body-sm font-semibold text-on-surface truncate">
                                    {selectedCashier.full_name}
                                    {selectedCashier.cashier_code === null ? '' : ` • ${selectedCashier.cashier_code}`}
                                </p>
                            </div>
                            <button
                                className="px-2.5 py-1 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low font-label-md text-label-md text-on-surface transition-colors"
                                type="button"
                                onClick={() => {
                                    setSelectedId(null);
                                    setPin('');
                                    setError(null);
                                }}
                            >
                                Ganti
                            </button>
                        </div>
                        <p className="font-body-sm text-body-sm text-on-surface-variant text-center max-w-[290px] mb-5">
                            Masukkan 6 Digit PIN Kasir untuk memulai shift.
                        </p>
                        <div
                            aria-label="Indikator 6 Digit PIN"
                            className={`flex items-center justify-center gap-3.5 mb-5 ${shake ? 'animate-shake' : ''}`}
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
                        <div className="w-full mb-4">
                            <PinKeypad
                                disabled={submitting}
                                onBackspace={removeDigit}
                                onDigit={addDigit}
                                onSubmit={() => submitPin()}
                            />
                        </div>
                        {submitting && (
                            <p className="font-body-sm text-body-sm text-on-surface-variant">Memverifikasi PIN...</p>
                        )}
                        {error !== null && (
                            <p
                                className="mt-2 rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container"
                                role="alert"
                            >
                                {error}
                            </p>
                        )}
                    </div>
                )}
                <div className="mt-6 flex items-center gap-3">
                    <button
                        className="font-label-md text-label-md text-on-surface-variant hover:text-primary-container transition-colors"
                        type="button"
                        onClick={changeTerminal}
                    >
                        Ganti Terminal
                    </button>
                    <span className="text-outline-variant">•</span>
                    <Link
                        className="font-label-md text-label-md text-on-surface-variant hover:text-primary-container transition-colors"
                        href="/login"
                    >
                        Login Pemilik
                    </Link>
                </div>
            </main>
        </div>
    );
}

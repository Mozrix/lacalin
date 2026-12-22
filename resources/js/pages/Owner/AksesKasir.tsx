import { useCallback, useEffect, useState } from 'react';
import { Link, router } from '@inertiajs/react';

import CashierFormDialog from '../../components/cashiers/CashierFormDialog';
import type { CashierFormInput } from '../../components/cashiers/CashierFormDialog';
import CashierTable from '../../components/cashiers/CashierTable';
import ResetPinDialog from '../../components/cashiers/ResetPinDialog';
import TerminalTokenCard from '../../components/cashiers/TerminalTokenCard';
import ConfirmDialog from '../../components/ui/ConfirmDialog';
import OwnerLayout from '../../layouts/OwnerLayout';
import { apiDelete, apiGet, apiPost, apiPut, clearSession, currentSession, isAuthenticated } from '../../lib/api';
import type { Cashier, TerminalToken } from '../../lib/api';
import { readTerminalToken, storeTerminalToken, terminalUrlFor } from '../../lib/terminal';

type DialogState =
    | { kind: 'closed' }
    | { kind: 'create' }
    | { kind: 'edit'; cashier: Cashier }
    | { kind: 'reset-pin'; cashier: Cashier }
    | { kind: 'delete'; cashier: Cashier };

function sortedByName(cashiers: Cashier[]): Cashier[] {
    return [...cashiers].sort((left, right) => left.full_name.localeCompare(right.full_name));
}

function replaceCashier(cashiers: Cashier[], updated: Cashier): Cashier[] {
    return sortedByName(cashiers.map((cashier) => (cashier.id === updated.id ? updated : cashier)));
}

function storedTerminal(): TerminalToken | null {
    const token = readTerminalToken();

    return token === null ? null : { terminal_token: token, terminal_url: terminalUrlFor(token) };
}

export default function KasirManagement() {
    const [cashiers, setCashiers] = useState<Cashier[]>([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState<string | null>(null);
    const [toast, setToast] = useState<string | null>(null);
    const [dialog, setDialog] = useState<DialogState>({ kind: 'closed' });
    const [dialogError, setDialogError] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);
    const [busyId, setBusyId] = useState<string | null>(null);
    const [terminal] = useState<TerminalToken | null>(() => storedTerminal());
    const [copied, setCopied] = useState(false);
    const [rotating, setRotating] = useState(false);
    const [rotateOpen, setRotateOpen] = useState(false);

    const businessName = currentSession()?.tenant.business_name ?? 'Toko Anda';

    const loadCashiers = useCallback(async () => {
        setLoading(true);
        const result = await apiGet<{ cashiers: Cashier[] }>('/api/v1/cashiers');
        setLoading(false);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setCashiers(sortedByName(result.data.cashiers));
        setError(null);
    }, []);

    useEffect(() => {
        if (!isAuthenticated()) {
            router.visit('/login');

            return;
        }

        void loadCashiers();
    }, [loadCashiers]);

    useEffect(() => {
        if (toast === null) {
            return;
        }

        const timer = window.setTimeout(() => setToast(null), 3500);

        return () => window.clearTimeout(timer);
    }, [toast]);

    useEffect(() => {
        if (!copied) {
            return;
        }

        const timer = window.setTimeout(() => setCopied(false), 2000);

        return () => window.clearTimeout(timer);
    }, [copied]);

    function openDialog(next: DialogState) {
        setDialogError(null);
        setDialog(next);
    }

    async function handleSave(input: CashierFormInput) {
        const editing = dialog.kind === 'edit' ? dialog.cashier : null;

        setSaving(true);
        setDialogError(null);

        const result = editing
            ? await apiPut<Cashier>(`/api/v1/cashiers/${editing.id}`, input)
            : await apiPost<Cashier>('/api/v1/cashiers', input);

        setSaving(false);

        if (!result.ok) {
            setDialogError(result.message);

            return;
        }

        setCashiers((current) =>
            editing === null ? sortedByName([...current, result.data]) : replaceCashier(current, result.data),
        );
        setDialog({ kind: 'closed' });
        setToast(editing === null ? `Akun kasir ${result.data.full_name} dibuat.` : 'Akun kasir diperbarui.');
    }

    async function handleResetPin(pin: string) {
        if (dialog.kind !== 'reset-pin') {
            return;
        }

        const cashier = dialog.cashier;

        setSaving(true);
        setDialogError(null);

        const result = await apiPut<Cashier>(`/api/v1/cashiers/${cashier.id}`, { pin });

        setSaving(false);

        if (!result.ok) {
            setDialogError(result.message);

            return;
        }

        setCashiers((current) => replaceCashier(current, result.data));
        setDialog({ kind: 'closed' });
        setToast(`PIN ${cashier.full_name} berhasil direset.`);
    }

    async function handleDelete() {
        if (dialog.kind !== 'delete') {
            return;
        }

        const cashier = dialog.cashier;

        setSaving(true);
        setDialogError(null);

        const result = await apiDelete<{ id: string; deactivated: boolean }>(`/api/v1/cashiers/${cashier.id}`);

        setSaving(false);

        if (!result.ok) {
            setDialogError(result.message);

            return;
        }

        if (result.data.deactivated) {
            setCashiers((current) =>
                current.map((row) => (row.id === cashier.id ? { ...row, is_active: false } : row)),
            );
            setToast(`${cashier.full_name} dinonaktifkan. Riwayat transaksinya tetap tersimpan.`);
        } else {
            setCashiers((current) => current.filter((row) => row.id !== cashier.id));
            setToast(`Akun kasir ${cashier.full_name} dihapus.`);
        }

        setDialog({ kind: 'closed' });
    }

    async function handleToggleActive(cashier: Cashier) {
        setBusyId(cashier.id);

        const result = await apiPut<Cashier>(`/api/v1/cashiers/${cashier.id}`, { is_active: !cashier.is_active });

        setBusyId(null);

        if (!result.ok) {
            setError(result.message);

            return;
        }

        setCashiers((current) => replaceCashier(current, result.data));
        setToast(result.data.is_active ? `${cashier.full_name} diaktifkan.` : `${cashier.full_name} dinonaktifkan.`);
    }

    async function handleRotateToken() {
        setRotating(true);
        setDialogError(null);

        const result = await apiPost<TerminalToken>('/api/v1/cashiers/terminal-token/rotate', {});

        setRotating(false);

        if (!result.ok) {
            setDialogError(result.message);

            return;
        }

        storeTerminalToken(result.data.terminal_token);
        clearSession();
        window.location.assign('/pos/terminal');
    }

    async function handleCopy() {
        if (terminal === null) {
            return;
        }

        if (navigator.clipboard === undefined) {
            setError('Browser tidak mendukung penyalinan otomatis. Salin URL secara manual.');

            return;
        }

        try {
            await navigator.clipboard.writeText(terminal.terminal_url);
            setCopied(true);
        } catch {
            setError('Tidak dapat menyalin link. Salin URL secara manual.');
        }
    }

    function closeDialog() {
        setDialog({ kind: 'closed' });
        setDialogError(null);
    }

    return (
        <OwnerLayout active="kasir-akses" section="Pengaturan Toko" title="Manajemen Kasir & Akses POS">
            <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">
                        Manajemen Kasir &amp; Akses POS
                    </h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        {businessName} • Kelola akun kasir shift dan token otorisasi perangkat kasir toko Anda.
                    </p>
                </div>
                <div className="flex flex-wrap items-center gap-3">
                    <Link
                        className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg border border-secondary text-secondary bg-surface-container-lowest hover:bg-secondary-fixed/30 font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                        href="/pos/terminal"
                    >
                        <span className="material-symbols-outlined text-[18px]">point_of_sale</span>
                        <span>Buka Terminal Kasir</span>
                    </Link>
                    <button
                        className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                        type="button"
                        onClick={() => openDialog({ kind: 'create' })}
                    >
                        <span className="material-symbols-outlined text-[18px]">person_add</span>
                        <span>+ Tambah Akun Kasir</span>
                    </button>
                </div>
            </div>
            {error !== null && (
                <div
                    className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    <span>{error}</span>
                    <button
                        className="self-start sm:self-center px-3 py-1 rounded-lg border border-error/40 hover:bg-error/10 font-label-md text-label-md transition-colors"
                        type="button"
                        onClick={() => void loadCashiers()}
                    >
                        Muat Ulang
                    </button>
                </div>
            )}
            <TerminalTokenCard
                copied={copied}
                rotating={rotating}
                terminalUrl={terminal?.terminal_url ?? null}
                updatedAt={null}
                onCopy={() => void handleCopy()}
                onRotate={() => {
                    setDialogError(null);
                    setRotateOpen(true);
                }}
            />
            <CashierTable
                busyId={busyId}
                cashiers={cashiers}
                loading={loading}
                onDelete={(cashier) => openDialog({ kind: 'delete', cashier })}
                onEdit={(cashier) => openDialog({ kind: 'edit', cashier })}
                onResetPin={(cashier) => openDialog({ kind: 'reset-pin', cashier })}
                onToggleActive={(cashier) => void handleToggleActive(cashier)}
            />
            {(dialog.kind === 'create' || dialog.kind === 'edit') && (
                <CashierFormDialog
                    cashier={dialog.kind === 'edit' ? dialog.cashier : null}
                    error={dialogError}
                    saving={saving}
                    onClose={closeDialog}
                    onSubmit={(input) => void handleSave(input)}
                />
            )}
            {dialog.kind === 'reset-pin' && (
                <ResetPinDialog
                    cashier={dialog.cashier}
                    error={dialogError}
                    saving={saving}
                    onClose={closeDialog}
                    onSubmit={(pin) => void handleResetPin(pin)}
                />
            )}
            {dialog.kind === 'delete' && (
                <ConfirmDialog
                    busy={saving}
                    confirmLabel="Hapus Kasir"
                    danger
                    description={`Hapus akun ${dialog.cashier.full_name}?`}
                    error={dialogError}
                    icon="delete"
                    title="Hapus Akun Kasir"
                    onClose={closeDialog}
                    onConfirm={() => void handleDelete()}
                >
                    <p>
                        Kasir yang sudah pernah mencatat transaksi akan dinonaktifkan, bukan dihapus, agar riwayat audit
                        tetap utuh.
                    </p>
                </ConfirmDialog>
            )}
            {rotateOpen && (
                <ConfirmDialog
                    busy={rotating}
                    confirmLabel="Regenerate Token"
                    description="Token lama langsung tidak berlaku setelah rotasi."
                    error={dialogError}
                    icon="refresh"
                    title="Regenerate Token Terminal"
                    onClose={() => {
                        setRotateOpen(false);
                        setDialogError(null);
                    }}
                    onConfirm={() => void handleRotateToken()}
                >
                    <p>
                        Token lama langsung tidak berlaku. Sesi Owner di perangkat ini akan keluar, lalu Anda diarahkan
                        ke terminal kasir untuk memilih kasir dan memasukkan PIN.
                    </p>
                </ConfirmDialog>
            )}
            {toast !== null && (
                <div className="fixed bottom-6 right-6 z-50 flex items-center gap-2.5 px-4 py-3 rounded-xl bg-primary-container text-on-primary shadow-lg font-body-sm text-body-sm">
                    <span className="material-symbols-outlined text-[18px] text-primary-fixed">check_circle</span>
                    <span>{toast}</span>
                </div>
            )}
        </OwnerLayout>
    );
}

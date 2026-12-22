import { useEffect, useState } from 'react';
import { Link, router, usePage } from '@inertiajs/react';

import CashierFormDialog from '@/components/cashiers/CashierFormDialog';
import type { CashierFormInput } from '@/components/cashiers/CashierFormDialog';
import CashierTable from '@/components/cashiers/CashierTable';
import ResetPinDialog from '@/components/cashiers/ResetPinDialog';
import TerminalTokenCard from '@/components/cashiers/TerminalTokenCard';
import ConfirmDialog from '@/shared/components/ui/ConfirmDialog';
import OwnerLayout from '@/app/layouts/OwnerLayout';
import type { Cashier, PageProps, TerminalToken } from '@/shared/lib/types';
import { copyText } from '@/shared/lib/terminal';

type DialogState =
    | { kind: 'closed' }
    | { kind: 'create' }
    | { kind: 'edit'; cashier: Cashier }
    | { kind: 'reset-pin'; cashier: Cashier }
    | { kind: 'delete'; cashier: Cashier };

type Props = {
    cashiers: Cashier[];
};

function storedTerminal(value: unknown): TerminalToken | null {
    if (value === null || typeof value !== 'object') {
        return null;
    }

    const token = value as Partial<TerminalToken>;

    if (typeof token.terminal_url !== 'string') {
        return null;
    }

    return {
        terminal_token: typeof token.terminal_token === 'string' ? token.terminal_token : '',
        terminal_url: token.terminal_url,
    };
}

export default function KasirManagement({ cashiers }: Props) {
    const page = usePage<PageProps>();
    const [dialog, setDialog] = useState<DialogState>({ kind: 'closed' });
    const [dialogError, setDialogError] = useState<string | null>(null);
    const [saving, setSaving] = useState(false);
    const [busyId, setBusyId] = useState<string | null>(null);
    const [terminal, setTerminal] = useState<TerminalToken | null>(null);
    const [copied, setCopied] = useState(false);
    const [rotating, setRotating] = useState(false);
    const [rotateOpen, setRotateOpen] = useState(false);

    const businessName = page.props.auth?.tenant.business_name ?? 'Toko Anda';

    // The rotated token is shown once, so it arrives in the redirect's flash and
    // never in the page props.
    useEffect(() => {
        const token = storedTerminal(page.flash?.terminal_token);

        if (token !== null) {
            setTerminal(token);
        }
    }, [page.flash?.terminal_token]);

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

    function handleSave(input: CashierFormInput) {
        const editing = dialog.kind === 'edit' ? dialog.cashier : null;

        setSaving(true);
        setDialogError(null);

        const options = {
            preserveScroll: true,
            onSuccess: () => {
                setSaving(false);
                setDialog({ kind: 'closed' });
            },
            onError: (errors: Record<string, string>) => {
                setSaving(false);
                setDialogError(errors.cashier_code ?? errors.full_name ?? errors.pin ?? 'Data kasir tidak valid.');
            },
        };

        if (editing === null) {
            router.post('/pengaturan/kasir', input, options);

            return;
        }

        router.put(`/pengaturan/kasir/${editing.id}`, input, options);
    }

    async function handleResetPin(pin: string) {
        if (dialog.kind !== 'reset-pin') {
            return;
        }

        const cashier = dialog.cashier;
        setSaving(true);
        setDialogError(null);

        router.put(
            `/pengaturan/kasir/${cashier.id}`,
            { pin },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setSaving(false);
                    setDialog({ kind: 'closed' });
                },
                onError: (errors: Record<string, string>) => {
                    setSaving(false);
                    setDialogError(errors.pin ?? 'PIN tidak dapat disimpan.');
                },
            },
        );
    }

    function handleDelete() {
        if (dialog.kind !== 'delete') {
            return;
        }

        const cashier = dialog.cashier;
        setSaving(true);
        setDialogError(null);

        router.delete(`/pengaturan/kasir/${cashier.id}`, {
            preserveScroll: true,
            onSuccess: () => {
                setSaving(false);
                setDialog({ kind: 'closed' });
            },
            onError: () => {
                setSaving(false);
                setDialogError('Akun kasir tidak dapat dihapus.');
            },
        });
    }

    function handleToggleActive(cashier: Cashier) {
        setBusyId(cashier.id);

        router.put(
            `/pengaturan/kasir/${cashier.id}`,
            { is_active: !cashier.is_active },
            {
                preserveScroll: true,
                onFinish: () => setBusyId(null),
            },
        );
    }

    function handleRotateToken() {
        setRotating(true);

        router.post(
            '/pengaturan/kasir/terminal-token',
            {},
            {
                preserveScroll: true,
                onFinish: () => setRotating(false),
            },
        );
    }

    async function handleCopy() {
        if (terminal === null) {
            return;
        }

        const copiedOk = await copyText(terminal.terminal_url);

        if (copiedOk) {
            setDialogError(null);
            setCopied(true);
            return;
        }

        setDialogError('Tidak dapat menyalin link. Salin URL secara manual.');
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
            {dialogError !== null && (
                <div
                    className="flex flex-col sm:flex-row sm:items-center justify-between gap-2 rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    <span>{dialogError}</span>
                    <button
                        className="self-start sm:self-center px-3 py-1 rounded-lg border border-error/40 hover:bg-error/10 font-label-md text-label-md transition-colors"
                        type="button"
                        onClick={() => setDialogError(null)}
                    >
                        Tutup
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
                loading={false}
                onDelete={(cashier) => openDialog({ kind: 'delete', cashier })}
                onEdit={(cashier) => openDialog({ kind: 'edit', cashier })}
                onResetPin={(cashier) => openDialog({ kind: 'reset-pin', cashier })}
                onToggleActive={(cashier) => handleToggleActive(cashier)}
            />
            {(dialog.kind === 'create' || dialog.kind === 'edit') && (
                <CashierFormDialog
                    cashier={dialog.kind === 'edit' ? dialog.cashier : null}
                    error={dialogError}
                    saving={saving}
                    onClose={closeDialog}
                    onSubmit={(input) => handleSave(input)}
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
                    onConfirm={() => handleDelete()}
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
                    onConfirm={() => handleRotateToken()}
                >
                    <p>
                        Token lama langsung tidak berlaku. Salin tautan baru ke perangkat kasir, lalu buka halaman
                        terminal di perangkat itu untuk memilih kasir dan memasukkan PIN.
                    </p>
                </ConfirmDialog>
            )}
        </OwnerLayout>
    );
}

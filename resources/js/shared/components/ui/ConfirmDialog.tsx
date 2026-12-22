import type { ReactNode } from 'react';

import Dialog from './Dialog';

type ConfirmDialogProps = {
    title: string;
    description?: string;
    icon?: string;
    children?: ReactNode;
    confirmLabel: string;
    danger?: boolean;
    busy?: boolean;
    error?: string | null;
    onConfirm: () => void;
    onClose: () => void;
};

export default function ConfirmDialog({
    title,
    description,
    icon,
    children,
    confirmLabel,
    danger = false,
    busy = false,
    error = null,
    onConfirm,
    onClose,
}: ConfirmDialogProps) {
    const confirmClass = danger
        ? 'bg-error text-on-error hover:bg-error/90'
        : 'bg-primary-container text-on-primary hover:bg-primary';

    return (
        <Dialog description={description} icon={icon} title={title} onClose={onClose}>
            {children !== undefined && (
                <div className="font-body-md text-body-md text-on-surface-variant">{children}</div>
            )}
            {error !== null && (
                <p className="mt-3 rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container">
                    {error}
                </p>
            )}
            <div className="mt-6 flex items-center justify-end gap-2">
                <button
                    className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors disabled:opacity-70"
                    disabled={busy}
                    type="button"
                    onClick={onClose}
                >
                    Batal
                </button>
                <button
                    className={`px-4 py-2 rounded-lg font-label-lg text-label-lg transition-colors disabled:opacity-70 ${confirmClass}`}
                    disabled={busy}
                    type="button"
                    onClick={onConfirm}
                >
                    {busy ? 'Memproses...' : confirmLabel}
                </button>
            </div>
        </Dialog>
    );
}

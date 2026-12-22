import { useState } from 'react';
import type { FormEvent } from 'react';

import type { Cashier } from '@/shared/lib/types';
import Dialog from '@/shared/components/ui/Dialog';
import PinField from '@/shared/components/PinField';

type ResetPinDialogProps = {
    cashier: Cashier;
    saving: boolean;
    error: string | null;
    onSubmit: (pin: string) => void;
    onClose: () => void;
};

export default function ResetPinDialog({ cashier, saving, error, onSubmit, onClose }: ResetPinDialogProps) {
    const [pin, setPin] = useState('');
    const [formError, setFormError] = useState<string | null>(null);

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (!/^\d{6}$/.test(pin)) {
            setFormError('PIN wajib 6 digit angka.');

            return;
        }

        setFormError(null);
        onSubmit(pin);
    }

    return (
        <Dialog
            description={`Tetapkan PIN baru untuk ${cashier.full_name} (${cashier.cashier_code ?? 'tanpa kode'}).`}
            icon="lock_reset"
            title={cashier.pin_status === 'LOCKED' ? 'Buka Kunci & Reset PIN' : 'Reset PIN Kasir'}
            onClose={onClose}
        >
            <form className="space-y-4" onSubmit={handleSubmit}>
                <PinField autoFocus describedBy="reset-pin-hint" disabled={saving} value={pin} onChange={setPin} />
                <p className="font-label-md text-label-md text-on-surface-variant" id="reset-pin-hint">
                    PIN baru langsung aktif dan penghitung salah PIN direset ke nol.
                </p>
                {formError !== null && (
                    <p className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container">
                        {formError}
                    </p>
                )}
                {error !== null && (
                    <p className="rounded-lg border border-error/40 bg-error-container px-3 py-2 font-body-sm text-body-sm text-on-error-container">
                        {error}
                    </p>
                )}
                <div className="flex items-center justify-end gap-2 pt-2">
                    <button
                        className="px-4 py-2 rounded-lg border border-outline-variant bg-surface-container-lowest hover:bg-surface-container-low text-on-surface font-label-lg text-label-lg transition-colors disabled:opacity-70"
                        disabled={saving}
                        type="button"
                        onClick={onClose}
                    >
                        Batal
                    </button>
                    <button
                        className="px-4 py-2 rounded-lg bg-secondary text-on-secondary hover:bg-on-secondary-container font-label-lg text-label-lg transition-colors disabled:opacity-70"
                        disabled={saving}
                        type="submit"
                    >
                        {saving ? 'Menyimpan...' : 'Simpan PIN Baru'}
                    </button>
                </div>
            </form>
        </Dialog>
    );
}

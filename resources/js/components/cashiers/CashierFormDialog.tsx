import { useState } from 'react';
import type { FormEvent } from 'react';

import type { Cashier } from '@/shared/lib/types';
import Dialog from '@/shared/components/ui/Dialog';
import PinField from '@/shared/components/PinField';

export type CashierFormInput = {
    full_name: string;
    cashier_code: string;
    pin: string;
};

type CashierFormDialogProps = {
    cashier: Cashier | null;
    saving: boolean;
    error: string | null;
    onSubmit: (input: CashierFormInput) => void;
    onClose: () => void;
};

const codePattern = /^[A-Za-z0-9_-]{1,16}$/;
const pinPattern = /^\d{6}$/;

function validate(input: CashierFormInput, editing: boolean): string | null {
    if (input.full_name.trim() === '') {
        return 'Nama lengkap wajib diisi.';
    }
    if (!codePattern.test(input.cashier_code.trim())) {
        return 'Kode kasir 1–16 karakter: huruf, angka, garis bawah, atau tanda hubung.';
    }
    if ((!editing || input.pin !== '') && !pinPattern.test(input.pin)) {
        return 'PIN wajib 6 digit angka.';
    }

    return null;
}

export default function CashierFormDialog({ cashier, saving, error, onSubmit, onClose }: CashierFormDialogProps) {
    const editing = cashier !== null;
    const [fullName, setFullName] = useState(cashier?.full_name ?? '');
    const [cashierCode, setCashierCode] = useState(cashier?.cashier_code ?? '');
    const [pin, setPin] = useState('');
    const [formError, setFormError] = useState<string | null>(null);

    function handleSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        const input: CashierFormInput = {
            full_name: fullName.trim(),
            cashier_code: cashierCode.trim(),
            pin,
        };
        const problem = validate(input, editing);

        if (problem !== null) {
            setFormError(problem);

            return;
        }

        setFormError(null);
        onSubmit(input);
    }

    return (
        <Dialog
            description={
                editing ? 'Perbarui profil kasir atau ganti PIN-nya.' : 'Buat akun kasir baru dengan PIN 6 digit.'
            }
            icon={editing ? 'edit' : 'person_add'}
            title={editing ? 'Edit Akun Kasir' : 'Tambah Akun Kasir'}
            onClose={onClose}
        >
            <form className="space-y-4" onSubmit={handleSubmit}>
                <div>
                    <label className="block font-label-lg text-label-lg text-on-surface mb-1.5" htmlFor="cashier-name">
                        Nama Lengkap
                    </label>
                    <input
                        className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                        id="cashier-name"
                        maxLength={120}
                        type="text"
                        value={fullName}
                        onChange={(event) => setFullName(event.target.value)}
                    />
                </div>
                <div>
                    <label className="block font-label-lg text-label-lg text-on-surface mb-1.5" htmlFor="cashier-code">
                        Kode Kasir
                    </label>
                    <input
                        className="w-full h-10 px-3 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface tabular-nums focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15"
                        id="cashier-code"
                        maxLength={16}
                        placeholder="K01"
                        type="text"
                        value={cashierCode}
                        onChange={(event) => setCashierCode(event.target.value)}
                    />
                </div>
                <div>
                    <span className="block font-label-lg text-label-lg text-on-surface mb-1.5">
                        {editing ? 'PIN Baru (opsional)' : 'PIN Kasir'}
                    </span>
                    <PinField
                        autoFocus={!editing}
                        describedBy="cashier-pin-hint"
                        disabled={saving}
                        value={pin}
                        onChange={setPin}
                    />
                    <p className="font-label-md text-label-md text-on-surface-variant mt-1.5" id="cashier-pin-hint">
                        {editing
                            ? 'Kosongkan jika PIN tidak diubah. Mengisi PIN baru juga membuka kunci kasir.'
                            : 'Enam digit angka. Kasir memakai PIN ini di layar terminal.'}
                    </p>
                </div>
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
                        className="px-4 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors disabled:opacity-70"
                        disabled={saving}
                        type="submit"
                    >
                        {saving ? 'Menyimpan...' : editing ? 'Simpan Perubahan' : 'Tambah Kasir'}
                    </button>
                </div>
            </form>
        </Dialog>
    );
}

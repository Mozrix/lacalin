import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { router, usePage } from '@inertiajs/react';

import OwnerLayout from '@/app/layouts/OwnerLayout';
import type { DevicePairing, PageProps, PairingToken, Tenant } from '@/shared/lib/types';

type Props = {
    tenant: Tenant;
    pairings: DevicePairing[];
};

export default function PengaturanPremium({ pairings }: Props) {
    const page = usePage<PageProps>();
    const plan = page.props.auth?.plan ?? null;
    const [deviceName, setDeviceName] = useState('');
    const [generating, setGenerating] = useState(false);
    const [error, setError] = useState<string | null>(null);
    const [issued, setIssued] = useState<PairingToken | null>(null);
    const [busyId, setBusyId] = useState<string | null>(null);

    const active = pairings.filter((pairing) => !pairing.is_revoked);

    // The ingest token is shown once, so it arrives in the redirect's flash and
    // never in the page props.
    useEffect(() => {
        const flash = page.flash?.pairing_token;

        if (flash === null || typeof flash !== 'object') {
            return;
        }

        const token = flash as PairingToken;
        setIssued({
            device_name: typeof token.device_name === 'string' ? token.device_name : '',
            token: typeof token.token === 'string' ? token.token : '',
        });
    }, [page.flash?.pairing_token]);

    function generate(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();

        if (deviceName.trim() === '') {
            setError('Nama perangkat wajib diisi.');

            return;
        }

        setGenerating(true);
        setError(null);

        router.post(
            '/pengaturan/perangkat',
            { device_name: deviceName },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setGenerating(false);
                    setDeviceName('');
                },
                onError: (errors: Record<string, string>) => {
                    setGenerating(false);
                    setError(errors.device_name ?? 'Perangkat tidak dapat dipasangkan.');
                },
            },
        );
    }

    function revoke(pairing: DevicePairing) {
        setBusyId(pairing.id);

        router.delete(`/pengaturan/perangkat/${pairing.id}`, {
            preserveScroll: true,
            onFinish: () => setBusyId(null),
        });
    }

    return (
        <OwnerLayout active="pengaturan" section="Pengaturan Toko" title="Pairing HP Kasir & Auto Ojol">
            <div className="flex flex-col lg:flex-row lg:items-center lg:justify-between gap-4">
                <div>
                    <h1 className="font-headline-lg text-headline-lg text-on-surface">Pairing HP Kasir</h1>
                    <p className="font-body-md text-body-md text-on-surface-variant mt-1">
                        Pasangkan HP Android kasir agar pesanan ojol tersinkron otomatis ke riwayat toko.
                    </p>
                </div>
                <button className="inline-flex items-center gap-2 px-4 py-2.5 rounded-lg bg-surface-container-low text-on-surface-container-low hover:bg-surface-container-low/80 font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]" onClick={() => router.visit('/pengaturan')}>
                    <span className="material-symbols-outlined text-[18px]">arrow_back</span>
                    <span>Kembali</span>
                </button>
            </div>
            {error !== null && (
                <div
                    className="rounded-lg border border-error/40 bg-error-container px-4 py-2.5 font-body-sm text-body-sm text-on-error-container"
                    role="alert"
                >
                    {error}
                </div>
            )}
            <div className="grid grid-cols-1 xl:grid-cols-2 gap-6">
                <section className="bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-5">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">Buat Kode Pairing</h2>
                    <p className="font-body-sm text-body-sm text-on-surface-variant">
                        Kode berlaku 5 menit. Masukkan nama perangkat supaya mudah dikenali di daftar.
                    </p>
                    <form className="flex flex-col sm:flex-row gap-3" onSubmit={generate}>
                        <input
                            className="flex-1 h-10 px-3.5 rounded-lg bg-surface-container-lowest border border-outline-variant font-body-md text-body-md text-on-surface placeholder:text-outline focus:outline-none focus:border-primary-container focus:ring-2 focus:ring-primary-container/15 transition-colors"
                            id="device-name"
                            name="device_name"
                            placeholder="Contoh: HP Kasir Meja 1"
                            type="text"
                            value={deviceName}
                            onChange={(event) => setDeviceName(event.target.value)}
                        />
                        <button
                            className="inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98] disabled:opacity-70"
                            disabled={generating}
                            type="submit"
                        >
                            <span className="material-symbols-outlined text-[18px]">qr_code_2</span>
                            <span>{generating ? 'Membuat...' : 'Buat Kode'}</span>
                        </button>
                    </form>
                    <div className="rounded-xl border border-outline-variant/70 bg-surface-container-low/60 p-5 flex flex-col items-center gap-2">
                        <span className="font-label-md text-label-md text-on-surface-variant uppercase">
                            Kode Pairing Terbaru
                        </span>
                        <span className="font-display-lg-mobile text-display-lg-mobile text-primary-container tracking-[0.3em] tabular-nums">
                            {active[0]?.pairing_code ?? '——————'}
                        </span>
                        {issued !== null && (
                            <div className="w-full flex flex-col gap-1 pt-3 border-t border-outline-variant/60">
                                <span className="font-label-md text-label-md text-on-surface-variant">
                                    Token ingest {issued.device_name}
                                </span>
                                <code className="block w-full break-all rounded-lg bg-surface-container px-3 py-2 font-body-sm text-body-sm text-on-surface">
                                    {issued.token}
                                </code>
                                <span className="font-label-sm text-label-sm text-secondary">
                                    Token hanya tampil sekali. Simpan sekarang.
                                </span>
                            </div>
                        )}
                    </div>
                </section>
                <section className="bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm flex flex-col gap-4">
                    <h2 className="font-headline-sm text-headline-sm text-on-surface">Perangkat Terpasang</h2>
                    {active.length === 0 && (
                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                            Belum ada HP kasir yang dipasangkan.
                        </p>
                    )}
                    <ul className="flex flex-col divide-y divide-outline-variant/60">
                        {active.map((pairing) => (
                            <li className="py-3 flex items-center justify-between gap-3" key={pairing.id}>
                                <div className="min-w-0">
                                    <p className="font-title-md text-title-md text-on-surface truncate">
                                        {pairing.device_name}
                                    </p>
                                    <p className="font-body-sm text-body-sm text-on-surface-variant tabular-nums">
                                        Kode {pairing.pairing_code} • kedaluwarsa{' '}
                                        {new Date(pairing.expires_at).toLocaleString('id-ID')}
                                    </p>
                                </div>
                                <button
                                    className="shrink-0 inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-error-container text-on-error-container font-label-md text-label-md hover:bg-error/20 transition-colors disabled:opacity-60"
                                    disabled={busyId === pairing.id}
                                    type="button"
                                    onClick={() => revoke(pairing)}
                                >
                                    <span className="material-symbols-outlined text-[16px]">link_off</span>
                                    Cabut
                                </button>
                            </li>
                        ))}
                    </ul>
                    {plan?.ojol_sync !== true && (
                        <p className="font-body-sm text-body-sm text-on-surface-variant">
                            Auto-sync ojol aktif pada Paket Premium. Hubungi dukungan untuk meningkatkan paket.
                        </p>
                    )}
                </section>
            </div>
        </OwnerLayout>
    );
}

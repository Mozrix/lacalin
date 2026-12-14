type TerminalTokenCardProps = {
    terminalUrl: string | null;
    updatedAt: string | null;
    copied: boolean;
    rotating: boolean;
    onCopy: () => void;
    onRotate: () => void;
};

function updatedLabel(updatedAt: string | null): string {
    if (updatedAt === null) {
        return 'Token hanya ditampilkan sekali saat dibuat atau dirotasi.';
    }

    const date = new Date(updatedAt);

    if (Number.isNaN(date.getTime())) {
        return 'Token hanya ditampilkan sekali saat dibuat atau dirotasi.';
    }

    return `Terakhir dirotasi ${date.toLocaleString('id-ID', {
        day: 'numeric',
        month: 'short',
        year: 'numeric',
        hour: '2-digit',
        minute: '2-digit',
    })}`;
}

export default function TerminalTokenCard({
    terminalUrl,
    updatedAt,
    copied,
    rotating,
    onCopy,
    onRotate,
}: TerminalTokenCardProps) {
    return (
        <section className="bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-sm">
            <div className="flex flex-col lg:flex-row lg:items-center gap-6">
                <div className="lg:w-[60%] space-y-3">
                    <div className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-secondary-fixed/60 text-secondary font-label-md text-label-md">
                        <span className="material-symbols-outlined text-[16px]">verified_user</span>
                        <span>Keamanan 2-Lapis Aktif</span>
                    </div>
                    <div>
                        <h2 className="font-headline-sm text-headline-sm text-on-surface">
                            Link &amp; Token Terminal Kasir
                        </h2>
                        <p className="font-body-sm text-body-sm text-on-surface-variant mt-1 leading-relaxed">
                            Buka link ini di tablet/komputer kasir untuk mengikat perangkat ke toko Anda tanpa
                            membagikan password Owner. Kasir cukup masuk menggunakan PIN 6 digit.
                        </p>
                    </div>
                </div>
                <div className="lg:w-[40%] bg-primary-fixed/35 border border-primary-fixed-dim/50 rounded-xl p-4 space-y-3">
                    <div className="flex items-center justify-between gap-2">
                        <span className="font-label-sm text-label-sm text-on-primary-fixed-variant uppercase">
                            Terminal URL (Owner ID Bound)
                        </span>
                        <span className="font-label-sm text-label-sm text-secondary">HTTPS Terenkripsi</span>
                    </div>
                    <div
                        className={`bg-surface-container-lowest border border-outline-variant rounded-lg px-3 py-2 font-mono text-[13px] truncate select-all ${
                            terminalUrl === null ? 'text-on-surface-variant' : 'text-on-surface'
                        }`}
                        id="terminal-url"
                        title={terminalUrl ?? 'Token belum dibuat pada sesi ini'}
                    >
                        {terminalUrl ?? 'https://<toko>/pos/terminal?terminal=••••••••'}
                    </div>
                    <p className="font-label-md text-label-md text-on-primary-fixed-variant">
                        {updatedLabel(updatedAt)}
                    </p>
                    <div className="flex flex-wrap items-center gap-2.5">
                        <button
                            className="flex-1 inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98] disabled:opacity-60 disabled:active:scale-100"
                            disabled={terminalUrl === null}
                            title={
                                terminalUrl === null
                                    ? 'Rotasi token untuk mendapatkan link baru'
                                    : 'Salin link terminal'
                            }
                            type="button"
                            onClick={onCopy}
                        >
                            <span className="material-symbols-outlined text-[16px]">
                                {copied ? 'check' : 'content_copy'}
                            </span>
                            <span>{copied ? 'Link Tersalin!' : 'Salin Link Terminal'}</span>
                        </button>
                        <button
                            className="inline-flex items-center justify-center gap-1.5 px-3.5 py-2 rounded-lg border border-error text-error bg-surface-container-lowest hover:bg-error-container/40 font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98] disabled:opacity-60"
                            disabled={rotating}
                            type="button"
                            onClick={onRotate}
                        >
                            <span className="material-symbols-outlined text-[16px]">refresh</span>
                            <span>{rotating ? 'Memutar...' : 'Regenerate Token'}</span>
                        </button>
                    </div>
                </div>
            </div>
        </section>
    );
}

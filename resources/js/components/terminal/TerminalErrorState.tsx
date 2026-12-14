import { Link } from '@inertiajs/react';

type TerminalErrorStateProps = {
    message: string;
    onRetry?: () => void;
};

export default function TerminalErrorState({ message, onRetry }: TerminalErrorStateProps) {
    return (
        <div className="w-full flex flex-col items-center gap-4 text-center">
            <div className="w-12 h-12 rounded-full bg-error-container text-on-error-container flex items-center justify-center">
                <span className="material-symbols-outlined text-[24px]">link_off</span>
            </div>
            <p className="font-body-sm text-body-sm text-on-surface-variant max-w-[300px]" role="alert">
                {message}
            </p>
            <div className="w-full flex flex-col gap-2">
                {onRetry !== undefined && (
                    <button
                        className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg bg-primary-container text-on-primary hover:bg-primary font-label-lg text-label-lg transition-colors duration-150 active:scale-[0.98]"
                        type="button"
                        onClick={onRetry}
                    >
                        <span className="material-symbols-outlined text-[18px]">refresh</span>
                        <span>Coba Lagi</span>
                    </button>
                )}
                <Link
                    className="w-full inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg border border-secondary text-secondary bg-surface-container-lowest hover:bg-secondary-fixed/30 font-label-lg text-label-lg transition-colors duration-150"
                    href="/pengaturan/kasir"
                >
                    <span className="material-symbols-outlined text-[18px]">settings</span>
                    <span>Setup Terminal (Pemilik)</span>
                </Link>
                <Link
                    className="font-label-lg text-label-lg text-on-surface-variant hover:text-primary-container transition-colors underline-offset-4 hover:underline"
                    href="/login"
                >
                    Login Pemilik
                </Link>
            </div>
        </div>
    );
}

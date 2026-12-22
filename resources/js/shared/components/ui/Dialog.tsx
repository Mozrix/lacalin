import { useEffect } from 'react';
import type { ReactNode } from 'react';

type DialogProps = {
    title: string;
    description?: string;
    icon?: string;
    children: ReactNode;
    onClose: () => void;
};

export default function Dialog({ title, description, icon, children, onClose }: DialogProps) {
    useEffect(() => {
        function handleKeydown(event: KeyboardEvent) {
            if (event.key === 'Escape') {
                onClose();
            }
        }

        window.addEventListener('keydown', handleKeydown);

        return () => window.removeEventListener('keydown', handleKeydown);
    }, [onClose]);

    return (
        <div
            aria-labelledby="dialog-title"
            aria-modal="true"
            className="fixed inset-0 z-50 flex items-center justify-center bg-on-surface/25 backdrop-blur-[1px] p-4"
            role="dialog"
            onClick={onClose}
        >
            <div
                className="w-full max-w-md bg-surface-container-lowest border border-outline-variant rounded-xl p-6 shadow-xl"
                onClick={(event) => event.stopPropagation()}
            >
                <div className="flex items-start justify-between gap-3">
                    <div className="flex items-center gap-2.5">
                        {icon !== undefined && (
                            <div className="w-9 h-9 rounded-lg bg-secondary-fixed/60 text-secondary flex items-center justify-center shrink-0">
                                <span className="material-symbols-outlined text-[20px]">{icon}</span>
                            </div>
                        )}
                        <div>
                            <h3 className="font-headline-sm text-headline-sm text-on-surface" id="dialog-title">
                                {title}
                            </h3>
                            {description !== undefined && (
                                <p className="font-body-sm text-body-sm text-on-surface-variant">{description}</p>
                            )}
                        </div>
                    </div>
                    <button
                        aria-label="Tutup dialog"
                        className="p-1 rounded-lg text-on-surface-variant hover:bg-surface-container-low hover:text-on-surface transition-colors"
                        type="button"
                        onClick={onClose}
                    >
                        <span className="material-symbols-outlined text-[20px]">close</span>
                    </button>
                </div>
                <div className="mt-5">{children}</div>
            </div>
        </div>
    );
}

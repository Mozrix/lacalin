import { useEffect, useState } from 'react';
import { usePage } from '@inertiajs/react';

import type { PageProps } from '@/shared/lib/types';

// FlashToast shows the one-time message a form's redirect carried: a success
// confirmation or the reason an action was rejected.
export default function FlashToast() {
    const { flash } = usePage<PageProps>();
    const [message, setMessage] = useState<{ tone: 'success' | 'error'; text: string } | null>(null);

    const success = flash?.success;
    const error = flash?.error;

    useEffect(() => {
        if (typeof success === 'string' && success !== '') {
            setMessage({ tone: 'success', text: success });

            return;
        }
        if (typeof error === 'string' && error !== '') {
            setMessage({ tone: 'error', text: error });
        }
    }, [success, error]);

    useEffect(() => {
        if (message === null) {
            return;
        }

        const timer = window.setTimeout(() => setMessage(null), 3200);

        return () => window.clearTimeout(timer);
    }, [message]);

    if (message === null) {
        return null;
    }

    const tone =
        message.tone === 'success'
            ? 'bg-primary-container text-on-primary border-primary'
            : 'bg-error-container text-on-error-container border-error/40';

    return (
        <div
            className={`fixed bottom-6 right-6 z-[60] flex items-center gap-2.5 px-4 py-3 rounded-xl border shadow-lg font-body-sm text-body-sm ${tone}`}
            role="status"
        >
            <span className="material-symbols-outlined text-[18px]">
                {message.tone === 'success' ? 'check_circle' : 'error'}
            </span>
            <span>{message.text}</span>
        </div>
    );
}

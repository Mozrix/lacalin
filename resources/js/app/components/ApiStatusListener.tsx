import { useEffect, useState } from 'react';
import { router } from '@inertiajs/react';

// ApiStatusListener centralizes the client reaction to the API's 401 and 403
// responses: an expired session goes back to login, a forbidden call shows a
// single non-blocking notice instead of each page inventing its own.
export default function ApiStatusListener() {
    const [message, setMessage] = useState<string | null>(null);

    useEffect(() => {
        function handleForbidden(event: Event) {
            const detail = (event as CustomEvent<string>).detail;
            setMessage(detail !== undefined && detail !== '' ? detail : 'Akses ditolak untuk peran Anda.');
        }

        function handleUnauthorized() {
            if (window.location.pathname === '/login') {
                return;
            }

            router.visit('/login');
        }

        window.addEventListener('larisa:forbidden', handleForbidden);
        window.addEventListener('larisa:unauthorized', handleUnauthorized);

        return () => {
            window.removeEventListener('larisa:forbidden', handleForbidden);
            window.removeEventListener('larisa:unauthorized', handleUnauthorized);
        };
    }, []);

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

    return (
        <div
            className="fixed bottom-6 right-6 z-[60] flex items-center gap-2.5 px-4 py-3 rounded-xl bg-error-container text-on-error-container border border-error/40 shadow-lg font-body-sm text-body-sm"
            role="alert"
        >
            <span className="material-symbols-outlined text-[18px]">gpp_maybe</span>
            <span>{message}</span>
        </div>
    );
}

import { useEffect } from 'react';
import { router } from '@inertiajs/react';

import AdminSidebar from '../components/AdminSidebar';
import ApiStatusListener from '../components/ApiStatusListener';
import { currentSession, isAuthenticated } from '../lib/api';
import { currentRole, homeForRole } from '../lib/rbac';

export default function Admin() {
    useEffect(() => {
        const session = currentSession();

        if (!isAuthenticated() || session === null) {
            router.visit('/login');

            return;
        }

        if (currentRole(session) !== 'SUPER_ADMIN') {
            router.visit(homeForRole(currentRole(session), session.plan));
        }
    }, []);

    return (
        <div className="flex min-h-screen bg-surface text-on-surface">
            <AdminSidebar />
            <main className="flex-1 min-w-0" />
            <ApiStatusListener />
        </div>
    );
}

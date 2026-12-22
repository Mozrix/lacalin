import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

void createInertiaApp({
    pages: './pages',
    serverHead: true,
    progress: {
        color: '#F53003',
    },
});

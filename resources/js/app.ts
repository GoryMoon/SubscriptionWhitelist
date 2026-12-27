import '../css/app.css';
import { createInertiaApp } from '@inertiajs/vue3';
import { initEcho } from '@/lib/echo';

initEcho();

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#7c3aed',
    },
});

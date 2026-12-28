import '../css/app.css';
import type { VisitOptions } from '@inertiajs/core';
import { createInertiaApp } from '@inertiajs/vue3';
import { initEcho } from '@/lib/echo';

initEcho();

function shouldUseViewTransition(options: VisitOptions): boolean {
    if (typeof window === 'undefined') {
        return false;
    }
    if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
        return false;
    }
    if ((options.method ?? 'get').toLowerCase() !== 'get') {
        return false;
    }
    if (options.prefetch || options.preserveState || options.only?.length || options.except?.length) {
        return false;
    }
    return true;
}

void createInertiaApp({
    serverHead: true,
    progress: {
        color: '#7c3aed',
    },
    defaults: {
        visitOptions: (_href, options) => ({
            ...options,
            viewTransition: options.viewTransition || shouldUseViewTransition(options),
        }),
    },
});

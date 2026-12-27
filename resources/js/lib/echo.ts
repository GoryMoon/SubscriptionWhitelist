import { configureEcho } from '@laravel/echo-vue';

let initialized = false;

export function initEcho(): void {
    if (initialized || typeof window === 'undefined') {
        return;
    }

    const appKey = import.meta.env.VITE_REVERB_APP_KEY;
    if (!appKey) {
        return;
    }

    configureEcho({
        broadcaster: 'reverb',
        namespace: false,
    });

    initialized = true;
}

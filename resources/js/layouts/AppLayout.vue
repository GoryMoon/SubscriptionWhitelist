<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { cn } from 'cn';
import { ConfigProvider } from 'reka-ui';
import { computed, onMounted, onUnmounted } from 'vue';
import { toast } from 'vue-sonner';
import 'vue-sonner/style.css';
import GlobalBanners from '@/components/GlobalBanners.vue';
import GitHubIcon from '@/components/icons/GitHubIcon.vue';
import SublistMark from '@/components/icons/SublistMark.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import MobileNavSheet from '@/components/layout/MobileNavSheet.vue';
import UserMenu from '@/components/layout/UserMenu.vue';
import ThemeToggle from '@/components/ThemeToggle.vue';
import { Button } from '@/components/ui/button';
import { Toaster } from '@/components/ui/sonner';
import { useTheme } from '@/composables/useTheme';
import type { AppPageProps } from '@/types';

const page = usePage<AppPageProps>();
const { resolvedTheme } = useTheme();

const user = computed(() => page.props.auth.user);

const roleLabel = computed(() => {
    if (!user.value) {
        return '';
    }
    if (user.value.isAdmin) {
        return 'Admin';
    }
    if (user.value.isBroadcaster) {
        return 'Broadcaster';
    }
    return 'Subscriber';
});

const desktopNavItems = computed(() => {
    const items: { label: string; href: string }[] = [];
    if (user.value) {
        items.push({ label: 'Dashboard', href: '/dashboard' });
        items.push({ label: 'Subscriber', href: '/subscriber' });
    }
    items.push({ label: 'About', href: '/about' });
    return items;
});

const mobileNavItems = computed(() => {
    const items: { label: string; href: string }[] = [];
    if (user.value) {
        items.push({ label: 'Dashboard', href: '/dashboard' });
        items.push({ label: 'Subscriber', href: '/subscriber' });
        items.push({ label: 'Profile', href: '/profile' });
    }
    items.push({ label: 'About', href: '/about' });
    return items;
});

function isActive(href: string): boolean {
    const current = page.url.split('?')[0];
    if (href === '/') {
        return current === '/';
    }
    return current === href || current.startsWith(`${href}/`);
}

function logout(): void {
    router.post('/auth/logout');
}

function emitPageToasts(url: string, props: Partial<AppPageProps>, flash: Record<string, unknown> | undefined): void {
    const pathname = url.split('?')[0];
    const suppressErrorToast = pathname === '/login';

    if (typeof props.status === 'string' && props.status.trim()) {
        toast.success(props.status);
    }
    if (!suppressErrorToast && typeof props.error === 'string' && props.error.trim()) {
        toast.error(props.error);
    }
    if (flash) {
        if (typeof flash.status === 'string' && flash.status.trim()) {
            toast.success(flash.status);
        }
        if (typeof flash.toast === 'string' && flash.toast.trim()) {
            toast.success(flash.toast);
        }
        if (!suppressErrorToast && typeof flash.error === 'string' && flash.error.trim()) {
            toast.error(flash.error);
        }
    }
}

let removeSuccessListener: (() => void) | null = null;

onMounted(() => {
    const navEntry = performance.getEntriesByType('navigation')[0] as PerformanceNavigationTiming | undefined;
    if (navEntry?.type !== 'back_forward') {
        emitPageToasts(page.url, page.props, page.flash as Record<string, unknown> | undefined);
    }

    removeSuccessListener = router.on('success', (event) => {
        const nextPage = event.detail.page;
        emitPageToasts(
            nextPage.url,
            nextPage.props as Partial<AppPageProps>,
            nextPage.flash as Record<string, unknown> | undefined,
        );
    });
});

onUnmounted(() => {
    removeSuccessListener?.();
    removeSuccessListener = null;
});
</script>

<template>
    <ConfigProvider :scroll-body="false">
        <div class="flex min-h-screen flex-col bg-background text-foreground">
            <header
                class="sticky top-0 z-40 h-14 border-b border-border bg-background [view-transition-name:app-header]"
            >
                <div class="mx-auto flex h-full w-full max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
                    <div class="flex items-center gap-6">
                        <Link href="/" class="flex items-center gap-2 font-semibold tracking-tight text-foreground">
                            <SublistMark class="size-6 text-primary" />
                            <span>Sublist</span>
                        </Link>

                        <nav class="hidden items-center gap-1 md:flex" aria-label="Primary">
                            <Link
                                v-for="item in desktopNavItems"
                                :key="item.href"
                                :href="item.href"
                                :class="
                                    cn(
                                        'rounded-md px-3 py-1.5 text-sm font-medium transition-colors',
                                        isActive(item.href)
                                            ? 'bg-muted text-foreground'
                                            : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground',
                                    )
                                "
                            >
                                {{ item.label }}
                            </Link>
                        </nav>
                    </div>

                    <div class="flex items-center gap-2">
                        <ThemeToggle />

                        <UserMenu v-if="user" :user="user" :role-label="roleLabel" @logout="logout" />
                        <Button v-else as-child size="sm" class="hidden md:inline-flex">
                            <Link href="/login">
                                <TwitchIcon data-icon="inline-start" />
                                Sign in
                            </Link>
                        </Button>

                        <MobileNavSheet
                            :user="user"
                            :role-label="roleLabel"
                            :nav-items="mobileNavItems"
                            :is-active="isActive"
                            @logout="logout"
                        />
                    </div>
                </div>
            </header>

            <GlobalBanners />

            <main class="mx-auto w-full max-w-6xl flex-1 px-4 py-8 sm:px-6">
                <slot />
            </main>

            <footer class="border-t border-border bg-background">
                <div
                    class="mx-auto flex w-full max-w-6xl flex-col items-center justify-between gap-4 px-4 py-6 text-xs text-muted-foreground sm:flex-row sm:px-6"
                >
                    <p>Sublist is not affiliated with Twitch, Steam, Patreon, or Mojang.</p>
                    <div class="flex items-center gap-4">
                        <Link href="/about" class="transition-colors hover:text-foreground">About</Link>
                        <Link href="/privacy" class="transition-colors hover:text-foreground">Privacy</Link>
                        <Link href="/terms" class="transition-colors hover:text-foreground">Terms</Link>
                        <a
                            href="https://github.com/GoryMoon/SubscriptionWhitelist"
                            target="_blank"
                            rel="noopener noreferrer"
                            class="inline-flex items-center gap-1.5 transition-colors hover:text-foreground"
                        >
                            <GitHubIcon class="size-3.5" />
                            <span>GitHub</span>
                        </a>
                    </div>
                </div>
            </footer>

            <Toaster position="bottom-right" :theme="resolvedTheme" />
        </div>
    </ConfigProvider>
</template>

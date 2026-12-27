<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { LogOutIcon, MenuIcon, UserIcon } from '@lucide/vue';
import { cn } from 'cn';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import 'vue-sonner/style.css';
import GlobalBanners from '@/components/GlobalBanners.vue';
import GitHubIcon from '@/components/icons/GitHubIcon.vue';
import SublistMark from '@/components/icons/SublistMark.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import ThemeToggle from '@/components/ThemeToggle.vue';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuLabel,
    DropdownMenuSeparator,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Separator } from '@/components/ui/separator';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import { Toaster } from '@/components/ui/sonner';
import { useTheme } from '@/composables/useTheme';
import { safeExternalUrl } from '@/lib/url';
import type { AppPageProps } from '@/types';

const page = usePage<AppPageProps>();
const { resolvedTheme } = useTheme();
const mobileOpen = ref(false);

const user = computed(() => page.props.auth.user);
const avatarSrc = computed(() => safeExternalUrl(user.value?.avatarUrl));
const initials = computed(() => {
    const label = user.value?.displayName || user.value?.name || 'U';
    return label.slice(0, 2).toUpperCase();
});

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
    }
    items.push({ label: 'About', href: '/about' });
    return items;
});

const mobileNavItems = computed(() => {
    const items: { label: string; href: string }[] = [];
    if (user.value) {
        items.push({ label: 'Dashboard', href: '/dashboard' });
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
    mobileOpen.value = false;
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
    <div class="flex min-h-screen flex-col bg-background text-foreground">
        <header class="sticky top-0 z-40 h-14 border-b border-border bg-background">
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

                    <template v-if="user">
                        <DropdownMenu>
                            <DropdownMenuTrigger as-child>
                                <Button variant="ghost" class="hidden gap-2 px-2 md:inline-flex">
                                    <Avatar size="sm">
                                        <AvatarImage v-if="avatarSrc" :src="avatarSrc" :alt="user.displayName" />
                                        <AvatarFallback>{{ initials }}</AvatarFallback>
                                    </Avatar>
                                    <span class="max-w-32 truncate text-sm font-medium">{{ user.displayName }}</span>
                                </Button>
                            </DropdownMenuTrigger>
                            <DropdownMenuContent align="end" class="w-60">
                                <DropdownMenuLabel class="flex items-center gap-2.5 px-2 py-1.5 font-normal">
                                    <Avatar size="sm">
                                        <AvatarImage v-if="avatarSrc" :src="avatarSrc" :alt="user.displayName" />
                                        <AvatarFallback>{{ initials }}</AvatarFallback>
                                    </Avatar>
                                    <div class="flex min-w-0 flex-1 flex-col gap-0.5">
                                        <div class="flex items-center gap-2">
                                            <span class="truncate text-sm font-medium text-foreground">{{
                                                user.displayName
                                            }}</span>
                                            <Badge variant="secondary">{{ roleLabel }}</Badge>
                                        </div>
                                        <span class="truncate text-xs text-muted-foreground">@{{ user.name }}</span>
                                    </div>
                                </DropdownMenuLabel>
                                <DropdownMenuSeparator />
                                <DropdownMenuGroup>
                                    <DropdownMenuItem as-child>
                                        <Link href="/profile">
                                            <UserIcon />
                                            <span>Profile</span>
                                        </Link>
                                    </DropdownMenuItem>
                                </DropdownMenuGroup>
                                <DropdownMenuSeparator />
                                <DropdownMenuGroup>
                                    <DropdownMenuItem variant="destructive" @select="logout">
                                        <LogOutIcon />
                                        <span>Sign out</span>
                                    </DropdownMenuItem>
                                </DropdownMenuGroup>
                            </DropdownMenuContent>
                        </DropdownMenu>
                    </template>
                    <template v-else>
                        <Button as-child size="sm" class="hidden md:inline-flex">
                            <Link href="/login">
                                <TwitchIcon data-icon="inline-start" />
                                Sign in
                            </Link>
                        </Button>
                    </template>

                    <Sheet v-model:open="mobileOpen">
                        <SheetTrigger as-child>
                            <Button variant="ghost" size="icon" class="md:hidden" aria-label="Open navigation menu">
                                <MenuIcon />
                            </Button>
                        </SheetTrigger>
                        <SheetContent side="right" class="flex w-72 flex-col gap-6">
                            <SheetHeader>
                                <SheetTitle class="sr-only">Navigation</SheetTitle>
                                <Link
                                    href="/"
                                    class="flex items-center gap-2 font-semibold tracking-tight text-foreground"
                                    @click="mobileOpen = false"
                                >
                                    <SublistMark class="size-6 text-primary" />
                                    <span>Sublist</span>
                                </Link>
                            </SheetHeader>

                            <nav class="flex flex-col gap-1 px-4" aria-label="Mobile">
                                <Link
                                    v-for="item in mobileNavItems"
                                    :key="item.href"
                                    :href="item.href"
                                    :class="
                                        cn(
                                            'rounded-md px-3 py-2 text-sm font-medium transition-colors',
                                            isActive(item.href)
                                                ? 'bg-muted text-foreground'
                                                : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground',
                                        )
                                    "
                                    @click="mobileOpen = false"
                                >
                                    {{ item.label }}
                                </Link>
                            </nav>

                            <Separator />

                            <div class="flex flex-col gap-3 px-4">
                                <template v-if="user">
                                    <div class="flex items-center gap-3">
                                        <Avatar>
                                            <AvatarImage v-if="avatarSrc" :src="avatarSrc" :alt="user.displayName" />
                                            <AvatarFallback>{{ initials }}</AvatarFallback>
                                        </Avatar>
                                        <div class="flex min-w-0 flex-col gap-0.5">
                                            <span class="truncate text-sm font-medium">{{ user.displayName }}</span>
                                            <Badge variant="secondary">{{ roleLabel }}</Badge>
                                        </div>
                                    </div>
                                    <Button variant="outline" @click="logout">
                                        <LogOutIcon data-icon="inline-start" />
                                        Sign out
                                    </Button>
                                </template>
                                <template v-else>
                                    <Button as-child @click="mobileOpen = false">
                                        <Link href="/login">
                                            <TwitchIcon data-icon="inline-start" />
                                            Sign in
                                        </Link>
                                    </Button>
                                </template>
                            </div>
                        </SheetContent>
                    </Sheet>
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
</template>

<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { LogOutIcon, MenuIcon } from '@lucide/vue';
import { cn } from 'cn';
import { ref } from 'vue';
import UserAvatar from '@/components/UserAvatar.vue';
import SublistMark from '@/components/icons/SublistMark.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { Sheet, SheetContent, SheetHeader, SheetTitle, SheetTrigger } from '@/components/ui/sheet';
import type { SharedUser } from '@/types';

defineProps<{
    user: SharedUser | null;
    roleLabel: string;
    navItems: { label: string; href: string }[];
    isActive: (href: string) => boolean;
}>();

const emit = defineEmits<{
    logout: [];
}>();

const mobileOpen = ref(false);

function handleLogout(): void {
    mobileOpen.value = false;
    emit('logout');
}
</script>

<template>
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
                    v-for="item in navItems"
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
                        <UserAvatar :src="user.avatarUrl" :name="user.displayName" />
                        <div class="flex min-w-0 flex-col gap-0.5">
                            <span class="truncate text-sm font-medium">{{ user.displayName }}</span>
                            <Badge variant="secondary">{{ roleLabel }}</Badge>
                        </div>
                    </div>
                    <Button variant="outline" @click="handleLogout">
                        <LogOutIcon data-icon="inline-start" />
                        Sign out
                    </Button>
                </template>
                <Button v-else as-child @click="mobileOpen = false">
                    <Link href="/login">
                        <TwitchIcon data-icon="inline-start" />
                        Sign in
                    </Link>
                </Button>
            </div>
        </SheetContent>
    </Sheet>
</template>

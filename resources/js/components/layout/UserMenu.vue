<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { LogOutIcon, UserIcon } from '@lucide/vue';
import UserAvatar from '@/components/UserAvatar.vue';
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
import type { SharedUser } from '@/types';

defineProps<{
    user: SharedUser;
    roleLabel: string;
}>();

const emit = defineEmits<{
    logout: [];
}>();
</script>

<template>
    <DropdownMenu>
        <DropdownMenuTrigger as-child>
            <Button variant="ghost" class="hidden gap-2 px-2 md:inline-flex">
                <UserAvatar size="sm" :src="user.avatarUrl" :name="user.displayName" />
                <span class="max-w-32 truncate text-sm font-medium">{{ user.displayName }}</span>
            </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="w-60">
            <DropdownMenuLabel class="flex items-center gap-2.5 px-2 py-1.5 font-normal">
                <UserAvatar size="sm" :src="user.avatarUrl" :name="user.displayName" />
                <div class="flex min-w-0 flex-1 flex-col gap-0.5">
                    <div class="flex items-center gap-2">
                        <span class="truncate text-sm font-medium text-foreground">{{ user.displayName }}</span>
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
                <DropdownMenuItem variant="destructive" @select="emit('logout')">
                    <LogOutIcon />
                    <span>Sign out</span>
                </DropdownMenuItem>
            </DropdownMenuGroup>
        </DropdownMenuContent>
    </DropdownMenu>
</template>

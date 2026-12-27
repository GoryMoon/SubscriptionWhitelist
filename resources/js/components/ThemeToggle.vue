<script setup lang="ts">
import { CheckIcon, MonitorIcon, MoonIcon, SunIcon } from '@lucide/vue';
import { Button } from '@/components/ui/button';
import {
    DropdownMenu,
    DropdownMenuContent,
    DropdownMenuGroup,
    DropdownMenuItem,
    DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { type ThemePreference, useTheme } from '@/composables/useTheme';

const { mode, resolvedTheme, setTheme } = useTheme();

const options: { value: ThemePreference; label: string; icon: typeof SunIcon }[] = [
    { value: 'light', label: 'Light', icon: SunIcon },
    { value: 'dark', label: 'Dark', icon: MoonIcon },
    { value: 'auto', label: 'System', icon: MonitorIcon },
];
</script>

<template>
    <DropdownMenu>
        <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" aria-label="Switch theme">
                <SunIcon v-if="resolvedTheme === 'light'" />
                <MoonIcon v-else />
            </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
            <DropdownMenuGroup>
                <DropdownMenuItem v-for="option in options" :key="option.value" @select="setTheme(option.value)">
                    <component :is="option.icon" />
                    <span>{{ option.label }}</span>
                    <CheckIcon v-if="mode === option.value" class="ml-auto text-primary" />
                </DropdownMenuItem>
            </DropdownMenuGroup>
        </DropdownMenuContent>
    </DropdownMenu>
</template>

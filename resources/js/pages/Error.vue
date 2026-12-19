<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <Head :title="`${error.status}`" />
    <main
        class="flex min-h-screen items-center justify-center bg-zinc-50 px-6 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100"
    >
        <div class="flex items-center gap-4 text-zinc-500 dark:text-zinc-400">
            <span
                class="border-r border-zinc-200 pr-4 text-lg font-medium text-zinc-900 dark:border-zinc-800 dark:text-zinc-100"
            >
                {{ error.status }}
            </span>
            <p class="text-sm">{{ error.message }}</p>
        </div>
    </main>
</template>

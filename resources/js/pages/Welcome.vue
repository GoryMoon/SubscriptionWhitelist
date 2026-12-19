<script setup lang="ts">
import { Head } from '@inertiajs/vue3';

defineProps<{
    laravelVersion: string;
}>();
</script>

<template>
    <Head title="Sublist" />
    <main
        class="flex min-h-screen items-center justify-center bg-zinc-50 px-6 text-zinc-900 dark:bg-zinc-950 dark:text-zinc-100"
    >
        <div
            class="w-full max-w-md rounded-lg border border-zinc-200 bg-white p-6 dark:border-zinc-800 dark:bg-zinc-900"
        >
            <div class="flex items-center justify-between border-b border-zinc-200 pb-4 dark:border-zinc-800">
                <h1 class="text-lg font-semibold tracking-tight">Sublist</h1>
                <span
                    class="rounded-md border border-violet-200 bg-violet-50 px-2 py-0.5 text-xs font-medium text-violet-700 dark:border-violet-900 dark:bg-violet-950 dark:text-violet-300"
                >
                    Stage 0
                </span>
            </div>
            <p class="mt-4 text-sm text-zinc-600 dark:text-zinc-400">
                Laravel Go + Inertia Vue 3 + Reverb scaffold is running.
            </p>
            <dl class="mt-4 space-y-2 border-t border-zinc-200 pt-4 text-xs dark:border-zinc-800">
                <div class="flex items-center justify-between">
                    <dt class="text-zinc-500 dark:text-zinc-400">Framework</dt>
                    <dd class="font-mono text-zinc-800 dark:text-zinc-200">go.laravel.com v{{ laravelVersion }}</dd>
                </div>
                <div class="flex items-center justify-between">
                    <dt class="text-zinc-500 dark:text-zinc-400">Frontend</dt>
                    <dd class="font-mono text-zinc-800 dark:text-zinc-200">Vue 3 + Inertia v3 + Tailwind v4</dd>
                </div>
            </dl>
        </div>
    </main>
</template>

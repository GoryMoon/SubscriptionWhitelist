<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { ArrowLeftIcon, HomeIcon } from '@lucide/vue';
import { computed } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AppPageProps, ErrorInfo } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    error: ErrorInfo;
}>();

const page = usePage<AppPageProps>();
const isAuthenticated = computed(() => Boolean(page.props.auth.user));

const heading = computed(() => {
    switch (props.error.status) {
        case 404:
            return 'Page not found';
        case 403:
            return 'Access denied';
        case 429:
            return 'Too many requests';
        case 500:
            return 'Something went wrong';
        default:
            return props.error.message || 'Unexpected error';
    }
});

const description = computed(() => {
    switch (props.error.status) {
        case 404:
            return 'The page you are looking for does not exist or may have been moved.';
        case 403:
            return props.error.message || 'You do not have permission to view this page.';
        case 429:
            return 'Please wait a moment before trying again.';
        default:
            return props.error.message || 'Please try again later.';
    }
});
</script>

<template>
    <div class="flex flex-1 items-center justify-center py-12">
        <Card class="w-full max-w-md text-center">
            <CardHeader class="justify-items-center gap-3">
                <Badge variant="outline" class="font-mono">{{ error.status }}</Badge>
                <CardTitle class="text-2xl">{{ heading }}</CardTitle>
                <CardDescription>{{ description }}</CardDescription>
            </CardHeader>
            <CardFooter class="justify-center gap-2">
                <Button as-child variant="outline">
                    <Link href="/">
                        <HomeIcon data-icon="inline-start" />
                        Home
                    </Link>
                </Button>
                <Button v-if="isAuthenticated" as-child>
                    <Link href="/dashboard">
                        <ArrowLeftIcon data-icon="inline-start" />
                        Dashboard
                    </Link>
                </Button>
            </CardFooter>
        </Card>
    </div>
</template>

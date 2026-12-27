<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { AlertTriangleIcon, ShieldAlertIcon } from '@lucide/vue';
import { computed } from 'vue';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import type { AppPageProps } from '@/types';

const page = usePage<AppPageProps>();
const user = computed(() => page.props.auth.user);
</script>

<template>
    <div
        v-if="user && (user.patreonNeedsCampaign || user.channelTokenInvalid)"
        class="mx-auto flex w-full max-w-6xl flex-col gap-3 px-4 pt-4 sm:px-6"
    >
        <Alert v-if="user.channelTokenInvalid" variant="destructive">
            <ShieldAlertIcon />
            <AlertTitle>Twitch connection needs attention</AlertTitle>
            <AlertDescription class="flex flex-col items-start justify-between gap-3 sm:flex-row sm:items-center">
                <span>
                    Your broadcaster OAuth token is no longer valid, so automatic subscriber syncs are paused.
                </span>
                <Button as-child size="sm" variant="destructive" class="shrink-0">
                    <a href="/auth/twitch/redirect">Reconnect Twitch</a>
                </Button>
            </AlertDescription>
        </Alert>

        <Alert v-if="user.patreonNeedsCampaign" variant="warning">
            <AlertTriangleIcon />
            <AlertTitle>Finish connecting Patreon</AlertTitle>
            <AlertDescription class="flex flex-col items-start justify-between gap-3 sm:flex-row sm:items-center">
                <span> Your Patreon account is linked, but no campaign is selected yet for supporter lists. </span>
                <Button as-child size="sm" variant="outline" class="shrink-0">
                    <Link href="/profile/patreon/campaigns">Select campaign</Link>
                </Button>
            </AlertDescription>
        </Alert>
    </div>
</template>

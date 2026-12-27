<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import {
    ActivityIcon,
    AlertTriangleIcon,
    ArrowRightIcon,
    RadioIcon,
    ShieldIcon,
    StarIcon,
    UserIcon,
} from '@lucide/vue';
import { useTimeAgo } from '@vueuse/core';
import { computed } from 'vue';
import PatreonIcon from '@/components/icons/PatreonIcon.vue';
import SteamIcon from '@/components/icons/SteamIcon.vue';
import TwitchIcon from '@/components/icons/TwitchIcon.vue';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardFooter, CardHeader, CardTitle } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AdminSummary, AppPageProps, BroadcasterSummary, SubscriberSummary } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    isBroadcaster: boolean;
    isAdmin: boolean;
    subscriberSummary: SubscriberSummary;
    broadcasterSummary: BroadcasterSummary | null;
    adminSummary: AdminSummary | null;
}>();

const page = usePage<AppPageProps>();
const user = computed(() => page.props.auth.user);

const lastSyncedDate = computed(() => {
    const raw = props.broadcasterSummary?.lastSyncedAt;
    if (!raw) {
        return null;
    }
    const parsed = new Date(raw);
    return Number.isNaN(parsed.getTime()) ? null : parsed;
});

const lastSyncedTimeAgo = useTimeAgo(computed(() => lastSyncedDate.value ?? new Date()));

const lastSyncedLabel = computed(() => {
    const raw = props.broadcasterSummary?.lastSyncedAt;
    if (!raw) {
        return 'Never';
    }
    return lastSyncedDate.value ? lastSyncedTimeAgo.value : raw;
});

const lastSyncedTitle = computed(() => {
    return lastSyncedDate.value?.toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) ?? undefined;
});

const syncCadenceLabel = computed(() => {
    const summary = props.broadcasterSummary;
    if (!summary) {
        return '';
    }
    if (!summary.autoSync) {
        return 'Manual sync';
    }
    switch (summary.syncOption) {
        case 'daily':
            return 'Auto-sync: Daily';
        case 'twice_weekly':
            return 'Auto-sync: Twice weekly';
        case 'weekly':
            return 'Auto-sync: Weekly';
        default:
            return 'Auto-sync';
    }
});
</script>

<template>
    <div class="flex flex-col gap-6">
        <div class="flex flex-wrap items-center justify-between gap-4">
            <div class="flex flex-col gap-1">
                <h1 class="text-3xl font-bold tracking-tight">
                    Welcome back<span v-if="user">, {{ user.displayName }}</span>
                </h1>
                <p class="text-sm text-muted-foreground">
                    Overview of your linked accounts, allowlists, and channel activity.
                </p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
                <Badge variant="secondary">Subscriber</Badge>
                <Badge v-if="isBroadcaster" variant="default">Broadcaster</Badge>
                <Badge v-if="isAdmin" variant="outline">
                    <ShieldIcon />
                    Admin
                </Badge>
            </div>
        </div>

        <div class="grid gap-4 md:grid-cols-2">
            <Card>
                <CardHeader>
                    <div class="flex items-center justify-between gap-2">
                        <div class="flex items-center gap-2">
                            <StarIcon class="size-4 text-primary" />
                            <CardTitle>Subscriber</CardTitle>
                        </div>
                        <Badge variant="outline">Stage 6</Badge>
                    </div>
                    <CardDescription
                        >Manage your allowlisted usernames across channels you subscribe to.</CardDescription
                    >
                </CardHeader>
                <CardContent class="flex flex-1 flex-col gap-3">
                    <div class="grid grid-cols-3 gap-3 text-sm">
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Entries</span>
                            <span class="text-xl font-semibold tabular-nums">{{ subscriberSummary.entryCount }}</span>
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Valid</span>
                            <span class="text-xl font-semibold tabular-nums">{{
                                subscriberSummary.validEntryCount
                            }}</span>
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Steam</span>
                            <div class="flex h-7 items-center">
                                <Badge :variant="subscriberSummary.steamLinked ? 'success' : 'secondary'">
                                    {{ subscriberSummary.steamLinked ? 'Linked' : 'Not linked' }}
                                </Badge>
                            </div>
                        </div>
                    </div>
                </CardContent>
                <CardFooter class="mt-auto justify-between">
                    <Button disabled variant="outline">Subscriber Dashboard</Button>
                    <span class="text-xs text-muted-foreground">Coming next</span>
                </CardFooter>
            </Card>

            <Card v-if="broadcasterSummary">
                <CardHeader>
                    <div class="flex items-center justify-between gap-2">
                        <div class="flex items-center gap-2">
                            <RadioIcon class="size-4 text-primary" />
                            <CardTitle>Manage Channel</CardTitle>
                        </div>
                        <Badge variant="outline">Stage 7</Badge>
                    </div>
                    <CardDescription
                        >Configure allowlist tiers, sync schedule, API links, and traffic stats.</CardDescription
                    >
                </CardHeader>
                <CardContent class="flex flex-1 flex-col gap-3">
                    <template v-if="broadcasterSummary.channelSqid !== null">
                        <div class="grid grid-cols-3 gap-3 text-sm">
                            <div class="flex flex-col gap-0.5">
                                <span class="text-xs text-muted-foreground">Entries</span>
                                <span class="text-xl font-semibold tabular-nums">{{
                                    broadcasterSummary.entryCount
                                }}</span>
                            </div>
                            <div class="flex flex-col gap-0.5">
                                <span class="text-xs text-muted-foreground">Valid</span>
                                <span class="text-xl font-semibold tabular-nums">{{
                                    broadcasterSummary.validEntryCount
                                }}</span>
                            </div>
                            <div class="flex flex-col gap-0.5">
                                <span class="text-xs text-muted-foreground">API hits</span>
                                <span class="text-xl font-semibold tabular-nums">{{
                                    broadcasterSummary.requests
                                }}</span>
                            </div>
                        </div>

                        <Separator />

                        <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                            <Badge :variant="broadcasterSummary.enabled ? 'success' : 'secondary'">
                                {{ broadcasterSummary.enabled ? 'Enabled' : 'Disabled' }}
                            </Badge>
                            <span>{{ syncCadenceLabel }}</span>
                            <span>-</span>
                            <span :title="lastSyncedTitle">Last sync: {{ lastSyncedLabel }}</span>
                            <span v-if="broadcasterSummary.managedChannelCount > 0">
                                - {{ broadcasterSummary.managedChannelCount }} managed
                            </span>
                        </div>

                        <Alert v-if="!broadcasterSummary.tokenValid" variant="destructive">
                            <AlertTriangleIcon />
                            <AlertDescription>
                                Your Twitch broadcaster token is invalid. Reconnect from Profile or the banner above.
                            </AlertDescription>
                        </Alert>
                    </template>
                    <template v-else>
                        <div class="flex flex-col gap-0.5 text-sm">
                            <span class="text-xs text-muted-foreground">Managed channels</span>
                            <span class="text-xl font-semibold tabular-nums">{{
                                broadcasterSummary.managedChannelCount
                            }}</span>
                        </div>
                        <p class="text-xs text-muted-foreground">
                            You have access to help manage
                            {{ broadcasterSummary.managedChannelCount }}
                            {{ broadcasterSummary.managedChannelCount === 1 ? 'channel' : 'channels' }}.
                        </p>
                    </template>
                </CardContent>
                <CardFooter class="mt-auto justify-between">
                    <Button disabled variant="outline">Manage Channel</Button>
                    <span class="text-xs text-muted-foreground">Coming in Stage 7</span>
                </CardFooter>
            </Card>

            <Card>
                <CardHeader>
                    <div class="flex items-center gap-2">
                        <UserIcon class="size-4 text-primary" />
                        <CardTitle>Profile &amp; Connections</CardTitle>
                    </div>
                    <CardDescription
                        >Link Steam or Patreon accounts, select your campaign, or delete your account.</CardDescription
                    >
                </CardHeader>
                <CardContent class="flex flex-1 flex-col gap-3 text-sm">
                    <div class="flex items-center justify-between">
                        <span class="flex items-center gap-2 text-muted-foreground">
                            <TwitchIcon class="size-4" />
                            Twitch
                        </span>
                        <Badge variant="success">Connected</Badge>
                    </div>
                    <div class="flex items-center justify-between">
                        <span class="flex items-center gap-2 text-muted-foreground">
                            <SteamIcon class="size-4" />
                            Steam
                        </span>
                        <Badge :variant="subscriberSummary.steamLinked ? 'success' : 'secondary'">
                            {{ subscriberSummary.steamLinked ? 'Linked' : 'Not linked' }}
                        </Badge>
                    </div>
                    <div v-if="isBroadcaster" class="flex items-center justify-between">
                        <span class="flex items-center gap-2 text-muted-foreground">
                            <PatreonIcon class="size-4" />
                            Patreon
                        </span>
                        <Badge
                            :variant="
                                user?.patreonNeedsCampaign ? 'warning' : user?.hasPatreon ? 'success' : 'secondary'
                            "
                        >
                            {{
                                user?.patreonNeedsCampaign
                                    ? 'Select campaign'
                                    : user?.hasPatreon
                                      ? 'Linked'
                                      : 'Not linked'
                            }}
                        </Badge>
                    </div>
                </CardContent>
                <CardFooter class="mt-auto flex flex-wrap gap-2">
                    <Button as-child>
                        <Link href="/profile">
                            Manage Profile
                            <ArrowRightIcon data-icon="inline-end" />
                        </Link>
                    </Button>
                    <Button v-if="isBroadcaster && user?.patreonNeedsCampaign" as-child variant="outline">
                        <Link href="/profile/patreon/campaigns">Select Patreon Campaign</Link>
                    </Button>
                </CardFooter>
            </Card>

            <Card v-if="adminSummary">
                <CardHeader>
                    <div class="flex items-center justify-between gap-2">
                        <div class="flex items-center gap-2">
                            <ActivityIcon class="size-4 text-primary" />
                            <CardTitle>Admin Operations</CardTitle>
                        </div>
                        <Badge variant="outline">Stage 8</Badge>
                    </div>
                    <CardDescription
                        >Global channel explorer, background sync jobs, and live Reverb traffic.</CardDescription
                    >
                </CardHeader>
                <CardContent class="flex-1">
                    <div class="grid grid-cols-2 gap-4 text-sm sm:grid-cols-4">
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Channels</span>
                            <span class="text-xl font-semibold tabular-nums">{{ adminSummary.totalChannels }}</span>
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Enabled</span>
                            <span class="text-xl font-semibold tabular-nums">{{ adminSummary.enabledChannels }}</span>
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Users</span>
                            <span class="text-xl font-semibold tabular-nums">{{ adminSummary.totalUsers }}</span>
                        </div>
                        <div class="flex flex-col gap-0.5">
                            <span class="text-xs text-muted-foreground">Entries</span>
                            <span class="text-xl font-semibold tabular-nums">{{ adminSummary.totalEntries }}</span>
                        </div>
                    </div>
                </CardContent>
                <CardFooter class="mt-auto justify-between">
                    <Button disabled variant="outline">Admin Dashboard</Button>
                    <span class="text-xs text-muted-foreground">Coming in Stage 8</span>
                </CardFooter>
            </Card>
        </div>
    </div>
</template>

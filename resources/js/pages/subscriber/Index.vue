<script setup lang="ts">
import { echoIsConfigured, useEcho } from '@laravel/echo-vue';
import { router, usePage } from '@inertiajs/vue3';
import { RefreshCwIcon, SearchIcon } from '@lucide/vue';
import { computed, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import ChannelSearchCard from '@/components/subscriber/ChannelSearchCard.vue';
import SubscriberEntryCard from '@/components/subscriber/SubscriberEntryCard.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Empty, EmptyDescription, EmptyHeader, EmptyMedia, EmptyTitle } from '@/components/ui/empty';
import { Spinner } from '@/components/ui/spinner';
import { TooltipProvider } from '@/components/ui/tooltip';
import AppLayout from '@/layouts/AppLayout.vue';
import type { AppPageProps, MCUserSyncDonePayload, SteamAccount, SubscriberEntry } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    entries: SubscriberEntry[];
    steam: SteamAccount | null;
}>();

const page = usePage<AppPageProps>();
const currentUser = computed(() => page.props.auth.user);

// Local reactive copy so Reverb MCUserSyncDone events update badges in place.
const localEntries = ref<SubscriberEntry[]>(props.entries.map((e) => ({ ...e })));
watch(
    () => props.entries,
    (next) => {
        localEntries.value = next.map((e) => ({ ...e }));
    },
);

if (currentUser.value && echoIsConfigured()) {
    useEcho<MCUserSyncDonePayload>(`users.${currentUser.value.sqid}`, ['.MCUserSyncDone'], (payload) => {
        const entry = localEntries.value.find((item) => item.entrySqid === payload.entry_sqid);
        if (!entry) {
            return;
        }
        entry.minecraftUsername = payload.verified ? payload.username : null;
        entry.minecraftUuid = payload.verified ? (payload.uuid ?? null) : null;
        if (payload.verified) {
            toast.success(`Minecraft verified: ${payload.username}`);
        }
    });
}

const recheckingAll = ref(false);
const activeCount = computed(() => localEntries.value.filter((e) => e.valid).length);

function recheckAll(): void {
    if (recheckingAll.value) {
        return;
    }
    recheckingAll.value = true;
    router.post(
        '/subscriber/recheck',
        {},
        {
            preserveScroll: true,
            onFinish: () => {
                recheckingAll.value = false;
            },
        },
    );
}
</script>

<template>
    <TooltipProvider>
        <div class="flex flex-col gap-6">
            <div class="flex flex-wrap items-start justify-between gap-4">
                <div class="flex flex-col gap-1">
                    <h1 class="text-3xl font-bold tracking-tight">My Allowlists</h1>
                    <p class="text-sm text-muted-foreground">
                        Manage your game usernames, Steam links, and subscription status across channels.
                    </p>
                </div>
                <div class="flex flex-wrap items-center gap-2">
                    <Badge variant="secondary">{{ localEntries.length }} total</Badge>
                    <Badge variant="success">{{ activeCount }} active</Badge>
                    <Button
                        v-if="localEntries.length > 1"
                        variant="outline"
                        size="sm"
                        :disabled="recheckingAll"
                        @click="recheckAll"
                    >
                        <Spinner v-if="recheckingAll" data-icon="inline-start" />
                        <RefreshCwIcon v-else data-icon="inline-start" />
                        {{ recheckingAll ? 'Checking...' : 'Re-check all' }}
                    </Button>
                </div>
            </div>

            <ChannelSearchCard />

            <Empty v-if="localEntries.length === 0" class="rounded-xl border border-dashed bg-card/50">
                <EmptyHeader>
                    <EmptyMedia variant="icon">
                        <SearchIcon />
                    </EmptyMedia>
                    <EmptyTitle>No allowlist entries yet</EmptyTitle>
                    <EmptyDescription>
                        Search for a Twitch channel above or open a streamer&rsquo;s invite link to add your username.
                    </EmptyDescription>
                </EmptyHeader>
            </Empty>

            <div v-else class="grid gap-4 md:grid-cols-2">
                <SubscriberEntryCard
                    v-for="entry in localEntries"
                    :key="entry.entrySqid"
                    :entry="entry"
                    :steam="steam"
                    :busy-global="recheckingAll"
                />
            </div>
        </div>
    </TooltipProvider>
</template>

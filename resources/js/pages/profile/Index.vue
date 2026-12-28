<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import { DownloadIcon, ShieldIcon } from '@lucide/vue';
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import TwitchHandleLink from '@/components/TwitchHandleLink.vue';
import UserAvatar from '@/components/UserAvatar.vue';
import ConnectedAccountsCard from '@/components/profile/ConnectedAccountsCard.vue';
import DeleteAccountCard from '@/components/profile/DeleteAccountCard.vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Spinner } from '@/components/ui/spinner';
import AppLayout from '@/layouts/AppLayout.vue';
import type { PatreonAccount, ProfileUser, SteamAccount } from '@/types';

defineOptions({ layout: AppLayout });

const props = defineProps<{
    user: ProfileUser;
    steam: SteamAccount | null;
    patreon: PatreonAccount | null;
    entryCount: number;
    hasOwnedChannel: boolean;
    ownedChannelEntryCount: number;
    hasManagedChannels: boolean;
}>();

const exporting = ref(false);

const joinedDate = computed(() => {
    const parsed = new Date(props.user.createdAt);
    if (Number.isNaN(parsed.getTime())) {
        return props.user.createdAt;
    }
    return parsed.toLocaleDateString(undefined, { dateStyle: 'medium' });
});

async function downloadExport(): Promise<void> {
    if (exporting.value) {
        return;
    }
    exporting.value = true;
    try {
        const response = await fetch('/profile/export', { credentials: 'same-origin' });
        if (response.status === 429) {
            toast.error('Too many export requests. Please wait a minute and try again.');
            return;
        }
        if (!response.ok) {
            toast.error('Could not generate your data export. Please try again.');
            return;
        }

        const disposition = response.headers.get('Content-Disposition') ?? '';
        const match = disposition.match(/filename="([^"]+)"/);
        const filename = match?.[1] || 'sublist-data-export.zip';

        const blob = await response.blob();
        const objectUrl = URL.createObjectURL(blob);
        const link = document.createElement('a');
        link.href = objectUrl;
        link.download = filename;
        document.body.appendChild(link);
        link.click();
        link.remove();
        URL.revokeObjectURL(objectUrl);

        toast.success('Your data export (.zip) is ready.');
    } catch {
        toast.error('Could not download your data export. Please check your connection and try again.');
    } finally {
        exporting.value = false;
    }
}
</script>

<template>
    <div class="flex flex-col gap-6">
        <div class="flex flex-wrap items-start justify-between gap-4">
            <div class="flex items-center gap-4">
                <UserAvatar size="lg" :src="user.avatarUrl" :name="user.displayName" />
                <div class="flex flex-col gap-1.5">
                    <div class="flex flex-wrap items-center gap-2">
                        <h1 class="text-3xl font-bold tracking-tight">{{ user.displayName }}</h1>
                        <Badge v-if="user.isBroadcaster" variant="default">Broadcaster</Badge>
                        <Badge v-if="user.isAdmin" variant="outline">
                            <ShieldIcon />
                            Admin
                        </Badge>
                    </div>
                    <div class="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
                        <TwitchHandleLink :name="user.name" show-icon />
                        <span>-</span>
                        <span>Joined {{ joinedDate }}</span>
                    </div>
                </div>
            </div>
        </div>

        <ConnectedAccountsCard :user="user" :steam="steam" :patreon="patreon" />

        <Card>
            <CardHeader>
                <CardTitle>Data &amp; Privacy</CardTitle>
                <CardDescription>
                    Download a machine-readable copy of your personal data under GDPR Article 20.
                </CardDescription>
            </CardHeader>
            <CardContent class="flex flex-col gap-4">
                <p class="text-sm text-muted-foreground">
                    Your export is packaged as a UTF-8 <code class="font-mono text-foreground">.zip</code> archive
                    containing <code class="font-mono text-foreground">account.json</code>, CSV files for your allowlist
                    entries, channel memberships, and audit actions you performed, plus a
                    <code class="font-mono text-foreground">README.txt</code> guide. OAuth tokens and other users&rsquo;
                    personal data are excluded.
                </p>
                <div class="flex flex-wrap items-center gap-3">
                    <Button variant="outline" :disabled="exporting" @click="downloadExport">
                        <Spinner v-if="exporting" data-icon="inline-start" />
                        <DownloadIcon v-else data-icon="inline-start" />
                        {{ exporting ? 'Preparing export...' : 'Download data export (.zip)' }}
                    </Button>
                    <Link
                        href="/privacy"
                        class="text-sm text-muted-foreground underline underline-offset-4 transition-colors hover:text-primary"
                    >
                        View Privacy Policy
                    </Link>
                </div>
            </CardContent>
        </Card>

        <DeleteAccountCard
            :login-name="user.name"
            :entry-count="entryCount"
            :has-owned-channel="hasOwnedChannel"
            :owned-channel-entry-count="ownedChannelEntryCount"
            :has-managed-channels="hasManagedChannels"
        />
    </div>
</template>
